# VaiJunto — Consórcio de Caronas com Blockchain (Problema 3)

Sistema distribuído de caronas compartilhadas baseado em consórcio de empresas regionais (Sergipe, Bahia e Minas Gerais), desenvolvido em **Go** e integrado a uma **blockchain Ethereum privada multi-nó (`go-ethereum` / Geth com consenso Clique PoA)**.

Esta versão evolui o consórcio distribuído do Problema 2 (DFS distribuída, exclusão mútua com Relógio de Lamport, reserva atômica via 2PC e persistência via WAL) removendo o controle financeiro e de reputação dos bancos individuais de cada empresa e migrando **moeda digital, custódia (escrow), pagamentos atômicos multi-empresa, regras de cancelamento e reputação imutável** para contratos inteligentes na blockchain.

Trabalho prático da disciplina **TEC502 — Concorrência e Conectividade**, Problema 3.

---

## Sumário

1. [Arquitetura Geral](#1-arquitetura-geral)
2. [Smart Contracts e Regras On-Chain](#2-smart-contracts-e-regras-on-chain)
3. [Fluxo Integrado: 2PC + Escrow Atômico](#3-fluxo-integrado-2pc--escrow-atômico)
4. [Fundamentos de Segurança e Garantias do Sistema](#4-fundamentos-de-segurança-e-garantias-do-sistema)
5. [Auditoria Independente](#5-auditoria-independente)
6. [Pré-requisitos](#6-pré-requisitos)
7. [Como Executar (Local e Laboratório LARSID/LADICA)](#7-como-executar-local-e-laboratório-larsidladica)
8. [Testes Automatizados e Demonstração de Resiliência](#8-testes-automatizados-e-demonstração-de-resiliência)

---

## 1. Arquitetura Geral

Cada uma das 3 empresas do consórcio executa **dois contêineres isolados** em sua máquina:
- **Nó Blockchain (`geth1`, `geth2`, `geth3`)**: instância `ethereum/client-go:v1.13.15` em rede privada (`chainId = 13370`) com consenso **Proof-of-Authority (Clique)**, bloco a cada 2 segundos e conexão P2P direta via `static-nodes.json` (sem bootnode único e sem ponto único de falha).
- **Servidor da Empresa (`server1`, `server2`, `server3`)**: servidor Go que mantém o grafo de rotas local, o 2PC de assentos e a interface TCP para seus próprios passageiros e motoristas, conectando-se via `go-ethereum/ethclient` ao seu nó Geth local.

| Empresa | ID | Servidor VaiJunto (TCP / REST) | Nó Geth (RPC HTTP / P2P) | Papel no Consenso |
|---|---|---|---|---|
| **Sergipe (SE)** | `1` | `:2800` / `:2828` | `:8545` / `:30303` | Validador (Signer 1) |
| **Bahia (BA)** | `2` | `:2900` / `:2929` | `:8546` / `:30304` | Validador (Signer 2) |
| **Minas Gerais (MG)** | `3` | `:3100` / `:3131` | `:8547` / `:30305` | Validador (Signer 3) |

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

## 2. Smart Contracts e Regras On-Chain

Os contratos ficam em [`blockchain/contracts/`](blockchain/contracts/) e seus bindings Go (gerados via ABI/BIN do `go-ethereum`) em [`blockchain/bindings/`](blockchain/bindings/):

1. **[`VaiJuntoToken.sol`](blockchain/contracts/VaiJuntoToken.sol) (`VJT`)**:
   - Token ERC-20 do consórcio com 2 casas decimais (`100` unidades = `1.00 VJT`), eliminando imprecisões de ponto flutuante.
   - Emissão (`mint`) restrita às 3 contas autorizadas das empresas do consórcio (recarga de créditos).
   - Bloqueio atômico (`bloquearNoEscrow`) exclusivo do contrato de Escrow.

2. **[`VaiJuntoEscrow.sol`](blockchain/contracts/VaiJuntoEscrow.sol)**:
   - **`criarReservaEscrow`**: bloqueia imediatamente o valor total do itinerário em `VJT` do `msg.sender` (passageiro). Se o saldo for insuficiente, a EVM reverte a transação.
   - **`concluirViagem`**: libera os créditos bloqueados e distribui, **em uma única transação atômica da EVM**, a parcela exata de cada trecho para cada motorista (mesmo pertencendo a empresas diferentes).
   - **Regras de Cancelamento On-Chain** (avaliadas exclusivamente pelo contrato usando `block.timestamp`, nunca pelo servidor da empresa):
     - **`cancelarPorPassageiro`**:
       - Dentro da janela gratuita (`block.timestamp + janelaCancelamentoGratuito <= horarioPartidaGeral`): devolução de **100%** ao passageiro.
       - Fora do prazo (**cancelamento tardio**): devolução de **70%** ao passageiro, retenção de **30%** distribuída proporcionalmente aos motoristas e registro automático da ocorrência `CANCELAMENTO_TARDIO` na reputação do passageiro.
     - **`cancelarPorMotorista`**: devolução de **100%** ao passageiro e registro automático de `CANCELAMENTO_MOTORISTA` contra o motorista.
     - **`registrarNoShow`**: após o horário de partida, o motorista registra ausência do passageiro; repassa os valores aos motoristas e registra `NO_SHOW` na reputação do passageiro.

3. **[`VaiJuntoReputacao.sol`](blockchain/contracts/VaiJuntoReputacao.sol)**:
   - Registro público, permanente e **append-only**: não existem funções de edição, ocultação ou remoção.
   - Vinculado ao endereço Ethereum do usuário (não à empresa): migrar de empresa mantém intacto todo o histórico.
   - **`avaliar`** e **`registrarDenuncia`** consultam `VaiJuntoEscrow` on-chain para garantir que apenas participantes reais daquele itinerário possam avaliar (somente após conclusão e sem duplicidade) ou denunciar.

---

## 3. Fluxo Integrado: 2PC + Escrow Atômico

```mermaid
sequenceDiagram
    autonumber
    actor P as Passageiro (Chave ECDSA local)
    participant S1 as Servidor Coordenador (S1)
    participant S2 as Servidor Participante (S2)
    participant BC as Rede Geth (VaiJuntoEscrow)

    P->>S1: BUSCAR_E_RESERVAR (Origem, Destino, Data)
    S1->>S2: GET /adjacencias/{cidade} (DFS Distribuída)
    S2-->>S1: Trechos (com endereço 0x... do motorista e preço)
    S1->>S2: POST /reserva/prepare (2PC Fase 1 - trava assento)
    S2-->>S1: HTTP 200 {voto: true}
    S1-->>P: Rota preparada + TransacaoID + Nonce + EscrowAddr

    Note over P: Passageiro confirma e assina localmente<br/>a RawTx de criarReservaEscrow()
    P->>S1: CONFIRMAR_ROTA + RawTx assinada (ECDSA)

    S1->>BC: eth_sendRawTransaction(RawTx)
    alt Escrow Falhou (saldo insuficiente / gasto duplo / assinatura inválida)
        BC-->>S1: Revert / Erro
        S1->>S2: POST /reserva/abort (libera assentos)
        S1-->>P: FALHA
    else Escrow Confirmado (Receipt status = 1)
        BC-->>S1: Receipt OK (TxHash)
        Note over S1: Grava COMMITTED no WAL
        S1->>S2: POST /reserva/commit (2PC Fase 2)
        S2-->>S1: HTTP 200 OK
        S1-->>P: SUCESSO (TxHash + ID da Reserva)
    end
```

---

## 4. Fundamentos de Segurança e Garantias do Sistema

| Propriedade de Segurança | Mecanismo Técnico que Sustenta a Garantia |
|---|---|
| **Impossibilidade de Gasto Duplo** | A EVM executa transações em ordem determinística por bloco. Cada conta possui um **nonce sequencial** e um saldo único no `stateRoot` (Merkle Patricia Trie). Duas reservas concorrentes que excedam o saldo disponível resultam na confirmação de apenas uma; a segunda sofre `revert` por `VJT: saldo insuficiente`. |
| **Atribuição Criptográfica (Não-Repúdio)** | Cada passageiro e motorista possui sua própria chave privada ECDSA (`secp256k1`) armazenada **exclusivamente no cliente** (`dados_carteiras/<user>.key`). Todas as operações financeiras e de reputação são assinadas offline no cliente (`types.SignTx`, EIP-155) e enviadas como `RawTx`. O servidor da empresa atua apenas como *relay* (`eth_sendRawTransaction`) — qualquer alteração no payload invalida a assinatura ECDSA. |
| **Atomicidade Financeira Multi-Empresa** | Na conclusão (`concluirViagem`), o contrato distribui o valor de todos os trechos dentro de uma única transação EVM com semântica *all-or-nothing*. É matematicamente impossível um motorista receber e outro não. |
| **Imutabilidade e Portabilidade da Reputação** | `VaiJuntoReputacao` armazena avaliações e ocorrências em arrays *append-only* indexados pelo endereço Ethereum do usuário. Não há `update`/`delete` nem papel de administrador com poder de apagar registros. Além disso, o contrato valida `verificarParAvaliacao` no `VaiJuntoEscrow`, impedindo avaliações falsas de quem não viajou. |
| **Tolerância a Queda de Nós** | O consenso **Clique (PoA)** com $N = 3$ validadores (SE, BA, MG) requer quórum de $\lfloor 3/2 \rfloor + 1 = 2$ signers. Se 1 nó cair, os outros 2 continuam selando blocos normalmente. Quando o nó retorna, ressincroniza os blocos perdidos automaticamente via P2P. |
| **Rejeição Automática de Histórico Adulterado** | Cada bloco encadeia criptograficamente `parentHash`, `stateRoot`, `transactionsRoot`, `receiptsRoot` e a assinatura ECDSA do signer no `extraData`. Se um nó adulterar seu banco local (`chaindata`) ou tentar propagar um fork forjado, os peers honestos detectam a divergência de hash/assinatura/dificuldade acumulada no protocolo `eth/68` e rejeitam o bloco automaticamente, sem intervenção manual. |

---

## 5. Auditoria Independente

Qualquer participante do consórcio pode auditar saldos, itinerários, reputação e estado da cadeia conectando-se **diretamente a qualquer nó Geth**, mesmo que todos os servidores das empresas estejam desligados:

```bash
# Estado da cadeia e enderecos dos contratos
go run ./cmd/auditor --rpc http://127.0.0.1:8545 cadeia

# Saldo VJT de qualquer usuario
go run ./cmd/auditor --rpc http://127.0.0.1:8545 saldo 0xENDERECO

# Historico completo de um itinerario (trechos, valores, motoristas e status)
go run ./cmd/auditor --rpc http://127.0.0.1:8545 itinerario <ID_DA_RESERVA>

# Reputacao completa (media, avaliacoes, no-shows, cancelamentos tardios e denuncias)
go run ./cmd/auditor --rpc http://127.0.0.1:8545 usuario 0xENDERECO
```

---

## 6. Pré-requisitos

- **Docker** (24+) e **Docker Compose** (v2)
- **Go** `1.22+` (compilar com `CGO_ENABLED=0` se não houver compilador C/GCC instalado)
- **Make** (opcional, para usar os atalhos do `Makefile`)

---

## 7. Como Executar (Local e Laboratório LARSID/LADICA)

### 7.1 Execução Local Rápida (3 Nós Geth + 3 Servidores na Mesma Máquina)

```bash
# 1. Subir os 3 nos Geth (Clique PoA) em conteineres isolados
docker compose up -d --build geth1 geth2 geth3

# 2. Aguardar ~6s para os peers se conectarem e realizar o deploy dos contratos
go run ./blockchain/cmd/deploy --rpc http://127.0.0.1:8545

# 3. Subir os 3 servidores das empresas conectados aos respectivos nos Geth
docker compose up -d --build server1 server2 server3

# 4. Executar os clientes CLI (em terminais separados)
# Passageiro na Empresa 1 (Sergipe :2800)
endereco=127.0.0.1:2800 go run ./cmd/passageiro

# Motorista na Empresa 2 (Bahia :2900)
endereco=127.0.0.1:2900 go run ./cmd/motorista
```

### 7.2 Execução em 3 Máquinas Distintas do Laboratório (LARSID / LADICA)

Exemplo com os IPs: Máquina 1 (`192.168.15.111`), Máquina 2 (`192.168.15.112`), Máquina 3 (`192.168.15.113`).

```bash
# 1. Em cada maquina, subir o respectivo no Geth em conteiner isolado:
# Maquina 1 (SE):
make geth NUM=1 IP1=192.168.15.111 IP2=192.168.15.112 IP3=192.168.15.113
# Maquina 2 (BA):
make geth NUM=2 IP1=192.168.15.111 IP2=192.168.15.112 IP3=192.168.15.113
# Maquina 3 (MG):
make geth NUM=3 IP1=192.168.15.111 IP2=192.168.15.112 IP3=192.168.15.113

# 2. Em uma das maquinas (ex.: Maquina 1), implantar os contratos e copiar blockchain/network/contracts.json para as outras:
make deploy RPC=http://192.168.15.111:8545

# 3. Em cada maquina, subir o servidor da respectiva empresa:
make serv NUM=1 IP1=192.168.15.111 IP2=192.168.15.112 IP3=192.168.15.113
make serv NUM=2 IP1=192.168.15.111 IP2=192.168.15.112 IP3=192.168.15.113
make serv NUM=3 IP1=192.168.15.111 IP2=192.168.15.112 IP3=192.168.15.113

# 4. Conectar clientes as suas respectivas empresas:
make pass NUM=1 IP1=192.168.15.111
make moto NUM=2 IP2=192.168.15.112
```

---

## 8. Testes Automatizados e Demonstração de Resiliência

### 8.1 Suíte de Testes Go (Smart Contracts na EVM + 2PC)

```bash
# Testes dos smart contracts (Escrow, Gasto Duplo, Cancelamento On-Chain, Reputacao e ECDSA)
# Linux/macOS:
CGO_ENABLED=0 go test -v -ldflags="-checklinkname=0" ./blockchain/...

# Windows (PowerShell):
$env:CGO_ENABLED='0'; go test -v -ldflags="-checklinkname=0" ./blockchain/...

# Testes 2PC distribuidos (com os 3 servidores rodando):
SERVIDOR1=localhost SERVIDOR2=localhost SERVIDOR3=localhost go test -v ./testes/...
```

Cenários validados automaticamente em [`blockchain/contracts_test.go`](blockchain/contracts_test.go):
1. **Escrow e distribuição atômica multi-empresa** (`TestBlockchain_EscrowEDistribuicaoAtomicaMultiEmpresa`).
2. **Prevenção de gasto duplo** (`TestBlockchain_PrevencaoGastoDuplo`).
3. **Regras de cancelamento on-chain**: dentro do prazo (100%), tardio (70%/30% + ocorrência automática na reputação) e cancelamento pelo motorista (`TestBlockchain_RegrasCancelamentoOnChain`).
4. **Reputação imutável, atribuição de origem e assinatura ECDSA**: rejeição de impostor que não viajou, bloqueio de avaliação duplicada e validação de assinatura (`TestBlockchain_ReputacaoAtribuicaoEImutabilidade`).

### 8.2 Script de Resiliência (Queda de Nó e Adulteração de Histórico)

Com os 3 contêineres Geth em execução (`docker compose up -d geth1 geth2 geth3`):

```bash
chmod +x testes/resiliencia_test.sh
./testes/resiliencia_test.sh
```

O script executa automaticamente:
1. **Queda de nó (`docker stop geth3`)**: comprova que `geth1` e `geth2` continuam minerando blocos normalmente e que `geth3` ressincroniza ao retornar.
2. **Adulteração de histórico**: modifica o `chaindata` de `geth3`, reinicia o contêiner e comprova que `geth1` e `geth2` rejeitam o nó adulterado automaticamente sem intervenção manual.
