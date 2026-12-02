# Plano de Implementação — VaiJunto com Blockchain (`go-ethereum`)

Este documento apresenta a arquitetura, os pré-requisitos, o plano incremental de implementação e as instruções de execução e teste para integrar uma **blockchain Ethereum privada multi-nó (`go-ethereum` / Geth)** ao sistema distribuído **VaiJunto** (Problema 3 — TEC502).

> **Escopo:** Este plano foi desenhado diretamente sobre a base de código existente em Go (`cmd/servidor`, `cmd/passageiro`, `cmd/motorista`, `shared/`, `testes/`, `Makefile` e `Dockerfile.*`), preservando a autonomia das 3 empresas (Sergipe, Bahia e Minas Gerais), a busca distribuída (DFS) e a reserva atômica de assentos (2PC + Lamport + WAL), enquanto migra **créditos, pagamentos (escrow), regras de cancelamento e reputação** para uma rede descentralizada e à prova de adulteração.

---

## Sumário

1. [Arquitetura Geral e Funcionamento](#1-arquitetura-geral-e-funcionamento)
2. [Decisões de Design e Segurança](#2-decisões-de-design-e-segurança)
3. [Pré-requisitos de Ambiente e Ferramentas](#3-pré-requisitos-de-ambiente-e-ferramentas)
4. [Estrutura de Diretórios Proposta](#4-estrutura-de-diretórios-proposta)
5. [Plano de Implementação em Passos Incrementais](#5-plano-de-implementação-em-passos-incrementais)
6. [Instruções para Executar o Projeto e os Testes](#6-instruções-para-executar-o-projeto-e-os-testes)
7. [Roteiro de Demonstração na Arguição (LARSID / LADICA)](#7-roteiro-de-demonstração-na-arguição-larsid--ladica)

---

## 1. Arquitetura Geral e Funcionamento

### 1.1 Topologia da Rede (Consórcio Multi-Nó sem Ponto Único de Falha)

Cada uma das 3 empresas do consórcio passa a executar **dois contêineres isolados** em sua respectiva máquina do laboratório:
1. **Nó da Blockchain (`geth1`, `geth2`, `geth3`)**: instância do `go-ethereum` (Geth) configurada em uma rede privada com consenso **Proof-of-Authority (Clique)**, conectada diretamente aos outros dois nós via P2P (`static-nodes.json`, sem depender de bootnode único).
2. **Servidor da Empresa (`server1`, `server2`, `server3`)**: servidor Go já existente, agora integrado via `go-ethereum/ethclient` ao seu próprio nó Geth local (RPC HTTP/WS).

| Empresa | ID | Servidor VaiJunto (TCP / REST) | Nó Geth (RPC HTTP / P2P) | Papel no Consenso |
|---|---|---|---|---|
| **Sergipe (SE)** | `1` | `:2800` / `:2828` | `:8545` / `:30303` | Validador (Signer 1) |
| **Bahia (BA)** | `2` | `:2900` / `:2929` | `:8546` / `:30304` | Validador (Signer 2) |
| **Minas Gerais (MG)** | `3` | `:3100` / `:3131` | `:8547` / `:30305` | Validador (Signer 3) |

*(Em máquinas distintas do laboratório, cada máquina pode usar as portas padrão `8545`/`30303` ou as portas mapeadas acima para facilitar também a execução local na mesma máquina.)*

```mermaid
flowchart TB
    subgraph M1["Máquina 1 — Sergipe (SE)"]
        S1["Servidor 1 (Go)<br/>TCP :2800 | REST :2828"]
        G1["Nó Geth 1 (Signer 1)<br/>RPC :8545 | P2P :30303"]
        S1 <-->|JSON-RPC / ethclient| G1
    end

    subgraph M2["Máquina 2 — Bahia (BA)"]
        S2["Servidor 2 (Go)<br/>TCP :2900 | REST :2929"]
        G2["Nó Geth 2 (Signer 2)<br/>RPC :8546 | P2P :30304"]
        S2 <-->|JSON-RPC / ethclient| G2
    end

    subgraph M3["Máquina 3 — Minas Gerais (MG)"]
        S3["Servidor 3 (Go)<br/>TCP :3100 | REST :3131"]
        G3["Nó Geth 3 (Signer 3)<br/>RPC :8547 | P2P :30305"]
        S3 <-->|JSON-RPC / ethclient| G3
    end

    S1 <-->|REST + Lamport (2PC/DFS)| S2
    S2 <-->|REST + Lamport (2PC/DFS)| S3
    S3 <-->|REST + Lamport (2PC/DFS)| S1

    G1 <-->|P2P RLPx (Clique PoA)| G2
    G2 <-->|P2P RLPx (Clique PoA)| G3
    G3 <-->|P2P RLPx (Clique PoA)| G1

    P1["Cliente Passageiro<br/>(Chave ECDSA local)"] -->|TCP / JSON + RawTx Assinada| S1
    M_CLI["Cliente Motorista<br/>(Chave ECDSA local)"] -->|TCP / JSON + RawTx Assinada| S2
    AUD["CLI Auditor Independente"] -.->|Leitura direta RPC| G3
```

---

### 1.2 Camada de Smart Contracts (Solidity + Bindings Go via `abigen`)

Toda a lógica financeira e de conduta sai dos bancos locais (`dados_servidor.json`) e vai para **3 contratos inteligentes** implantados no consórcio:

1. **`VaiJuntoToken.sol` (Moeda Digital `VJT`)**
   - Implementa o token do consórcio (padrão ERC-20 com 2 casas decimais, representando centavos de `VJT`).
   - Impossibilita gasto duplo por construção (estado global único na EVM + nonces sequenciais por conta + verificação atômica de saldo).
   - Permite emissão de créditos (`mint`) apenas por contas autorizadas das empresas do consórcio (simulando compra de créditos) e transferências/aprovações para o contrato de Escrow.

2. **`VaiJuntoEscrow.sol` (Custódia, Distribuição Atômica e Cancelamento On-Chain)**
   - **Reserva com Escrow (`criarReservaEscrow`)**: recebe `itinerarioId` (hash do `TransacaoID` do 2PC), lista de trechos `(motorista, valor, empresaId, horarioPartida)` e transfere o valor total em `VJT` do passageiro (`msg.sender`) para custódia do contrato.
   - **Conclusão Atômica (`concluirViagem`)**: libera os créditos bloqueados e distribui, **em uma única transação EVM**, a parcela exata de cada trecho para o endereço de cada motorista (mesmo de empresas distintas). Se qualquer envio falhar, toda a transação sofre `revert` — nunca há pagamento parcial.
   - **Cancelamento On-Chain**: as regras de devolução e retenção são aplicadas pelo próprio contrato com base em `block.timestamp`, nunca pelo servidor da empresa:
     - `cancelarPorPassageiro(itinerarioId)`:
       - **Dentro do prazo** (ex.: falta mais que `janelaCancelamentoGratuito` para a partida): devolve **100%** ao passageiro.
       - **Cancelamento tardio** (abaixo da janela): devolve **70%** ao passageiro, retém **30%** distribuídos proporcionalmente aos motoristas e registra automaticamente a ocorrência `CANCELAMENTO_TARDIO` no contrato de Reputação.
     - `cancelarPorMotorista(itinerarioId)`: devolve **100%** ao passageiro e registra ocorrência de cancelamento contra o motorista.
     - `registrarNoShow(itinerarioId)`: após o horário de partida, o motorista registra ausência do passageiro; libera o valor aos motoristas e registra `NO_SHOW` na reputação do passageiro.

3. **`VaiJuntoReputacao.sol` (Reputação Pública, Imutável e Vinculada ao Usuário)**
   - Estrutura **append-only**: não existem funções de edição, ocultação ou exclusão (nem mesmo para o deployer ou empresas).
   - **Vínculo ao usuário (não à empresa)**: todos os registros ficam associados ao endereço Ethereum (`address`) do usuário (e opcionalmente mapeados a um identificador único/CPF-hash para impedir criação de contas descartáveis ao trocar de empresa).
   - **Autenticação estrita de origem**:
     - `avaliar(itinerarioId, avaliado, nota, comentario)`: consulta o `VaiJuntoEscrow` e só aceita se `msg.sender` realmente participou do itinerário como passageiro ou motorista, se o itinerário foi concluído e se ainda não houve avaliação duplicada.
     - `registrarDenuncia(itinerarioId, acusado, descricao)`: só aceita de participantes reais do itinerário.
     - `registrarOcorrenciaAutomatica(...)`: chamada exclusivamente pelo `VaiJuntoEscrow` nos casos de `NO_SHOW` e `CANCELAMENTO_TARDIO`.

---

### 1.3 Fluxo Integrado: Reserva Atômica (2PC + Escrow On-Chain)

O passageiro continua operando pela interface CLI da sua empresa (`cmd/passageiro`), mas **assina localmente** a transação de pagamento com sua chave privada ECDSA (`secp256k1`). O servidor atua apenas como coordenador do 2PC e *relay* da transação já assinada (`eth_sendRawTransaction`), sem jamais ter acesso à chave privada do usuário.

```mermaid
sequenceDiagram
    autonumber
    actor P as Passageiro (Carteira ECDSA local)
    participant S1 as Servidor Coordenador (S1)
    participant S2 as Servidor Participante (S2)
    participant BC as Rede Geth (VaiJuntoEscrow)

    P->>S1: BUSCAR_E_RESERVAR (Origem, Destino, Data)
    S1->>S2: GET /adjacencias/{cidade} (DFS Distribuída)
    S2-->>S1: Trechos (com endereço 0x... do motorista e preço)
    S1->>S2: POST /reserva/prepare (2PC Fase 1 - trava assento)
    S2-->>S1: HTTP 200 {voto: true}
    S1-->>P: Exibe rota preparada + valores + endereços motoristas

    Note over P: Passageiro decide confirmar.<br/>Assina localmente a RawTx para criarReservaEscrow()
    P->>S1: CONFIRMAR_ROTA + RawTx assinada (ECDSA)

    S1->>BC: eth_sendRawTransaction(RawTx)
    BC->>BC: Valida assinatura (msg.sender == passageiro)<br/>Verifica saldo VJT (evita gasto duplo)<br/>Bloqueia tokens no Escrow

    alt Transação On-Chain Falhou (saldo insuficiente / assinatura inválida)
        BC-->>S1: Revert / Erro
        S1->>S2: POST /reserva/abort (libera assentos travados)
        S1-->>P: FALHA (Saldo insuficiente ou erro na blockchain)
    else Transação On-Chain Confirmada (Receipt status = 1)
        BC-->>S1: Receipt OK (TxHash, BlockNumber)
        Note over S1: Grava COMMITTED no WAL
        S1->>S2: POST /reserva/commit (2PC Fase 2 - efetiva assento)
        S2-->>S1: HTTP 200 OK
        S1-->>P: SUCESSO ("Itinerário reservado! Tx: 0x...")
    end
```

---

## 2. Decisões de Design e Segurança

| Requisito do PDF | Como a Solução Garante |
|---|---|
| **Sem solução centralizada** | 3 nós Geth independentes em contêineres/máquinas distintas; descoberta via `static-nodes.json` (sem bootnode único); nenhum banco central de saldos ou reputação. |
| **Prevenção de gasto duplo** | Estado global determinístico na EVM + nonces de conta Ethereum. Duas reservas concorrentes com o mesmo saldo resultam na confirmação de apenas uma; a segunda sofre `revert` por saldo insuficiente. |
| **Custódia (Escrow) e pagamento atômico multi-empresa** | Tokens `VJT` ficam retidos no `VaiJuntoEscrow` na confirmação e são distribuídos a todos os motoristas em um único `for` atômico dentro de `concluirViagem()`. |
| **Cancelamento regido pela rede** | `VaiJuntoEscrow` calcula devoluções/retenções usando `block.timestamp` e executa as transferências automaticamente, independente do servidor que recebeu o pedido. |
| **Reputação pública, imutável e portátil** | `VaiJuntoReputacao` é *append-only* e indexado pelo endereço criptográfico do usuário (não pela empresa). Migrar de empresa preserva todo o histórico. |
| **Atribuição criptográfica (não-repúdio)** | Cada usuário possui sua chave privada ECDSA (`secp256k1`) armazenada apenas no cliente (`cmd/passageiro` e `cmd/motorista`). O servidor não consegue forjar pagamentos, reservas ou avaliações em nome de terceiros. |
| **Auditoria independente** | Qualquer participante (ou o utilitário `cmd/auditor`) lê diretamente o estado e os eventos de qualquer nó Geth via RPC, sem depender dos servidores das empresas. |
| **Tolerância a queda de nós** | Consenso **Clique (PoA)** com 3 signers exige quórum de $\lfloor 3/2 \rfloor + 1 = 2$ nós. Se 1 nó cair, os outros 2 continuam minerando blocos e validando transações sem interrupção. |
| **Rejeição automática de histórico adulterado** | Encadeamento criptográfico (`parentHash`, `stateRoot`, `transactionsRoot`) + assinaturas ECDSA de bloco + regra de maior dificuldade acumulada do Clique. Um nó com banco adulterado ou fork forjado tem seus blocos rejeitados automaticamente pelos peers honestos no protocolo P2P, sem intervenção manual. |

> **Nota técnica importante sobre a versão do Geth:** Utilizar a imagem oficial `ethereum/client-go:v1.13.15` (última série com suporte nativo e estável ao consenso **Clique PoA** sem exigir um cliente de consenso Beacon/Prysm separado).

---

## 3. Pré-requisitos de Ambiente e Ferramentas

### Para rodar em produção / laboratório (via Docker)
- **Docker** (24.0+) e **Docker Compose** (v2).
- **Make** (para usar os atalhos do `Makefile`).
- **Rede local (LAN)** entre as 3 máquinas do laboratório com as portas liberadas:
  - Servidores VaiJunto: `2800`, `2828`, `2900`, `2929`, `3100`, `3131` (TCP).
  - Nós Geth: `8545–8547` (HTTP RPC), `30303–30305` (P2P TCP e UDP).

### Para desenvolvimento e compilação dos contratos
- **Go** `1.22+` (o projeto atual usa `go.mod` com `go 1.27.0` / compatível com `go-ethereum`).
- **Compilador Solidity (`solc`)** `0.8.20` (ou via contêiner `ethereum/solc:0.8.20` — evita instalar localmente).
- **`abigen`** (ferramenta oficial do `go-ethereum` para gerar bindings Go a partir dos contratos Solidity; também pode ser executada via imagem Docker `ethereum/client-go:alltools-v1.13.15`).
- Dependência Go principal a adicionar no `go.mod`:
  ```bash
  go get github.com/ethereum/go-ethereum@v1.13.15
  ```

---

## 4. Estrutura de Diretórios Proposta

```text
VaiJunto-BlockChain/
├── blockchain/
│   ├── contracts/
│   │   ├── VaiJuntoToken.sol          # Token ERC-20 (VJT)
│   │   ├── VaiJuntoEscrow.sol         # Escrow atômico + regras de cancelamento on-chain
│   │   └── VaiJuntoReputacao.sol      # Avaliações, no-show, cancelamentos tardios e denúncias
│   ├── bindings/                      # Código Go gerado automaticamente pelo abigen
│   │   ├── token.go
│   │   ├── escrow.go
│   │   └── reputacao.go
│   ├── network/
│   │   ├── genesis.json               # Bloco gênesis Clique (3 signers, chainId 13370)
│   │   ├── keys/                      # Keystores e nodekeys determinísticas dos 3 nós Geth
│   │   └── entrypoint-geth.sh         # Inicializa geth + gera static-nodes.json com IP1/IP2/IP3
│   ├── client.go                      # Wrapper Go (ethclient, envio de RawTx, leitura de eventos)
│   ├── wallet.go                      # Geração, persistência e assinatura ECDSA no lado cliente
│   └── deploy.go                      # Script/ferramenta idempotente de deploy dos 3 contratos
├── cmd/
│   ├── servidor/                      # Servidores das 3 empresas (integrados ao blockchain/client.go)
│   ├── passageiro/                    # CLI do passageiro (com carteira local e novas ações)
│   ├── motorista/                     # CLI do motorista (com carteira local e novas ações)
│   └── auditor/                       # Novo CLI independente para auditar saldos, itinerários e reputação
├── shared/
│   └── modelos.go                     # Atualizado com campos de Wallet, RawTx, Reputação e Saldo
├── testes/
│   ├── e2e_test.go                    # Testes 2PC existentes (mantidos)
│   ├── blockchain_e2e_test.go         # Testes de escrow, gasto duplo, cancelamento e reputação
│   └── resiliencia_test.sh            # Script de queda de nó e adulteração de histórico
├── Dockerfile.geth                    # Contêiner isolado do nó Geth
├── Dockerfile.servidor                # Atualizado com env da RPC do Geth
├── Dockerfile.motorista
├── Dockerfile.passageiro
├── docker-compose.yml                 # Orquestração local (3 geths + 3 servidores) para testes rápidos
├── Makefile                           # Targets para subir nós Geth e servidores em 1 ou 3 máquinas
├── PLANO_BLOCKCHAIN.md                # Este documento
└── README.md                          # Documentação final completa (substitui relatório)
```

---

## 5. Plano de Implementação em Passos Incrementais

A implementação está dividida em **9 passos pequenos, independentes e testáveis**. Cada passo possui um critério claro de conclusão antes de avançar para o próximo.

### Passo 1 — Infraestrutura da Rede Privada Geth Multi-Nó (Clique PoA)
- **O que fazer:**
  - Gerar 3 contas de validadores (signers) e 3 `nodekey` determinísticas (uma para SE, BA e MG).
  - Criar `blockchain/network/genesis.json` configurado com `clique` (`period: 2`, `epoch: 30000`), `chainId: 13370`, os 3 signers no `extraData` e saldo inicial em ETH nativo para gás zero/baixo.
  - Criar `Dockerfile.geth` (baseado em `ethereum/client-go:v1.13.15`) e `blockchain/network/entrypoint-geth.sh` para montar `static-nodes.json` dinamicamente a partir das variáveis `IP1`, `IP2`, `IP3`.
  - Criar `docker-compose.yml` para subir os 3 nós localmente e adicionar target `make geth` no `Makefile`.
- **Critério de conclusão:** Os 3 contêineres `geth1`, `geth2` e `geth3` se conectam (`admin.peers` retorna 2 peers em cada), produzem blocos continuamente a cada 2s e, ao executar `docker stop geth3`, os nós 1 e 2 continuam avançando o `eth_blockNumber`.

### Passo 2 — Desenvolvimento dos Smart Contracts em Solidity
- **O que fazer:**
  - Implementar `VaiJuntoToken.sol`: saldo, transferência, aprovação e emissão controlada (`mint`) pelas empresas.
  - Implementar `VaiJuntoEscrow.sol`: struct `Itinerario` e `Trecho`, `criarReservaEscrow`, `concluirViagem` (distribuição atômica a todos os motoristas), `cancelarPorPassageiro` (regras de prazo on-chain com `block.timestamp`), `cancelarPorMotorista` e `registrarNoShow`.
  - Implementar `VaiJuntoReputacao.sol`: `avaliar`, `registrarDenuncia`, `registrarOcorrenciaAutomatica` (restrita ao Escrow) e funções `view` para consulta pública de média e histórico completo.
  - Configurar uma janela de cancelamento parametrizável no construtor (ex.: 2 minutos em modo demonstração/teste ou 24h em produção) para facilitar testes ao vivo na apresentação.
- **Critério de conclusão:** Os 3 contratos compilam sem warnings/erros com `solc 0.8.20` e emitem todos os eventos necessários para auditoria.

### Passo 3 — Geração de Bindings Go (`abigen`) e Script de Deploy
- **O que fazer:**
  - Adicionar `github.com/ethereum/go-ethereum` ao `go.mod`.
  - Criar target `make compile-contracts` no `Makefile` usando `solc` + `abigen` (via Docker ou local) para gerar `blockchain/bindings/token.go`, `escrow.go` e `reputacao.go`.
  - Implementar `blockchain/deploy.go` para implantar os 3 contratos na rede Geth, vincular os endereços entre si (ex.: autorizar `VaiJuntoEscrow` no `VaiJuntoReputacao`) e salvar os endereços em `blockchain/network/contracts.json`.
- **Critério de conclusão:** Executar `make deploy` implanta os 3 contratos na rede de 3 nós e todos os 3 nós Geth enxergam o código implantado no mesmo endereço.

### Passo 4 — Camada de Carteira ECDSA (Cliente) e Cliente Blockchain (Go)
- **O que fazer:**
  - Implementar `blockchain/wallet.go`: gerar/carregar chave privada ECDSA (`crypto.GenerateKey`), salvar em arquivo local no cliente, derivar endereço `0x...` e assinar transações Ethereum offline (`types.SignTx` com `types.LatestSignerForChainID`).
  - Implementar `blockchain/client.go`: encapsular `ethclient.Dial`, envio de `RawTx` assinada (`SendTransaction`), espera de confirmação (`bind.WaitMined`), leitura de saldo, histórico de itinerário e reputação.
  - Estender `shared/modelos.go` com `EnderecoWallet`, `RawTx`, `Saldo`, `Nota`, `Comentario`, `TipoOcorrencia` e structs de resposta de auditoria.
- **Critério de conclusão:** Teste unitário em Go cria 2 carteiras, faz `mint` de `VJT`, assina uma transação offline com a carteira do passageiro, envia via `ethclient` e confirma a mudança de saldo na rede Geth.

### Passo 5 — Integração nos Servidores das Empresas (`cmd/servidor`)
- **O que fazer:**
  - Atualizar `cmd/servidor/config/config.go` para ler `GETH_RPC_URL` (padrão apontando para o nó Geth local da empresa) e os endereços dos contratos (`contracts.json`).
  - Atualizar `Usuario.go` e `auth.go`: no cadastro/login, registrar o endereço `0x...` enviado pelo cliente (validando assinatura de desafio para provar posse da chave) e creditar ETH mínimo para gás na rede privada.
  - Atualizar `Viagem.go` / `TrechoData`: incluir o `EnderecoWallet` do motorista em cada trecho publicado e retornado na busca DFS.
  - Integrar o fluxo `CONFIRMAR_ROTA` em `passageiroConn.go`: receber `RawTx` assinada pelo passageiro -> submeter ao nó Geth -> aguardar confirmação do Escrow -> só então efetivar `ReservaCommit` no 2PC (ou chamar `ReservaAbort` se o escrow falhar).
  - Integrar cancelamentos (`REMOVER_RESERVA` e `REMOVER_VIAGEM`) e novas ações: `RECARREGAR_CREDITOS`, `CONSULTAR_SALDO`, `CONCLUIR_VIAGEM`, `REGISTRAR_NOSHOW`, `AVALIAR_USUARIO`, `DENUNCIAR_USUARIO` e `CONSULTAR_REPUTACAO`.
- **Critério de conclusão:** Os 3 servidores sobem conectados aos seus respectivos nós Geth, e uma reserva multi-empresa bloqueia os tokens no Escrow e efetiva os assentos atomicamente.

### Passo 6 — Atualização das Interfaces CLI (`cmd/passageiro` e `cmd/motorista`)
- **O que fazer:**
  - Integrar `blockchain/wallet.go` nos dois clientes: ao cadastrar ou logar, carregar/criar a carteira local do usuário (a chave privada nunca sai do cliente).
  - No `cmd/passageiro`: exibir saldo `VJT` e reputação dos motoristas ao escolher rotas; assinar automaticamente as transações de `approve` + `criarReservaEscrow` ao confirmar rota; adicionar menus de **Recarregar Créditos**, **Consultar Saldo**, **Concluir Viagem**, **Cancelar Reserva (on-chain)**, **Avaliar Motorista** e **Registrar Denúncia**.
  - No `cmd/motorista`: exibir saldo `VJT` recebido; adicionar menus de **Consultar Saldo**, **Registrar No-Show**, **Cancelar Viagem (on-chain)**, **Avaliar Passageiro** e **Registrar Denúncia**.
- **Critério de conclusão:** Fluxo ponta a ponta interativo funcionando via terminal: motorista cadastra trechos em SE e BA -> passageiro em MG busca, reserva (tokens bloqueados), conclui viagem (motoristas de SE e BA recebem atomicamente) e avalia os motoristas.

### Passo 7 — Ferramenta Independente de Auditoria (`cmd/auditor`)
- **O que fazer:**
  - Criar `cmd/auditor/main.go`, um CLI que se conecta **diretamente** a qualquer nó Geth (`--rpc http://<ip>:8545`), sem nenhum contato com os servidores das empresas.
  - Implementar subcomandos:
    - `saldo <endereco>` — saldo atual e histórico de transferências `VJT`.
    - `itinerario <id>` — estado atual, trechos, motoristas, valores, status de escrow e eventos de pagamento/cancelamento.
    - `usuario <endereco>` — nota média, todas as avaliações recebidas, cancelamentos tardios, no-shows e denúncias.
    - `cadeia` — altura atual do bloco, hash do último bloco e peers conectados.
- **Critério de conclusão:** Mesmo com os 3 servidores de empresa desligados, o `auditor` reconstrói o histórico completo de qualquer saldo, itinerário ou usuário a partir de qualquer nó Geth ativo.

### Passo 8 — Suíte de Testes Automatizados, Concorrência, Falhas e Adulteração
- **O que fazer:**
  - Criar `testes/blockchain_e2e_test.go` cobrindo:
    1. **Escrow e distribuição atômica multi-empresa** (passageiro em S1, trechos em S2 e S3).
    2. **Prevenção de gasto duplo** (duas goroutines tentando reservar simultaneamente com saldo suficiente apenas para uma).
    3. **Cancelamento on-chain** (dentro do prazo = 100% devolvido; tardio = 70% devolvido + 30% retido + ocorrência na reputação; cancelamento pelo motorista = 100% devolvido).
    4. **Reputação imutável e atribuição** (rejeição de avaliação de quem não viajou; rejeição de transação assinada por terceiros; portabilidade da reputação entre empresas).
    5. **Auditoria independente** (consulta direta ao RPC conferindo eventos e saldos).
  - Criar `testes/resiliencia_test.sh` (e versão PowerShell se necessário) para automatizar:
    1. **Queda de nó**: `docker stop geth3`, realizar reserva e conclusão usando `geth1` e `geth2`, religar `geth3` e verificar ressincronização automática.
    2. **Adulteração de histórico**: parar `geth3`, corromper/substituir blocos no datadir (ou importar bloco forjado / fork com estado modificado), reiniciar `geth3` e comprovar nos logs que `geth1` e `geth2` rejeitam os dados adulterados sem intervenção manual.
- **Critério de conclusão:** `go test -v ./testes/...` e o script de resiliência passam integralmente.

### Passo 9 — Documentação Final (`README.md`) e Preparação para Apresentação
- **O que fazer:**
  - Atualizar o `README.md` (lembrando que **não há relatório separado** — o `README.md` vale 10% da nota e substitui o relatório!).
  - Incluir: arquitetura completa, diagramas de sequência, explicação detalhada dos conceitos de segurança (Clique PoA, ECDSA/não-repúdio, Merkle Patricia Trie, atomicidade EVM, prevenção de gasto duplo, resistência a falhas e adulteração), guia passo a passo de execução em 1 máquina e em 3 máquinas do laboratório, e guia dos scripts de teste.
  - Revisar comentários no código-fonte (exigência explícita do PDF: *"código-fonte deve ser entregue devidamente comentado"*).
- **Critério de conclusão:** Repositório limpo, comentado e validado em um ensaio completo dentro do tempo de 25 minutos da apresentação.

---

## 6. Instruções para Executar o Projeto e os Testes

*(Estes comandos representam o fluxo alvo ao final da implementação e serão refletidos no `Makefile` e no `README.md`.)*

### 6.1 Execução Local Rápida (3 Nós Geth + 3 Servidores na Mesma Máquina)

```bash
# 1. Subir os 3 nós da rede Ethereum privada (Clique PoA)
docker compose up -d geth1 geth2 geth3

# 2. Compilar contratos (opcional se bindings já estiverem gerados) e fazer deploy na rede
make deploy

# 3. Subir os 3 servidores das empresas conectados aos respectivos nós Geth
docker compose up -d server1 server2 server3

# 4. Executar os clientes (em terminais separados)
make pass NUM=1 IP1=127.0.0.1
make moto NUM=2 IP2=127.0.0.1
```

### 6.2 Execução em 3 Máquinas Distintas do Laboratório (LARSID / LADICA)

Supondo os IPs das 3 máquinas:
- Máquina 1 (Sergipe): `192.168.15.111`
- Máquina 2 (Bahia): `192.168.15.112`
- Máquina 3 (Minas Gerais): `192.168.15.113`

**1. Em cada máquina, subir o respectivo nó Geth em contêiner isolado:**
```bash
# Máquina 1 (Sergipe)
make geth NUM=1 IP1=192.168.15.111 IP2=192.168.15.112 IP3=192.168.15.113

# Máquina 2 (Bahia)
make geth NUM=2 IP1=192.168.15.111 IP2=192.168.15.112 IP3=192.168.15.113

# Máquina 3 (Minas Gerais)
make geth NUM=3 IP1=192.168.15.111 IP2=192.168.15.112 IP3=192.168.15.113
```

**2. Em apenas uma máquina (ex.: Máquina 1), realizar o deploy dos contratos (uma única vez):**
```bash
make deploy RPC=http://192.168.15.111:8545
```
*(Os endereços gerados em `blockchain/network/contracts.json` são compartilhados/configurados nos 3 servidores.)*

**3. Em cada máquina, subir o servidor da empresa em contêiner isolado:**
```bash
# Máquina 1 (Sergipe)
make serv NUM=1 IP1=192.168.15.111 IP2=192.168.15.112 IP3=192.168.15.113

# Máquina 2 (Bahia)
make serv NUM=2 IP1=192.168.15.111 IP2=192.168.15.112 IP3=192.168.15.113

# Máquina 3 (Minas Gerais)
make serv NUM=3 IP1=192.168.15.111 IP2=192.168.15.112 IP3=192.168.15.113
```

**4. Conectar clientes e auditor:**
```bash
# Passageiro conectado à empresa de Sergipe
make pass NUM=1 IP1=192.168.15.111

# Motorista conectado à empresa da Bahia
make moto NUM=2 IP2=192.168.15.112

# Auditor independente consultando diretamente o nó Geth de Minas Gerais
go run ./cmd/auditor --rpc http://192.168.15.113:8545 usuario <0xENDERECO>
```

### 6.3 Execução dos Testes

```bash
# Testes automatizados de integração (2PC + Escrow + Gasto Duplo + Cancelamento + Reputação)
go test -v ./testes/...

# Teste de resiliência (queda de nó e rejeição automática de histórico adulterado)
./testes/resiliencia_test.sh
```

---

## 7. Roteiro de Demonstração na Arguição (LARSID / LADICA)

Para otimizar a apresentação de **25 minutos**:
1. **Arquitetura e Segurança (5 min):** Explicar a topologia de 3 nós Geth Clique, assinatura ECDSA no cliente (não-repúdio), Escrow atômico e reputação *append-only*.
2. **Fluxo Normal Multi-Empresa (6 min):** Reservar itinerário combinando trechos de SE + BA -> mostrar bloqueio de `VJT` no Escrow -> concluir viagem -> mostrar distribuição atômica e avaliação registrada.
3. **Regras de Cancelamento e Segurança (5 min):** Demonstrar cancelamento tardio on-chain (retenção automática + ocorrência na reputação), tentativa de avaliação falsa rejeitada pelo contrato e consulta via `cmd/auditor` com servidores desligados.
4. **Queda de Nó e Adulteração de Histórico (6 min):** Derrubar `geth3`, continuar transacionando com `geth1` e `geth2`; adulterar o estado/blocos de `geth3` e comprovar a rejeição automática pelos nós honestos.
5. **Perguntas Técnicas (3 min).**
