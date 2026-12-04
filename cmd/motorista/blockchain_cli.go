package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"math/big"
	"strings"

	"vaijunto/blockchain"
	. "vaijunto/shared"

	"github.com/ethereum/go-ethereum/common"
)

func obterParamsBCMoto(encoder *json.Encoder, decoder *json.Decoder) (Resposta, error) {
	if err := encoder.Encode(Request{Acao: "GET_BLOCKCHAIN_PARAMS"}); err != nil {
		return Resposta{}, err
	}
	var resp Resposta
	if err := decoder.Decode(&resp); err != nil {
		return Resposta{}, err
	}
	if resp.Status != "SUCESSO" {
		return resp, fmt.Errorf("%s", resp.Message)
	}
	return resp, nil
}

// assinarCancelamentosViagem gera uma transacao assinada cancelarPorMotorista para cada reserva afetada.
func assinarCancelamentosViagem(carteira *blockchain.Carteira, encoder *json.Encoder, decoder *json.Decoder, viagem ViagemData) []string {
	if carteira == nil {
		return nil
	}
	vistos := make(map[string]bool)
	var reservasIDs []string
	for _, t := range viagem.Trechos {
		for _, rc := range t.ViagensAssociadasIDS {
			if rc.ReservaID != "" && !vistos[rc.ReservaID] {
				vistos[rc.ReservaID] = true
				reservasIDs = append(reservasIDs, rc.ReservaID)
			}
		}
	}
	if len(reservasIDs) == 0 {
		return nil
	}

	params, err := obterParamsBCMoto(encoder, decoder)
	if err != nil {
		return nil // modo legado sem blockchain
	}
	var rawTxs []string
	nonce := params.Nonce
	for _, rid := range reservasIDs {
		raw, err := carteira.AssinarCancelarPorMotorista(big.NewInt(params.ChainID), nonce, common.HexToAddress(params.EscrowAddr), rid)
		if err != nil {
			fmt.Printf("[AVISO] Erro ao assinar cancelamento on-chain da reserva %s: %v\n", rid, err)
			continue
		}
		rawTxs = append(rawTxs, raw)
		nonce++
	}
	return rawTxs
}

func acaoConsultarSaldoMoto(encoder *json.Encoder, decoder *json.Decoder) {
	_ = encoder.Encode(Request{Acao: "CONSULTAR_SALDO"})
	var res Resposta
	if err := decoder.Decode(&res); err != nil {
		fmt.Println("Erro ao ler resposta:", err)
		return
	}
	fmt.Printf("\n[%s] %s\n", res.Status, res.Message)
}

func acaoConcluirViagemMoto(carteira *blockchain.Carteira, encoder *json.Encoder, decoder *json.Decoder, scanner *bufio.Scanner) {
	// Lista as rotas do motorista para mostrar facilmente os IDs das reservas associadas
	_ = encoder.Encode(Request{Acao: "LISTAR_ROTAS"})
	var resRotas Resposta
	if err := decoder.Decode(&resRotas); err == nil && resRotas.Status == "SUCESSO" {
		vistos := make(map[string]bool)
		var reservas []ReservaChave
		for _, v := range resRotas.Viagens {
			for _, t := range v.Trechos {
				for _, rc := range t.ViagensAssociadasIDS {
					if rc.ReservaID != "" && !vistos[rc.ReservaID] {
						vistos[rc.ReservaID] = true
						reservas = append(reservas, rc)
					}
				}
			}
		}
		if len(reservas) > 0 {
			fmt.Println("\nReservas associadas às suas viagens:")
			for idx, rc := range reservas {
				fmt.Printf("  [%d] ID: %s | Passageiro: %s (Empresa %d)\n", idx+1, rc.ReservaID, rc.User, rc.Servidor)
			}
			fmt.Print("Digite o número da reserva (ou cole o ID diretamente, ou 'c' para cancelar): ")
			scanner.Scan()
			entrada := strings.TrimSpace(scanner.Text())
			if strings.EqualFold(entrada, "c") || entrada == "" {
				fmt.Println("Operação cancelada.")
				return
			}
			id := entrada
			for idx, rc := range reservas {
				if entrada == fmt.Sprintf("%d", idx+1) {
					id = rc.ReservaID
					break
				}
			}
			executarConcluirViagemMoto(carteira, encoder, decoder, id)
			return
		}
	}

	fmt.Print("Informe o ID da reserva/itinerario a concluir (ou 'c' para cancelar): ")
	scanner.Scan()
	id := strings.TrimSpace(scanner.Text())
	if id == "" || strings.EqualFold(id, "c") {
		fmt.Println("Operação cancelada.")
		return
	}
	executarConcluirViagemMoto(carteira, encoder, decoder, id)
}

func executarConcluirViagemMoto(carteira *blockchain.Carteira, encoder *json.Encoder, decoder *json.Decoder, id string) {
	params, err := obterParamsBCMoto(encoder, decoder)
	if err != nil {
		fmt.Printf("[FALHA] %v\n", err)
		return
	}
	rawTx, err := carteira.AssinarConcluirViagem(big.NewInt(params.ChainID), params.Nonce, common.HexToAddress(params.EscrowAddr), id)
	if err != nil {
		fmt.Printf("[ERRO] Falha ao assinar conclusao da viagem: %v\n", err)
		return
	}
	_ = encoder.Encode(Request{Acao: "CONCLUIR_VIAGEM", ID: id, RawTx: rawTx})
	var res Resposta
	if err := decoder.Decode(&res); err != nil {
		fmt.Println("Erro ao ler resposta:", err)
		return
	}
	fmt.Printf("\n[%s] %s\n", res.Status, res.Message)
	if res.TxHash != "" {
		fmt.Printf("TxHash: %s\n", res.TxHash)
	}
}

func acaoRegistrarNoShow(carteira *blockchain.Carteira, encoder *json.Encoder, decoder *json.Decoder, scanner *bufio.Scanner) {
	fmt.Print("Informe o ID da reserva/itinerario com ausencia do passageiro (no-show): ")
	scanner.Scan()
	id := strings.TrimSpace(scanner.Text())
	if id == "" {
		return
	}
	params, err := obterParamsBCMoto(encoder, decoder)
	if err != nil {
		fmt.Printf("[FALHA] %v\n", err)
		return
	}
	rawTx, err := carteira.AssinarRegistrarNoShow(big.NewInt(params.ChainID), params.Nonce, common.HexToAddress(params.EscrowAddr), id)
	if err != nil {
		fmt.Printf("[ERRO] Falha ao assinar no-show: %v\n", err)
		return
	}
	_ = encoder.Encode(Request{Acao: "REGISTRAR_NOSHOW", ID: id, RawTx: rawTx})
	var res Resposta
	if err := decoder.Decode(&res); err != nil {
		fmt.Println("Erro ao ler resposta:", err)
		return
	}
	fmt.Printf("\n[%s] %s\n", res.Status, res.Message)
	if res.TxHash != "" {
		fmt.Printf("TxHash: %s\n", res.TxHash)
	}
}

// selecionarItinerarioEPassageiroMoto lista os itinerarios on-chain do motorista para selecao numerada,
// sem precisar digitar ID ou endereco Ethereum manualmente.
func selecionarItinerarioEPassageiroMoto(encoder *json.Encoder, decoder *json.Decoder, scanner *bufio.Scanner, apenasConcluidos bool) (string, string, bool) {
	_ = encoder.Encode(Request{Acao: "LISTAR_ITINERARIOS_ONCHAIN"})
	var res Resposta
	if err := decoder.Decode(&res); err != nil {
		fmt.Println("Erro ao consultar itinerarios:", err)
		return "", "", false
	}
	if res.Status != "SUCESSO" {
		fmt.Printf("[%s] %s\n", res.Status, res.Message)
		return "", "", false
	}

	var elegiveis []ItinerarioOnChainResumo
	for _, it := range res.ItinerariosOnChain {
		if apenasConcluidos && it.Status != "CONCLUIDO" {
			continue
		}
		elegiveis = append(elegiveis, it)
	}

	if len(elegiveis) == 0 {
		if apenasConcluidos {
			fmt.Println("Voce ainda nao possui viagens concluidas para avaliar.")
		} else {
			fmt.Println("Nenhum itinerario encontrado na blockchain para sua conta.")
		}
		return "", "", false
	}

	fmt.Println("\nSeus itinerarios registrados na blockchain:")
	for i, it := range elegiveis {
		rotuloPass := it.PassageiroWallet
		if it.PassageiroNome != "" {
			rotuloPass = it.PassageiroNome
		}
		fmt.Printf("  [%d] Status: %-18s | Passageiro: %s | Valor: %.2f VJT\n", i+1, it.Status, rotuloPass, it.ValorTotalVJT)
	}

	fmt.Print("Escolha o numero do itinerario (ou 'c' para cancelar): ")
	numIt, cancelado := LerInt(scanner)
	if cancelado || numIt < 1 || numIt > len(elegiveis) {
		fmt.Println("Operação cancelada.")
		return "", "", false
	}
	escolhido := elegiveis[numIt-1]
	return escolhido.IDHex, escolhido.PassageiroWallet, true
}

func acaoAvaliarPassageiro(carteira *blockchain.Carteira, encoder *json.Encoder, decoder *json.Decoder, scanner *bufio.Scanner) {
	id, alvo, ok := selecionarItinerarioEPassageiroMoto(encoder, decoder, scanner, true)
	if !ok {
		return
	}
	fmt.Print("Informe a nota (1 a 5): ")
	notaInt, cancelado := LerInt(scanner)
	if cancelado || notaInt < 1 || notaInt > 5 {
		fmt.Println("Nota invalida.")
		return
	}
	fmt.Print("Comentario: ")
	scanner.Scan()
	comentario := strings.TrimSpace(scanner.Text())

	params, err := obterParamsBCMoto(encoder, decoder)
	if err != nil {
		fmt.Printf("[FALHA] %v\n", err)
		return
	}
	rawTx, err := carteira.AssinarAvaliar(
		big.NewInt(params.ChainID),
		params.Nonce,
		common.HexToAddress(params.ReputacaoAddr),
		id,
		common.HexToAddress(alvo),
		uint8(notaInt),
		comentario,
	)
	if err != nil {
		fmt.Printf("[ERRO] Falha ao assinar avaliacao: %v\n", err)
		return
	}
	_ = encoder.Encode(Request{Acao: "AVALIAR_USUARIO", ID: id, AlvoWallet: alvo, Nota: uint8(notaInt), Comentario: comentario, RawTx: rawTx})
	var res Resposta
	if err := decoder.Decode(&res); err != nil {
		fmt.Println("Erro ao ler resposta:", err)
		return
	}
	fmt.Printf("\n[%s] %s\n", res.Status, res.Message)
	if res.TxHash != "" {
		fmt.Printf("TxHash: %s\n", res.TxHash)
	}
}

func acaoDenunciarPassageiro(carteira *blockchain.Carteira, encoder *json.Encoder, decoder *json.Decoder, scanner *bufio.Scanner) {
	id, alvo, ok := selecionarItinerarioEPassageiroMoto(encoder, decoder, scanner, false)
	if !ok {
		return
	}
	fmt.Print("Descricao da denuncia: ")
	scanner.Scan()
	desc := strings.TrimSpace(scanner.Text())

	params, err := obterParamsBCMoto(encoder, decoder)
	if err != nil {
		fmt.Printf("[FALHA] %v\n", err)
		return
	}
	rawTx, err := carteira.AssinarRegistrarDenuncia(
		big.NewInt(params.ChainID),
		params.Nonce,
		common.HexToAddress(params.ReputacaoAddr),
		id,
		common.HexToAddress(alvo),
		desc,
	)
	if err != nil {
		fmt.Printf("[ERRO] Falha ao assinar denuncia: %v\n", err)
		return
	}
	_ = encoder.Encode(Request{Acao: "DENUNCIAR_USUARIO", ID: id, AlvoWallet: alvo, Comentario: desc, RawTx: rawTx})
	var res Resposta
	if err := decoder.Decode(&res); err != nil {
		fmt.Println("Erro ao ler resposta:", err)
		return
	}
	fmt.Printf("\n[%s] %s\n", res.Status, res.Message)
	if res.TxHash != "" {
		fmt.Printf("TxHash: %s\n", res.TxHash)
	}
}

func acaoConsultarReputacaoMoto(encoder *json.Encoder, decoder *json.Decoder, scanner *bufio.Scanner) {
	fmt.Print("Informe o nome de usuario (ou endereco 0x...) para consultar reputacao: ")
	scanner.Scan()
	alvo := strings.TrimSpace(scanner.Text())
	_ = encoder.Encode(Request{Acao: "CONSULTAR_REPUTACAO", AlvoWallet: alvo})
	var res Resposta
	if err := decoder.Decode(&res); err != nil {
		fmt.Println("Erro ao ler resposta:", err)
		return
	}
	fmt.Printf("\n[%s] %s\n", res.Status, res.Message)
	if res.Reputacao != nil {
		for _, d := range res.Reputacao.Detalhes {
			fmt.Println("  -", d)
		}
	}
}
