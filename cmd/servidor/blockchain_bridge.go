package main

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"vaijunto/blockchain"
	. "vaijunto/shared"

	"github.com/ethereum/go-ethereum/common"
)

// clienteBC conecta o servidor da empresa ao seu no Geth local.
// Quando GETH_RPC_URL nao esta configurada, permanece nil (compatibilidade com testes legados do Problema 2).
var clienteBC *blockchain.ClienteBlockchain

// InicializarBlockchain conecta o servidor ao no Geth local configurado em cfg.GethRPCURL.
func InicializarBlockchain() {
	if cfg == nil || strings.TrimSpace(cfg.GethRPCURL) == "" {
		log.Println("[BLOCKCHAIN] GETH_RPC_URL nao configurada; rodando em modo legado (sem blockchain).")
		return
	}

	privHex, err := blockchain.CarregarChaveEmpresa(cfg.NodesFile, cfg.ServidorID)
	if err != nil {
		log.Printf("[BLOCKCHAIN] Aviso ao carregar chave da empresa %d: %v", cfg.ServidorID, err)
	}

	// Carrega contracts.json local; se nao existir (ex.: Maquina 2 ou 3 que nao rodou deploy),
	// deriva os enderecos deterministicamente via CREATE (Signer 1, nonces 0, 1 e 2).
	contractsCfg, errCfg := blockchain.CarregarContractsConfig(cfg.ContractsFile)
	if errCfg != nil {
		log.Printf("[BLOCKCHAIN] %s nao encontrado localmente; usando enderecos deterministicos do primeiro deploy.", cfg.ContractsFile)
		contractsCfg, errCfg = blockchain.ContratosDeterministicosPadrao(cfg.NodesFile)
		if errCfg != nil {
			log.Printf("[BLOCKCHAIN] ERRO ao derivar enderecos dos contratos: %v", errCfg)
			return
		}
	}

	// Tenta conectar com retry curto para aguardar inicializacao do container Geth
	var lastErr error
	for tentativa := 1; tentativa <= 10; tentativa++ {
		cb, err := blockchain.NovoClienteComEnderecos(cfg.GethRPCURL, contractsCfg, privHex)
		if err == nil {
			clienteBC = cb
			log.Printf("[BLOCKCHAIN] Conectado ao no Geth %s (chainId=%s | Token=%s | Escrow=%s | Reputacao=%s)",
				cfg.GethRPCURL, cb.ChainID.String(), cb.TokenAddr.Hex(), cb.EscrowAddr.Hex(), cb.RepAddr.Hex())
			return
		}
		lastErr = err
		log.Printf("[BLOCKCHAIN] Tentativa %d/10 aguardando Geth/contratos (%v)...", tentativa, err)
		time.Sleep(2 * time.Second)
	}
	log.Printf("[BLOCKCHAIN] ATENCAO: nao foi possivel conectar ao no Geth (%v). Operacoes on-chain indisponiveis.", lastErr)
}

// obterWalletUsuario retorna o endereco Ethereum cadastrado para um motorista ou passageiro local.
func obterWalletUsuario(user string, ehMotorista bool) string {
	var mapa = &Passageiros
	if ehMotorista {
		mapa = &Motoristas
	}
	if val, ok := mapa.Load(user); ok {
		return val.(*Usuario).Wallet
	}
	return ""
}

// proverGasInicialAsync envia ETH nativo inicial na rede privada para a carteira do usuario recem-cadastrado.
func proverGasInicialAsync(walletAddr string) {
	if clienteBC == nil || !common.IsHexAddress(walletAddr) {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		if err := clienteBC.EnviarGasInicial(ctx, common.HexToAddress(walletAddr)); err != nil {
			log.Printf("[BLOCKCHAIN] Erro ao enviar gas inicial para %s: %v", walletAddr, err)
		} else {
			log.Printf("[BLOCKCHAIN] Gas inicial garantido para carteira %s", walletAddr)
		}
	}()
}

// handleGetBlockchainParams retorna parametros (chainId, enderecos dos contratos, nonce e saldo)
// para que o cliente monte e assine sua transacao localmente com sua chave privada ECDSA.
func handleGetBlockchainParams(user string, ehMotorista bool) Resposta {
	if clienteBC == nil {
		return Resposta{Status: "FALHA", Message: "Blockchain nao habilitada neste servidor."}
	}
	wallet := obterWalletUsuario(user, ehMotorista)
	if !common.IsHexAddress(wallet) {
		return Resposta{Status: "FALHA", Message: "Usuario nao possui carteira Ethereum vinculada."}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	addr := common.HexToAddress(wallet)
	nonce, err := clienteBC.ConsultarNonce(ctx, addr)
	if err != nil {
		return Resposta{Status: "FALHA", Message: fmt.Sprintf("Erro ao consultar nonce: %v", err)}
	}
	saldo, err := clienteBC.ConsultarSaldoVJT(ctx, addr)
	if err != nil {
		return Resposta{Status: "FALHA", Message: fmt.Sprintf("Erro ao consultar saldo VJT: %v", err)}
	}

	return Resposta{
		Status:        "SUCESSO",
		Message:       "Parametros blockchain carregados.",
		ChainID:       clienteBC.ChainID.Int64(),
		EscrowAddr:    clienteBC.EscrowAddr.Hex(),
		ReputacaoAddr: clienteBC.RepAddr.Hex(),
		Nonce:         nonce,
		SaldoVJT:      blockchain.CentavosParaReais(saldo),
	}
}

// handleConsultarSaldo consulta o saldo VJT do usuario diretamente no contrato VaiJuntoToken.
func handleConsultarSaldo(user string, ehMotorista bool) Resposta {
	if clienteBC == nil {
		return Resposta{Status: "FALHA", Message: "Blockchain nao habilitada neste servidor."}
	}
	wallet := obterWalletUsuario(user, ehMotorista)
	if !common.IsHexAddress(wallet) {
		return Resposta{Status: "FALHA", Message: "Usuario nao possui carteira Ethereum vinculada."}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	saldo, err := clienteBC.ConsultarSaldoVJT(ctx, common.HexToAddress(wallet))
	if err != nil {
		return Resposta{Status: "FALHA", Message: fmt.Sprintf("Erro ao consultar saldo: %v", err)}
	}
	vjt := blockchain.CentavosParaReais(saldo)
	return Resposta{
		Status:   "SUCESSO",
		Message:  fmt.Sprintf("Saldo atual: %.2f VJT (Carteira %s)", vjt, wallet),
		SaldoVJT: vjt,
	}
}

// handleRecarregarCreditos emite creditos VJT (mint) via conta autorizada da empresa do usuario.
func handleRecarregarCreditos(user string, valor float64) Resposta {
	if clienteBC == nil {
		return Resposta{Status: "FALHA", Message: "Blockchain nao habilitada neste servidor."}
	}
	if valor <= 0 {
		return Resposta{Status: "FALHA", Message: "Valor de recarga deve ser positivo."}
	}
	wallet := obterWalletUsuario(user, false)
	if !common.IsHexAddress(wallet) {
		return Resposta{Status: "FALHA", Message: "Passageiro nao possui carteira Ethereum vinculada."}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	addr := common.HexToAddress(wallet)
	// Garante tambem ETH para gas antes da primeira operacao
	_ = clienteBC.EnviarGasInicial(ctx, addr)

	txHash, err := clienteBC.EmitirCreditosVJT(ctx, addr, blockchain.ReaisParaCentavos(valor))
	if err != nil {
		return Resposta{Status: "FALHA", Message: fmt.Sprintf("Erro ao emitir creditos VJT: %v", err)}
	}
	saldo, _ := clienteBC.ConsultarSaldoVJT(ctx, addr)
	vjt := blockchain.CentavosParaReais(saldo)

	return Resposta{
		Status:   "SUCESSO",
		Message:  fmt.Sprintf("Recarga de %.2f VJT confirmada! Saldo atual: %.2f VJT", valor, vjt),
		SaldoVJT: vjt,
		TxHash:   txHash.Hex(),
	}
}

// submeterRawTxAutenticada valida se a transacao foi assinada pela carteira do proprio usuario logado
// e a submete ao no Geth local aguardando mineracao e recibo de sucesso.
func submeterRawTxAutenticada(user string, ehMotorista bool, rawTxHex string) (string, error) {
	if clienteBC == nil {
		return "", fmt.Errorf("blockchain nao habilitada neste servidor")
	}
	if strings.TrimSpace(rawTxHex) == "" {
		return "", fmt.Errorf("transacao assinada (raw_tx) obrigatoria para esta operacao")
	}
	wallet := obterWalletUsuario(user, ehMotorista)
	if !common.IsHexAddress(wallet) {
		return "", fmt.Errorf("usuario '%s' nao possui carteira vinculada", user)
	}

	remetente, err := clienteBC.RemetenteRawTx(rawTxHex)
	if err != nil {
		return "", fmt.Errorf("assinatura da transacao invalida: %w", err)
	}
	if !strings.EqualFold(remetente.Hex(), wallet) {
		return "", fmt.Errorf("rejeitado: transacao assinada por %s nao pertence ao usuario %s (%s)",
			remetente.Hex(), user, wallet)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()

	txHash, err := clienteBC.EnviarRawTx(ctx, rawTxHex)
	if err != nil {
		return "", err
	}
	return txHash.Hex(), nil
}

// buscarNomePorWallet tenta resolver o nome amigavel de um usuario local a partir do endereco Ethereum.
func buscarNomePorWallet(wallet string) string {
	var encontrado string
	Motoristas.Range(func(k, v interface{}) bool {
		if strings.EqualFold(v.(*Usuario).Wallet, wallet) {
			encontrado = k.(string)
			return false
		}
		return true
	})
	if encontrado != "" {
		return encontrado
	}
	Passageiros.Range(func(k, v interface{}) bool {
		if strings.EqualFold(v.(*Usuario).Wallet, wallet) {
			encontrado = k.(string)
			return false
		}
		return true
	})
	return encontrado
}

// handleListarItinerariosOnChain consulta diretamente na blockchain todos os itinerarios em que o usuario participou.
// Permite que o CLI ofereca selecao numerada para avaliar ou denunciar sem que o usuario precise digitar enderecos 0x.
func handleListarItinerariosOnChain(user string, ehMotorista bool) Resposta {
	if clienteBC == nil {
		return Resposta{Status: "FALHA", Message: "Blockchain nao habilitada neste servidor."}
	}
	wallet := obterWalletUsuario(user, ehMotorista)
	if !common.IsHexAddress(wallet) {
		return Resposta{Status: "FALHA", Message: "Usuario nao possui carteira Ethereum vinculada."}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	lista, err := clienteBC.ListarItinerariosDoUsuario(ctx, common.HexToAddress(wallet))
	if err != nil {
		return Resposta{Status: "FALHA", Message: fmt.Sprintf("Erro ao listar itinerarios na blockchain: %v", err)}
	}

	resumos := make([]ItinerarioOnChainResumo, 0, len(lista))
	for _, it := range lista {
		trechos := make([]TrechoOnChainResumo, 0, len(it.Trechos))
		for _, t := range it.Trechos {
			trechos = append(trechos, TrechoOnChainResumo{
				MotoristaNome:   buscarNomePorWallet(t.Motorista),
				MotoristaWallet: t.Motorista,
				EmpresaID:       t.EmpresaID,
				ValorVJT:        t.ValorVJT,
				Concluido:       t.Concluido,
			})
		}
		resumos = append(resumos, ItinerarioOnChainResumo{
			IDHex:            it.ID,
			Status:           it.Status,
			PassageiroNome:   buscarNomePorWallet(it.Passageiro),
			PassageiroWallet: it.Passageiro,
			ValorTotalVJT:    it.ValorTotalVJT,
			Trechos:          trechos,
		})
	}

	return Resposta{
		Status:             "SUCESSO",
		Message:            fmt.Sprintf("%d itinerario(s) encontrado(s) na blockchain.", len(resumos)),
		ItinerariosOnChain: resumos,
	}
}

// handleConsultarReputacao consulta a reputacao publica e imutavel de qualquer usuario (aceita nome local ou endereco 0x...).
func handleConsultarReputacao(alvo string) Resposta {
	if clienteBC == nil {
		return Resposta{Status: "FALHA", Message: "Blockchain nao habilitada neste servidor."}
	}
	alvoWallet := strings.TrimSpace(alvo)
	if !common.IsHexAddress(alvoWallet) {
		// Tenta resolver pelo nome de usuario local (motorista ou passageiro)
		if w := obterWalletUsuario(alvoWallet, true); common.IsHexAddress(w) {
			alvoWallet = w
		} else if w := obterWalletUsuario(alvoWallet, false); common.IsHexAddress(w) {
			alvoWallet = w
		}
	}
	if !common.IsHexAddress(alvoWallet) {
		return Resposta{Status: "FALHA", Message: "Usuario ou endereco Ethereum nao encontrado."}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	rep, err := clienteBC.ConsultarReputacao(ctx, common.HexToAddress(alvoWallet))
	if err != nil {
		return Resposta{Status: "FALHA", Message: fmt.Sprintf("Erro ao consultar reputacao: %v", err)}
	}

	detalhes := make([]string, 0, len(rep.Avaliacoes)+len(rep.Ocorrencias))
	for _, a := range rep.Avaliacoes {
		detalhes = append(detalhes, fmt.Sprintf("[AVALIACAO] Nota %d/5 por %s: \"%s\"", a.Nota, a.Avaliador, a.Comentario))
	}
	for _, o := range rep.Ocorrencias {
		detalhes = append(detalhes, fmt.Sprintf("[%s] Autor %s: \"%s\"", o.Tipo, o.Autor, o.Descricao))
	}

	return Resposta{
		Status:  "SUCESSO",
		Message: fmt.Sprintf("Reputacao de %s: media %.2f (%d avaliacoes, %d ocorrencias)", rep.Endereco, rep.MediaNotas, rep.TotalAvaliacoes, rep.TotalOcorrencias),
		Reputacao: &ReputacaoResumo{
			Endereco:         rep.Endereco,
			MediaNotas:       rep.MediaNotas,
			TotalAvaliacoes:  rep.TotalAvaliacoes,
			TotalOcorrencias: rep.TotalOcorrencias,
			Detalhes:         detalhes,
		},
	}
}
