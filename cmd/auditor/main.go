// Ferramenta de Auditoria Independente do Consorcio VaiJunto.
// Conecta-se diretamente a qualquer no Geth via JSON-RPC, sem depender dos servidores de nenhuma empresa,
// permitindo auditar saldos VJT, historico completo de itinerarios, reputacao/ocorrencias e estado da cadeia.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"vaijunto/blockchain"

	"github.com/ethereum/go-ethereum/common"
)

func main() {
	rpcURL := flag.String("rpc", "http://127.0.0.1:8545", "URL JSON-RPC de qualquer no Geth do consorcio")
	contractsFile := flag.String("contracts", filepath.Join("blockchain", "network", "contracts.json"), "Arquivo contracts.json")
	nodesFile := flag.String("nodes", filepath.Join("blockchain", "network", "nodes.json"), "Arquivo nodes.json (fallback deterministico)")
	flag.Parse()

	args := flag.Args()
	if len(args) < 1 {
		imprimirUso()
		os.Exit(1)
	}

	contractsCfg, err := blockchain.CarregarContractsConfig(*contractsFile)
	if err != nil {
		contractsCfg, err = blockchain.ContratosDeterministicosPadrao(*nodesFile)
		if err != nil {
			log.Fatalf("Falha ao carregar enderecos dos contratos: %v", err)
		}
	}

	cb, err := blockchain.NovoClienteComEnderecos(*rpcURL, contractsCfg, "")
	if err != nil {
		log.Fatalf("Falha ao conectar no no Geth (%s): %v", *rpcURL, err)
	}
	defer cb.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	cmd := args[0]
	switch cmd {
	case "cadeia":
		bloco, hash, err := cb.ConsultarInfoCadeia(ctx)
		if err != nil {
			log.Fatalf("Erro ao consultar cadeia: %v", err)
		}
		fmt.Printf("=== AUDITORIA DA CADEIA (RPC: %s) ===\n", *rpcURL)
		fmt.Printf("ChainID      : %s\n", cb.ChainID.String())
		fmt.Printf("Ultimo Bloco : #%d\n", bloco)
		fmt.Printf("Block Hash   : %s\n", hash.Hex())
		fmt.Printf("Token (VJT)  : %s\n", cb.TokenAddr.Hex())
		fmt.Printf("Escrow       : %s\n", cb.EscrowAddr.Hex())
		fmt.Printf("Reputacao    : %s\n", cb.RepAddr.Hex())

	case "saldo":
		if len(args) < 2 || !common.IsHexAddress(args[1]) {
			log.Fatal("Uso: auditor saldo <0xENDERECO>")
		}
		addr := common.HexToAddress(args[1])
		saldo, err := cb.ConsultarSaldoVJT(ctx, addr)
		if err != nil {
			log.Fatalf("Erro ao consultar saldo: %v", err)
		}
		fmt.Printf("=== AUDITORIA DE SALDO (RPC: %s) ===\n", *rpcURL)
		fmt.Printf("Endereco : %s\n", addr.Hex())
		fmt.Printf("Saldo    : %.2f VJT (%s centavos)\n", blockchain.CentavosParaReais(saldo), saldo.String())

	case "itinerario":
		if len(args) < 2 {
			log.Fatal("Uso: auditor itinerario <ID_DA_RESERVA_OU_0xHASH>")
		}
		it, err := cb.ConsultarItinerario(ctx, args[1])
		if err != nil {
			log.Fatalf("Erro ao auditar itinerario: %v", err)
		}
		fmt.Printf("=== AUDITORIA DE ITINERARIO (RPC: %s) ===\n", *rpcURL)
		fmt.Printf("ID             : %s\n", it.ID)
		fmt.Printf("Status         : %s\n", it.Status)
		fmt.Printf("Passageiro     : %s\n", it.Passageiro)
		fmt.Printf("Valor Total    : %.2f VJT\n", it.ValorTotalVJT)
		fmt.Printf("Criado em      : %s\n", time.Unix(it.CriadoEm, 0).Format(time.RFC3339))
		if it.FinalizadoEm > 0 {
			fmt.Printf("Finalizado em  : %s\n", time.Unix(it.FinalizadoEm, 0).Format(time.RFC3339))
		}
		fmt.Printf("Trechos (%d):\n", len(it.Trechos))
		for i, t := range it.Trechos {
			estadoTrecho := "PENDENTE"
			if t.Concluido {
				estadoTrecho = "CONCLUIDO"
			}
			fmt.Printf("  #%d [%s] | Empresa %d | Motorista %s | Valor: %.2f VJT | Partida: %s\n",
				i+1, estadoTrecho, t.EmpresaID, t.Motorista, t.ValorVJT, time.Unix(t.HorarioPartida, 0).Format(time.RFC3339))
		}

	case "usuario":
		if len(args) < 2 || !common.IsHexAddress(args[1]) {
			log.Fatal("Uso: auditor usuario <0xENDERECO>")
		}
		addr := common.HexToAddress(args[1])
		saldo, _ := cb.ConsultarSaldoVJT(ctx, addr)
		rep, err := cb.ConsultarReputacao(ctx, addr)
		if err != nil {
			log.Fatalf("Erro ao auditar usuario: %v", err)
		}
		fmt.Printf("=== AUDITORIA DE USUARIO (RPC: %s) ===\n", *rpcURL)
		fmt.Printf("Endereco         : %s\n", rep.Endereco)
		fmt.Printf("Saldo Atual      : %.2f VJT\n", blockchain.CentavosParaReais(saldo))
		fmt.Printf("Media de Notas   : %.2f (%d avaliacoes)\n", rep.MediaNotas, rep.TotalAvaliacoes)
		fmt.Printf("Ocorrencias      : %d\n", rep.TotalOcorrencias)
		if len(rep.Avaliacoes) > 0 {
			fmt.Println("\n-- Avaliacoes Publicas e Imutaveis --")
			for i, a := range rep.Avaliacoes {
				fmt.Printf("  #%d | Nota %d/5 | De: %s | %s | \"%s\"\n",
					i+1, a.Nota, a.Avaliador, time.Unix(a.Timestamp, 0).Format(time.RFC3339), a.Comentario)
			}
		}
		if len(rep.Ocorrencias) > 0 {
			fmt.Println("\n-- Ocorrencias (No-Show / Cancelamento Tardio / Denuncias) --")
			for i, o := range rep.Ocorrencias {
				fmt.Printf("  #%d | [%s] | Autor: %s | %s | \"%s\"\n",
					i+1, o.Tipo, o.Autor, time.Unix(o.Timestamp, 0).Format(time.RFC3339), o.Descricao)
			}
		}

	default:
		imprimirUso()
		os.Exit(1)
	}
}

func imprimirUso() {
	fmt.Println("Auditor Independente VaiJunto (leitura direta da blockchain, sem servidor de empresa)")
	fmt.Println("Uso:")
	fmt.Println("  go run ./cmd/auditor [--rpc http://IP:8545] cadeia")
	fmt.Println("  go run ./cmd/auditor [--rpc http://IP:8545] saldo <0xENDERECO>")
	fmt.Println("  go run ./cmd/auditor [--rpc http://IP:8545] itinerario <ID_RESERVA>")
	fmt.Println("  go run ./cmd/auditor [--rpc http://IP:8545] usuario <0xENDERECO>")
}
