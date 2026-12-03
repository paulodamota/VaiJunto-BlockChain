package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"math/big"
	"strings"
	"time"

	"vaijunto/blockchain"
	. "vaijunto/shared"

	"github.com/ethereum/go-ethereum/common"
)

// parseHorarioUnix converte Data ("dd-mm-yyyy") e Horario ("hh:mm") em timestamp Unix para o smart contract.
func parseHorarioUnix(data, horario string) *big.Int {
	if t, err := time.ParseInLocation("02-01-2006 15:04", strings.TrimSpace(data)+" "+strings.TrimSpace(horario), time.Local); err == nil {
		return big.NewInt(t.Unix())
	}
	return big.NewInt(time.Now().Add(1 * time.Hour).Unix())
}

// obterParamsBC solicita ao servidor os parametros atuais (chainID, enderecos dos contratos e nonce do usuario).
func obterParamsBC(encoder *json.Encoder, decoder *json.Decoder) (Resposta, error) {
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

// assinarConfirmacaoEscrow assina localmente a transacao criarReservaEscrow com a chave privada do passageiro.
func assinarConfirmacaoEscrow(carteira *blockchain.Carteira, resRota Resposta) (string, error) {
	if carteira == nil || resRota.ChainID == 0 || resRota.EscrowAddr == "" || len(resRota.Viagens) == 0 {
		return "", nil // servidor em modo legado sem blockchain
	}
	viagem := resRota.Viagens[0]
	motoristas := make([]common.Address, 0, len(viagem.Trechos))
	valores := make([]*big.Int, 0, len(viagem.Trechos))
	empresas := make([]uint8, 0, len(viagem.Trechos))
	horarios := make([]*big.Int, 0, len(viagem.Trechos))

	for _, t := range viagem.Trechos {
		if !common.IsHexAddress(t.MotoristaWallet) {
			return "", fmt.Errorf("trecho %s (%s->%s) sem carteira Ethereum do motorista", t.ID, t.Origem, t.Destino)
		}
		motoristas = append(motoristas, common.HexToAddress(t.MotoristaWallet))
		valores = append(valores, blockchain.ReaisParaCentavos(t.Preco))
		empresas = append(empresas, uint8(t.Servidor))
		horarios = append(horarios, parseHorarioUnix(t.Data, t.Horario))
	}

	return carteira.AssinarCriarReservaEscrow(
		big.NewInt(resRota.ChainID),
		resRota.Nonce,
		common.HexToAddress(resRota.EscrowAddr),
		resRota.TransacaoID,
		motoristas,
		valores,
		empresas,
		horarios,
	)
}

func acaoConsultarSaldoPass(encoder *json.Encoder, decoder *json.Decoder) {
	_ = encoder.Encode(Request{Acao: "CONSULTAR_SALDO"})
	var res Resposta
	if err := decoder.Decode(&res); err != nil {
		fmt.Println("Erro ao ler resposta:", err)
		return
	}
	fmt.Printf("\n[%s] %s\n", res.Status, res.Message)
}

func acaoRecarregarCreditos(encoder *json.Encoder, decoder *json.Decoder, scanner *bufio.Scanner) {
	fmt.Print("Informe o valor em VJT para recarregar (ex: 200.00): ")
	valor, cancelado := LerFloat(scanner)
	if cancelado || valor <= 0 {
		fmt.Println("Operação cancelada.")
		return
	}
	_ = encoder.Encode(Request{Acao: "RECARREGAR_CREDITOS", Valor: valor})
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

func acaoConcluirViagemPass(carteira *blockchain.Carteira, encoder *json.Encoder, decoder *json.Decoder, scanner *bufio.Scanner) {
	fmt.Print("Informe o ID da reserva/itinerario a concluir: ")
	scanner.Scan()
	id := strings.TrimSpace(scanner.Text())
	if id == "" {
		return
	}
	params, err := obterParamsBC(encoder, decoder)
	if err != nil {
		fmt.Printf("[FALHA] %v\n", err)
		return
	}
	rawTx, err := carteira.AssinarConcluirViagem(big.NewInt(params.ChainID), params.Nonce, common.HexToAddress(params.EscrowAddr), id)
	if err != nil {
		fmt.Printf("[ERRO] Falha ao assinar transacao: %v\n", err)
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

// selecionarItinerarioEMotoristaPass busca os itinerarios on-chain do passageiro e permite escolher
// por indice numerado, sem precisar digitar ID ou endereco Ethereum manualmente.
func selecionarItinerarioEMotoristaPass(encoder *json.Encoder, decoder *json.Decoder, scanner *bufio.Scanner, apenasConcluidos bool) (string, string, bool) {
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
		fmt.Printf("  [%d] Status: %-18s | Valor: %.2f VJT | Trechos: %d\n", i+1, it.Status, it.ValorTotalVJT, len(it.Trechos))
		for j, t := range it.Trechos {
			rotulo := fmt.Sprintf("Motorista (Empresa %d)", t.EmpresaID)
			if t.MotoristaNome != "" {
				rotulo = fmt.Sprintf("%s (Empresa %d)", t.MotoristaNome, t.EmpresaID)
			}
			fmt.Printf("       Trecho #%d: %s | %.2f VJT\n", j+1, rotulo, t.ValorVJT)
		}
	}

	fmt.Print("Escolha o numero do itinerario (ou 'c' para cancelar): ")
	numIt, cancelado := LerInt(scanner)
	if cancelado || numIt < 1 || numIt > len(elegiveis) {
		fmt.Println("Operação cancelada.")
		return "", "", false
	}
	escolhido := elegiveis[numIt-1]

	// Dedup dos motoristas do itinerario escolhido
	vistos := make(map[string]bool)
	var motoristas []TrechoOnChainResumo
	for _, t := range escolhido.Trechos {
		if !vistos[t.MotoristaWallet] {
			vistos[t.MotoristaWallet] = true
			motoristas = append(motoristas, t)
		}
	}
	if len(motoristas) == 0 {
		fmt.Println("Nenhum motorista encontrado neste itinerario.")
		return "", "", false
	}

	if len(motoristas) == 1 {
		return escolhido.IDHex, motoristas[0].MotoristaWallet, true
	}

	fmt.Println("\nEscolha o motorista deste itinerario:")
	for i, m := range motoristas {
		rotulo := fmt.Sprintf("Motorista (Empresa %d)", m.EmpresaID)
		if m.MotoristaNome != "" {
			rotulo = fmt.Sprintf("%s (Empresa %d)", m.MotoristaNome, m.EmpresaID)
		}
		fmt.Printf("  [%d] %s\n", i+1, rotulo)
	}
	fmt.Print("Numero do motorista (ou 'c' para cancelar): ")
	numM, cancelado := LerInt(scanner)
	if cancelado || numM < 1 || numM > len(motoristas) {
		fmt.Println("Operação cancelada.")
		return "", "", false
	}
	return escolhido.IDHex, motoristas[numM-1].MotoristaWallet, true
}

func acaoAvaliarUsuarioPass(carteira *blockchain.Carteira, encoder *json.Encoder, decoder *json.Decoder, scanner *bufio.Scanner) {
	id, alvo, ok := selecionarItinerarioEMotoristaPass(encoder, decoder, scanner, true)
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

	params, err := obterParamsBC(encoder, decoder)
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

func acaoDenunciarUsuarioPass(carteira *blockchain.Carteira, encoder *json.Encoder, decoder *json.Decoder, scanner *bufio.Scanner) {
	id, alvo, ok := selecionarItinerarioEMotoristaPass(encoder, decoder, scanner, false)
	if !ok {
		return
	}
	fmt.Print("Descricao da denuncia: ")
	scanner.Scan()
	desc := strings.TrimSpace(scanner.Text())

	params, err := obterParamsBC(encoder, decoder)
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

func acaoConsultarReputacaoPass(encoder *json.Encoder, decoder *json.Decoder, scanner *bufio.Scanner) {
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
