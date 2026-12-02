// Ferramenta de deploy dos smart contracts VaiJuntoToken, VaiJuntoReputacao e VaiJuntoEscrow
// na rede privada Geth Clique do consorcio.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"math/big"
	"os"
	"path/filepath"
	"time"

	"vaijunto/blockchain"
	"vaijunto/blockchain/bindings"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
)

func main() {
	rpcURL := flag.String("rpc", "http://127.0.0.1:8545", "URL JSON-RPC de um no Geth ativo")
	nodesFile := flag.String("nodes", filepath.Join("blockchain", "network", "nodes.json"), "Caminho para nodes.json")
	outFile := flag.String("out", filepath.Join("blockchain", "network", "contracts.json"), "Arquivo de saida com enderecos")
	janela := flag.Int64("janela", 120, "Janela de cancelamento gratuito em segundos (padrao 120s para demo)")
	retencao := flag.Int64("retencao", 30, "Percentual retido para motoristas em cancelamento tardio (0-100)")
	flag.Parse()

	dadosNodes, err := os.ReadFile(*nodesFile)
	if err != nil {
		log.Fatalf("erro ao ler %s: %v", *nodesFile, err)
	}
	var nodes []blockchain.NodeConfig
	if err := json.Unmarshal(dadosNodes, &nodes); err != nil || len(nodes) < 3 {
		log.Fatalf("nodes.json invalido: %v", err)
	}

	client, err := ethclient.Dial(*rpcURL)
	if err != nil {
		log.Fatalf("erro ao conectar no RPC %s: %v", *rpcURL, err)
	}
	defer client.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	chainID, err := client.ChainID(ctx)
	if err != nil {
		log.Fatalf("erro ao consultar chainID: %v", err)
	}

	deployerPriv, err := crypto.HexToECDSA(nodes[0].SignerPrivKey)
	if err != nil {
		log.Fatalf("chave privada do deployer invalida: %v", err)
	}
	deployerAddr := crypto.PubkeyToAddress(deployerPriv.PublicKey)

	novoAuth := func() *bind.TransactOpts {
		auth, err := bind.NewKeyedTransactorWithChainID(deployerPriv, chainID)
		if err != nil {
			log.Fatalf("erro ao criar transactor: %v", err)
		}
		nonce, err := client.PendingNonceAt(ctx, deployerAddr)
		if err != nil {
			log.Fatalf("erro ao consultar nonce: %v", err)
		}
		auth.Nonce = big.NewInt(int64(nonce))
		auth.GasLimit = 5_000_000
		auth.GasPrice = big.NewInt(blockchain.GasPricePadrao)
		auth.Context = ctx
		return auth
	}

	esperar := func(nome string, tx *types.Transaction) {
		fmt.Printf("  Aguardando mineracao de %s (tx=%s)...\n", nome, tx.Hash().Hex())
		receipt, err := bind.WaitMined(ctx, client, tx)
		if err != nil {
			log.Fatalf("erro aguardando %s: %v", nome, err)
		}
		if receipt.Status != types.ReceiptStatusSuccessful {
			log.Fatalf("transacao %s falhou na EVM", nome)
		}
	}

	emissores := []common.Address{
		common.HexToAddress(nodes[0].SignerAddress),
		common.HexToAddress(nodes[1].SignerAddress),
		common.HexToAddress(nodes[2].SignerAddress),
	}

	fmt.Printf("Iniciando deploy na rede chainId=%s via %s...\n", chainID.String(), *rpcURL)

	// 1. Deploy VaiJuntoToken
	tokenAddr, txToken, tokenInst, err := bindings.DeployVaiJuntoToken(novoAuth(), client, emissores)
	if err != nil {
		log.Fatalf("erro no deploy do VaiJuntoToken: %v", err)
	}
	esperar("VaiJuntoToken", txToken)
	fmt.Printf("  [OK] VaiJuntoToken: %s\n", tokenAddr.Hex())

	// 2. Deploy VaiJuntoReputacao
	repAddr, txRep, repInst, err := bindings.DeployVaiJuntoReputacao(novoAuth(), client)
	if err != nil {
		log.Fatalf("erro no deploy do VaiJuntoReputacao: %v", err)
	}
	esperar("VaiJuntoReputacao", txRep)
	fmt.Printf("  [OK] VaiJuntoReputacao: %s\n", repAddr.Hex())

	// 3. Deploy VaiJuntoEscrow
	escrowAddr, txEscrow, _, err := bindings.DeployVaiJuntoEscrow(
		novoAuth(),
		client,
		tokenAddr,
		repAddr,
		big.NewInt(*janela),
		big.NewInt(*retencao),
	)
	if err != nil {
		log.Fatalf("erro no deploy do VaiJuntoEscrow: %v", err)
	}
	esperar("VaiJuntoEscrow", txEscrow)
	fmt.Printf("  [OK] VaiJuntoEscrow: %s\n", escrowAddr.Hex())

	// 4. Vincular Escrow ao Token e a Reputacao (imutavel apos esta chamada)
	txVincToken, err := tokenInst.VincularEscrow(novoAuth(), escrowAddr)
	if err != nil {
		log.Fatalf("erro ao vincular escrow no token: %v", err)
	}
	esperar("Token.vincularEscrow", txVincToken)

	txVincRep, err := repInst.VincularEscrow(novoAuth(), escrowAddr)
	if err != nil {
		log.Fatalf("erro ao vincular escrow na reputacao: %v", err)
	}
	esperar("Reputacao.vincularEscrow", txVincRep)

	cfg := blockchain.ContractsConfig{
		ChainID:                    chainID.Int64(),
		TokenAddress:               tokenAddr.Hex(),
		EscrowAddress:              escrowAddr.Hex(),
		ReputacaoAddress:           repAddr.Hex(),
		JanelaCancelamentoGratuito: *janela,
		PercentualRetencaoTardia:   *retencao,
	}

	outBytes, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		log.Fatalf("erro ao serializar contracts.json: %v", err)
	}
	if err := os.WriteFile(*outFile, outBytes, 0644); err != nil {
		log.Fatalf("erro ao gravar %s: %v", *outFile, err)
	}

	fmt.Printf("\nDeploy concluido com sucesso! Enderecos salvos em %s\n", *outFile)
}
