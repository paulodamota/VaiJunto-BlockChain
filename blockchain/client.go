package blockchain

import (
	"context"
	"crypto/ecdsa"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/big"
	"os"
	"strings"
	"sync"
	"time"

	"vaijunto/blockchain/bindings"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
)

// ContractsConfig armazena os enderecos dos smart contracts implantados na rede do consorcio.
type ContractsConfig struct {
	ChainID                    int64  `json:"chain_id"`
	TokenAddress               string `json:"token_address"`
	EscrowAddress              string `json:"escrow_address"`
	ReputacaoAddress           string `json:"reputacao_address"`
	JanelaCancelamentoGratuito int64  `json:"janela_cancelamento_gratuito"`
	PercentualRetencaoTardia   int64  `json:"percentual_retencao_tardia"`
}

// NodeConfig espelha a estrutura gerada em blockchain/network/nodes.json.
type NodeConfig struct {
	ID            int    `json:"id"`
	Nome          string `json:"nome"`
	SignerAddress string `json:"signer_address"`
	SignerPrivKey string `json:"signer_privkey"`
	NodeKey       string `json:"nodekey"`
	EnodePubKey   string `json:"enode_pubkey"`
	RPCPort       int    `json:"rpc_port"`
	P2PPort       int    `json:"p2p_port"`
}

// TrechoAuditoria representa um trecho registrado on-chain no VaiJuntoEscrow.
type TrechoAuditoria struct {
	Motorista      string  `json:"motorista"`
	ValorVJT       float64 `json:"valor_vjt"`
	EmpresaID      uint8   `json:"empresa_id"`
	HorarioPartida int64   `json:"horario_partida"`
	Concluido      bool    `json:"concluido"`
}

// ItinerarioAuditoria representa o estado completo de um itinerario consultado diretamente na blockchain.
type ItinerarioAuditoria struct {
	ID                  string            `json:"id"`
	Passageiro          string            `json:"passageiro"`
	ValorTotalVJT       float64           `json:"valor_total_vjt"`
	HorarioPartidaGeral int64             `json:"horario_partida_geral"`
	Status              string            `json:"status"`
	CriadoEm            int64             `json:"criado_em"`
	FinalizadoEm        int64             `json:"finalizado_em"`
	Trechos             []TrechoAuditoria `json:"trechos"`
}

// AvaliacaoAuditoria representa uma avaliacao publica e imutavel consultada na blockchain.
type AvaliacaoAuditoria struct {
	ItinerarioIDHex string `json:"itinerario_id_hex"`
	Avaliador       string `json:"avaliador"`
	Avaliado        string `json:"avaliado"`
	Nota            uint8  `json:"nota"`
	Comentario      string `json:"comentario"`
	Timestamp       int64  `json:"timestamp"`
}

// OcorrenciaAuditoria representa uma ocorrencia (no-show, cancelamento tardio, denuncia) na blockchain.
type OcorrenciaAuditoria struct {
	ItinerarioIDHex string `json:"itinerario_id_hex"`
	Autor           string `json:"autor"`
	Alvo            string `json:"alvo"`
	Tipo            string `json:"tipo"`
	Descricao       string `json:"descricao"`
	Timestamp       int64  `json:"timestamp"`
}

// ReputacaoAuditoria agrega a reputacao completa de um usuario a partir do contrato VaiJuntoReputacao.
type ReputacaoAuditoria struct {
	Endereco        string                `json:"endereco"`
	MediaNotas      float64               `json:"media_notas"`
	TotalAvaliacoes uint64                `json:"total_avaliacoes"`
	TotalOcorrencias uint64               `json:"total_ocorrencias"`
	Avaliacoes      []AvaliacaoAuditoria  `json:"avaliacoes"`
	Ocorrencias     []OcorrenciaAuditoria `json:"ocorrencias"`
}

// ClienteBlockchain encapsula a comunicacao via go-ethereum (ethclient) com um no Geth da rede.
type ClienteBlockchain struct {
	RPCURL    string
	Client    *ethclient.Client
	ChainID   *big.Int
	Config    ContractsConfig
	TokenAddr common.Address
	EscrowAddr common.Address
	RepAddr   common.Address

	Token     *bindings.VaiJuntoToken
	Escrow    *bindings.VaiJuntoEscrow
	Reputacao *bindings.VaiJuntoReputacao

	empresaPriv *ecdsa.PrivateKey
	empresaAddr common.Address
	muTx        sync.Mutex
}

// CarregarContractsConfig le o arquivo JSON gerado pelo deploy.
func CarregarContractsConfig(caminho string) (ContractsConfig, error) {
	var cfg ContractsConfig
	dados, err := os.ReadFile(caminho)
	if err != nil {
		return cfg, fmt.Errorf("erro ao ler arquivo de contratos (%s): %w", caminho, err)
	}
	if err := json.Unmarshal(dados, &cfg); err != nil {
		return cfg, fmt.Errorf("erro ao decodificar contracts.json: %w", err)
	}
	return cfg, nil
}

// ContratosDeterministicosPadrao deriva os enderecos dos 3 contratos a partir do Signer 1 (nonces 0, 1 e 2).
// Como o CREATE do Ethereum e deterministico (keccak256(RLP(deployer, nonce))), as Maquinas 2 e 3
// conseguem descobrir os contratos automaticamente mesmo sem copiar o contracts.json da Maquina 1.
func ContratosDeterministicosPadrao(nodesPath string) (ContractsConfig, error) {
	dados, err := os.ReadFile(nodesPath)
	if err != nil {
		return ContractsConfig{}, fmt.Errorf("erro ao ler nodes.json (%s): %w", nodesPath, err)
	}
	var nodes []NodeConfig
	if err := json.Unmarshal(dados, &nodes); err != nil || len(nodes) == 0 {
		return ContractsConfig{}, fmt.Errorf("nodes.json invalido")
	}
	deployer := common.HexToAddress(nodes[0].SignerAddress)
	return ContractsConfig{
		ChainID:                    13370,
		TokenAddress:               crypto.CreateAddress(deployer, 0).Hex(),
		ReputacaoAddress:           crypto.CreateAddress(deployer, 1).Hex(),
		EscrowAddress:              crypto.CreateAddress(deployer, 2).Hex(),
		JanelaCancelamentoGratuito: 120,
		PercentualRetencaoTardia:   30,
	}, nil
}

// CarregarChaveEmpresa carrega a chave privada do signer da empresa (1=SE, 2=BA, 3=MG) em nodes.json.
func CarregarChaveEmpresa(nodesPath string, servidorID int) (string, error) {
	dados, err := os.ReadFile(nodesPath)
	if err != nil {
		return "", fmt.Errorf("erro ao ler nodes.json (%s): %w", nodesPath, err)
	}
	var nodes []NodeConfig
	if err := json.Unmarshal(dados, &nodes); err != nil {
		return "", fmt.Errorf("erro ao decodificar nodes.json: %w", err)
	}
	for _, n := range nodes {
		if n.ID == servidorID {
			return n.SignerPrivKey, nil
		}
	}
	return "", fmt.Errorf("servidor ID %d nao encontrado em %s", servidorID, nodesPath)
}

// NovoCliente conecta a um no Geth usando o arquivo contracts.json e opcionalmente a chave da empresa.
func NovoCliente(rpcURL string, contractsPath string, empresaPrivKeyHex string) (*ClienteBlockchain, error) {
	cfg, err := CarregarContractsConfig(contractsPath)
	if err != nil {
		return nil, err
	}
	return NovoClienteComEnderecos(rpcURL, cfg, empresaPrivKeyHex)
}

// NovoClienteComEnderecos inicializa o cliente diretamente com uma ContractsConfig em memoria.
func NovoClienteComEnderecos(rpcURL string, cfg ContractsConfig, empresaPrivKeyHex string) (*ClienteBlockchain, error) {
	client, err := ethclient.Dial(rpcURL)
	if err != nil {
		return nil, fmt.Errorf("falha ao conectar no RPC Geth (%s): %w", rpcURL, err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	chainID, err := client.ChainID(ctx)
	if err != nil {
		client.Close()
		return nil, fmt.Errorf("falha ao consultar chainID em %s: %w", rpcURL, err)
	}

	tokenAddr := common.HexToAddress(cfg.TokenAddress)
	escrowAddr := common.HexToAddress(cfg.EscrowAddress)
	repAddr := common.HexToAddress(cfg.ReputacaoAddress)

	token, err := bindings.NewVaiJuntoToken(tokenAddr, client)
	if err != nil {
		client.Close()
		return nil, err
	}
	escrow, err := bindings.NewVaiJuntoEscrow(escrowAddr, client)
	if err != nil {
		client.Close()
		return nil, err
	}
	rep, err := bindings.NewVaiJuntoReputacao(repAddr, client)
	if err != nil {
		client.Close()
		return nil, err
	}

	cb := &ClienteBlockchain{
		RPCURL:     rpcURL,
		Client:     client,
		ChainID:    chainID,
		Config:     cfg,
		TokenAddr:  tokenAddr,
		EscrowAddr: escrowAddr,
		RepAddr:    repAddr,
		Token:      token,
		Escrow:     escrow,
		Reputacao:  rep,
	}

	if strings.TrimSpace(empresaPrivKeyHex) != "" {
		priv, err := crypto.HexToECDSA(strings.TrimPrefix(strings.TrimSpace(empresaPrivKeyHex), "0x"))
		if err != nil {
			client.Close()
			return nil, fmt.Errorf("chave privada da empresa invalida: %w", err)
		}
		cb.empresaPriv = priv
		cb.empresaAddr = crypto.PubkeyToAddress(priv.PublicKey)
	}

	return cb, nil
}

// Close encerra a conexao RPC com o no Geth.
func (cb *ClienteBlockchain) Close() {
	if cb != nil && cb.Client != nil {
		cb.Client.Close()
	}
}

// EnviarRawTx atua como mero relay de uma transacao ja assinada criptograficamente pelo cliente.
// O servidor nao consegue alterar nenhum campo sem invalidar a assinatura ECDSA.
func (cb *ClienteBlockchain) EnviarRawTx(ctx context.Context, rawTxHex string) (common.Hash, error) {
	rawBytes, err := hex.DecodeString(strings.TrimPrefix(strings.TrimSpace(rawTxHex), "0x"))
	if err != nil {
		return common.Hash{}, fmt.Errorf("rawTx hex invalida: %w", err)
	}

	var tx types.Transaction
	if err := tx.UnmarshalBinary(rawBytes); err != nil {
		return common.Hash{}, fmt.Errorf("falha ao decodificar transacao RLP: %w", err)
	}

	if err := cb.Client.SendTransaction(ctx, &tx); err != nil {
		return common.Hash{}, fmt.Errorf("falha ao enviar transacao para o no Geth: %w", err)
	}

	receipt, err := bind.WaitMined(ctx, cb.Client, &tx)
	if err != nil {
		return tx.Hash(), fmt.Errorf("erro ao aguardar mineracao da tx %s: %w", tx.Hash().Hex(), err)
	}
	if receipt.Status != types.ReceiptStatusSuccessful {
		return tx.Hash(), fmt.Errorf("transacao %s revertida pela EVM (verifique saldo, permissao ou prazo)", tx.Hash().Hex())
	}
	return tx.Hash(), nil
}

// RemetenteRawTx extrai o endereco Ethereum que assinou a transacao rawTxHex.
func (cb *ClienteBlockchain) RemetenteRawTx(rawTxHex string) (common.Address, error) {
	rawBytes, err := hex.DecodeString(strings.TrimPrefix(strings.TrimSpace(rawTxHex), "0x"))
	if err != nil {
		return common.Address{}, err
	}
	var tx types.Transaction
	if err := tx.UnmarshalBinary(rawBytes); err != nil {
		return common.Address{}, err
	}
	signer := types.LatestSignerForChainID(cb.ChainID)
	return types.Sender(signer, &tx)
}

// EnviarGasInicial transfere ETH nativo da empresa para a carteira do usuario na rede privada
// (apenas se o saldo ETH for inferior a 0.05 ETH), permitindo que ele envie transacoes assinadas.
func (cb *ClienteBlockchain) EnviarGasInicial(ctx context.Context, destino common.Address) error {
	if cb.empresaPriv == nil {
		return fmt.Errorf("cliente blockchain sem chave de empresa configurada")
	}

	saldoAtual, err := cb.Client.BalanceAt(ctx, destino, nil)
	if err != nil {
		return err
	}
	minimo := big.NewInt(50_000_000_000_000_000) // 0.05 ETH
	if saldoAtual.Cmp(minimo) >= 0 {
		return nil
	}

	cb.muTx.Lock()
	defer cb.muTx.Unlock()

	nonce, err := cb.Client.PendingNonceAt(ctx, cb.empresaAddr)
	if err != nil {
		return err
	}
	valorEnvio := big.NewInt(500_000_000_000_000_000) // 0.5 ETH
	tx := types.NewTransaction(nonce, destino, valorEnvio, 21000, big.NewInt(GasPricePadrao), nil)
	signedTx, err := types.SignTx(tx, types.LatestSignerForChainID(cb.ChainID), cb.empresaPriv)
	if err != nil {
		return err
	}
	if err := cb.Client.SendTransaction(ctx, signedTx); err != nil {
		return err
	}
	receipt, err := bind.WaitMined(ctx, cb.Client, signedTx)
	if err != nil {
		return err
	}
	if receipt.Status != types.ReceiptStatusSuccessful {
		return fmt.Errorf("falha ao enviar ETH inicial para %s", destino.Hex())
	}
	return nil
}

// EmitirCreditosVJT chama Token.Mint usando a conta autorizada da empresa (recarga de creditos).
func (cb *ClienteBlockchain) EmitirCreditosVJT(ctx context.Context, destino common.Address, valorCentavos *big.Int) (common.Hash, error) {
	if cb.empresaPriv == nil {
		return common.Hash{}, fmt.Errorf("cliente blockchain sem chave de empresa configurada")
	}

	cb.muTx.Lock()
	defer cb.muTx.Unlock()

	auth, err := bind.NewKeyedTransactorWithChainID(cb.empresaPriv, cb.ChainID)
	if err != nil {
		return common.Hash{}, err
	}
	nonce, err := cb.Client.PendingNonceAt(ctx, cb.empresaAddr)
	if err != nil {
		return common.Hash{}, err
	}
	auth.Nonce = big.NewInt(int64(nonce))
	auth.GasLimit = 300_000
	auth.GasPrice = big.NewInt(GasPricePadrao)
	auth.Context = ctx

	tx, err := cb.Token.Mint(auth, destino, valorCentavos)
	if err != nil {
		return common.Hash{}, fmt.Errorf("erro ao emitir VJT: %w", err)
	}
	receipt, err := bind.WaitMined(ctx, cb.Client, tx)
	if err != nil {
		return tx.Hash(), err
	}
	if receipt.Status != types.ReceiptStatusSuccessful {
		return tx.Hash(), fmt.Errorf("mint VJT revertido pela EVM")
	}
	return tx.Hash(), nil
}

// ConsultarNonce retorna o proximo nonce pendente de um endereco na rede.
func (cb *ClienteBlockchain) ConsultarNonce(ctx context.Context, addr common.Address) (uint64, error) {
	return cb.Client.PendingNonceAt(ctx, addr)
}

// ConsultarSaldoVJT consulta o saldo em centavos de VJT diretamente no contrato VaiJuntoToken.
func (cb *ClienteBlockchain) ConsultarSaldoVJT(ctx context.Context, addr common.Address) (*big.Int, error) {
	return cb.Token.BalanceOf(&bind.CallOpts{Context: ctx}, addr)
}

func nomeStatusItinerario(s uint8) string {
	switch s {
	case 0:
		return "INEXISTENTE"
	case 1:
		return "RESERVADO"
	case 2:
		return "CONCLUIDO"
	case 3:
		return "CANCELADO_PASSAGEIRO"
	case 4:
		return "CANCELADO_MOTORISTA"
	case 5:
		return "NO_SHOW"
	default:
		return fmt.Sprintf("DESCONHECIDO(%d)", s)
	}
}

func nomeTipoOcorrencia(t uint8) string {
	switch t {
	case 0:
		return "NO_SHOW"
	case 1:
		return "CANCELAMENTO_TARDIO"
	case 2:
		return "DENUNCIA"
	case 3:
		return "CANCELAMENTO_MOTORISTA"
	default:
		return fmt.Sprintf("DESCONHECIDO(%d)", t)
	}
}

// ConsultarItinerario consulta o estado completo e os trechos de um itinerario on-chain.
func (cb *ClienteBlockchain) ConsultarItinerario(ctx context.Context, id string) (*ItinerarioAuditoria, error) {
	idBytes := ItinerarioIDToBytes32(id)
	return cb.consultarItinerarioPorBytes32(ctx, id, idBytes)
}

func (cb *ClienteBlockchain) consultarItinerarioPorBytes32(ctx context.Context, labelID string, idBytes [32]byte) (*ItinerarioAuditoria, error) {
	opts := &bind.CallOpts{Context: ctx}
	it, err := cb.Escrow.Itinerarios(opts, idBytes)
	if err != nil {
		return nil, err
	}
	if it.Status == 0 {
		return nil, fmt.Errorf("itinerario nao encontrado na blockchain")
	}

	trechosOnChain, err := cb.Escrow.ObterTrechos(opts, idBytes)
	if err != nil {
		return nil, err
	}

	trechos := make([]TrechoAuditoria, 0, len(trechosOnChain))
	for _, t := range trechosOnChain {
		trechos = append(trechos, TrechoAuditoria{
			Motorista:      t.Motorista.Hex(),
			ValorVJT:       CentavosParaReais(t.Valor),
			EmpresaID:      t.EmpresaId,
			HorarioPartida: t.HorarioPartida.Int64(),
			Concluido:      t.Concluido,
		})
	}

	return &ItinerarioAuditoria{
		ID:                  labelID,
		Passageiro:          it.Passageiro.Hex(),
		ValorTotalVJT:       CentavosParaReais(it.ValorTotal),
		HorarioPartidaGeral: it.HorarioPartidaGeral.Int64(),
		Status:              nomeStatusItinerario(it.Status),
		CriadoEm:            it.CriadoEm.Int64(),
		FinalizadoEm:        it.FinalizadoEm.Int64(),
		Trechos:             trechos,
	}, nil
}

// ListarItinerariosDoUsuario consulta todos os itinerarios on-chain nos quais o endereco participou.
func (cb *ClienteBlockchain) ListarItinerariosDoUsuario(ctx context.Context, addr common.Address) ([]ItinerarioAuditoria, error) {
	opts := &bind.CallOpts{Context: ctx}
	ids, err := cb.Escrow.ObterItinerariosDoUsuario(opts, addr)
	if err != nil {
		return nil, err
	}
	vistos := make(map[[32]byte]bool)
	res := make([]ItinerarioAuditoria, 0, len(ids))
	for _, idBytes := range ids {
		if vistos[idBytes] {
			continue
		}
		vistos[idBytes] = true
		idHex := "0x" + hex.EncodeToString(idBytes[:])
		it, err := cb.consultarItinerarioPorBytes32(ctx, idHex, idBytes)
		if err != nil {
			continue
		}
		res = append(res, *it)
	}
	return res, nil
}

// ConsultarReputacao consulta a reputacao publica, avaliacoes e ocorrencias de qualquer usuario.
func (cb *ClienteBlockchain) ConsultarReputacao(ctx context.Context, addr common.Address) (*ReputacaoAuditoria, error) {
	opts := &bind.CallOpts{Context: ctx}
	resumo, err := cb.Reputacao.ObterResumoReputacao(opts, addr)
	if err != nil {
		return nil, err
	}
	avals, err := cb.Reputacao.ObterAvaliacoes(opts, addr)
	if err != nil {
		return nil, err
	}
	ocors, err := cb.Reputacao.ObterOcorrencias(opts, addr)
	if err != nil {
		return nil, err
	}

	media := 0.0
	if resumo.TotalAvaliacoes.Uint64() > 0 {
		media = float64(resumo.SomaNotas.Uint64()) / float64(resumo.TotalAvaliacoes.Uint64())
	}

	listaAvals := make([]AvaliacaoAuditoria, 0, len(avals))
	for _, a := range avals {
		listaAvals = append(listaAvals, AvaliacaoAuditoria{
			ItinerarioIDHex: "0x" + hex.EncodeToString(a.ItinerarioId[:]),
			Avaliador:       a.Avaliador.Hex(),
			Avaliado:        a.Avaliado.Hex(),
			Nota:            a.Nota,
			Comentario:      a.Comentario,
			Timestamp:       a.Timestamp.Int64(),
		})
	}

	listaOcors := make([]OcorrenciaAuditoria, 0, len(ocors))
	for _, o := range ocors {
		listaOcors = append(listaOcors, OcorrenciaAuditoria{
			ItinerarioIDHex: "0x" + hex.EncodeToString(o.ItinerarioId[:]),
			Autor:           o.Autor.Hex(),
			Alvo:            o.Alvo.Hex(),
			Tipo:            nomeTipoOcorrencia(o.Tipo),
			Descricao:       o.Descricao,
			Timestamp:       o.Timestamp.Int64(),
		})
	}

	return &ReputacaoAuditoria{
		Endereco:         addr.Hex(),
		MediaNotas:       media,
		TotalAvaliacoes:  resumo.TotalAvaliacoes.Uint64(),
		TotalOcorrencias: resumo.TotalOcorrencias.Uint64(),
		Avaliacoes:       listaAvals,
		Ocorrencias:      listaOcors,
	}, nil
}

// ConsultarInfoCadeia retorna o numero e o hash do bloco mais recente do no conectado.
func (cb *ClienteBlockchain) ConsultarInfoCadeia(ctx context.Context) (uint64, common.Hash, error) {
	header, err := cb.Client.HeaderByNumber(ctx, nil)
	if err != nil {
		return 0, common.Hash{}, err
	}
	return header.Number.Uint64(), header.Hash(), nil
}
