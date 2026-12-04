package main

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"

	"vaijunto/blockchain"
	. "vaijunto/shared"
)

/*
tratamento de conexão de motorista
*/
func MotoristaConn(encoder *json.Encoder, decoder *json.Decoder, user string) {
	for {
		var logout bool
		var req Request
		err := decoder.Decode(&req)

		//dar uma olhada nisso depois, pra tratar encerramento da conexão direito
		if err != nil {
			moto, _ := Motoristas.Load(user)
			moto.(*Usuario).LoggedIn = false
			log.Printf("Conexão de motorista '%s' encerrada no handle com erro: %v", user, err)
			break
		}

		var res Resposta

		switch req.Acao {
		case "CADASTRAR_ROTA":
			{
				//todos os trechos são criados aqui
				log.Printf("Lista de trechos enviada pelo motorista '%s' \nParadas %d", user, len(req.Trechos))

				viagem := TrechoDataSliceToViagem(req.Trechos, user, true)

				grafo.AdicionarViagem(user, &viagem)

				ViagensMoto.mu.Lock()
				ViagensMoto.Viagens[user][viagem.ID] = &viagem
				ViagensMoto.mu.Unlock()

				res = Resposta{
					Status:  "SUCESSO",
					Message: "Rota cadastrada",
				}
			}

		case "REMOVER_VIAGEM":
			{
				log.Printf("Solicitação de remoção de viagem de id: '%s' , pelo motorista '%s'", req.ID, user)

				if clienteBC != nil && len(req.RawTxs) > 0 {
					var erroBC error
					for _, rawTx := range req.RawTxs {
						txHash, errTx := submeterRawTxAutenticada(user, true, rawTx)
						if errTx != nil {
							erroBC = errTx
							break
						}
						log.Printf("[BLOCKCHAIN] Cancelamento pelo motorista confirmado on-chain (tx=%s)", txHash)
					}
					if erroBC != nil {
						res = Resposta{Status: "FALHA", Message: fmt.Sprintf("Cancelamento rejeitado na blockchain: %v", erroBC)}
						break
					}
				}

				ok, msg := RemoverViagem2PC(user, req.ID)
				if !ok {
					res = Resposta{Status: "FALHA", Message: msg}
					break
				}
				res = Resposta{Status: "SUCESSO", Message: msg}

			}

		case "GET_BLOCKCHAIN_PARAMS":
			res = handleGetBlockchainParams(user, true)

		case "CONSULTAR_SALDO":
			res = handleConsultarSaldo(user, true)

		case "CONCLUIR_VIAGEM":
			{
				txHash, errTx := submeterRawTxAutenticada(user, true, req.RawTx)
				if errTx != nil {
					res = Resposta{Status: "FALHA", Message: fmt.Sprintf("Falha ao concluir viagem na blockchain: %v", errTx)}
				} else {
					// Localiza a viagem do motorista associada a reserva concluida e remove do grafo/listas ativas via 2PC
					// (aceita tanto o UUID original quanto o hash bytes32 0x... retornado pela blockchain)
					var viagemAlvoID string
					ViagensMoto.mu.Lock()
					for vid, v := range ViagensMoto.Viagens[user] {
						if vid == req.ID {
							viagemAlvoID = vid
							break
						}
						for _, t := range v.Trechos {
							t.mu.Lock()
							for _, rc := range t.ReservasAssociadasIDS {
								h := blockchain.ItinerarioIDToBytes32(rc.ReservaID)
								if rc.ReservaID == req.ID ||
									strings.EqualFold("0x"+hex.EncodeToString(h[:]), req.ID) {
									viagemAlvoID = vid
									break
								}
							}
							t.mu.Unlock()
							if viagemAlvoID != "" {
								break
							}
						}
						if viagemAlvoID != "" {
							break
						}
					}
					ViagensMoto.mu.Unlock()

					// Verifica na blockchain se TODOS os trechos do itinerario ja foram concluidos
					itinerarioFinalizado := true
					if clienteBC != nil {
						ctxIt, cancelIt := context.WithTimeout(context.Background(), 10*time.Second)
						if itInfo, errIt := clienteBC.ConsultarItinerario(ctxIt, req.ID); errIt == nil {
							itinerarioFinalizado = (itInfo.Status == "CONCLUIDO")
						}
						cancelIt()
					}

					if viagemAlvoID != "" {
						if itinerarioFinalizado {
							// Ultimo motorista concluiu: remove a viagem, encerra a reserva do passageiro e notifica via 2PC
							okRem, msgRem := ConcluirViagem2PC(user, viagemAlvoID)
							log.Printf("[CONCLUIR VIAGEM] Itinerario finalizado; viagem %s removida via 2PC (ok=%t): %s", viagemAlvoID, okRem, msgRem)
						} else {
							// Ainda faltam outros motoristas: remove apenas a viagem deste motorista localmente, mantendo a reserva ativa
							ViagensMoto.mu.Lock()
							vLocal := ViagensMoto.Viagens[user][viagemAlvoID]
							delete(ViagensMoto.Viagens[user], viagemAlvoID)
							ViagensMoto.mu.Unlock()
							if vLocal != nil {
								grafo.RemoverViagemMotorista(vLocal)
							}
							log.Printf("[CONCLUIR VIAGEM] Trecho do motorista '%s' concluido (viagem %s removida localmente); aguardando demais motoristas.", user, viagemAlvoID)
						}
					}

					msgConclusao := "Viagem concluida e removida! Creditos liberados atomicamente a todos os motoristas."
					if !itinerarioFinalizado {
						msgConclusao = "Seu trecho foi concluido e sua viagem removida! Os creditos permanecerao no Escrow ate que os demais motoristas concluam seus trechos."
					}

					res = Resposta{
						Status:  "SUCESSO",
						Message: msgConclusao,
						TxHash:  txHash,
					}
				}
			}

		case "REGISTRAR_NOSHOW":
			{
				txHash, errTx := submeterRawTxAutenticada(user, true, req.RawTx)
				if errTx != nil {
					res = Resposta{Status: "FALHA", Message: fmt.Sprintf("Falha ao registrar no-show na blockchain: %v", errTx)}
				} else {
					res = Resposta{
						Status:  "SUCESSO",
						Message: "No-show registrado de forma permanente na blockchain e valores repassados.",
						TxHash:  txHash,
					}
				}
			}

		case "AVALIAR_USUARIO":
			{
				txHash, errTx := submeterRawTxAutenticada(user, true, req.RawTx)
				if errTx != nil {
					res = Resposta{Status: "FALHA", Message: fmt.Sprintf("Avaliacao rejeitada na blockchain: %v", errTx)}
				} else {
					res = Resposta{
						Status:  "SUCESSO",
						Message: "Avaliacao registrada de forma publica e imutavel na blockchain!",
						TxHash:  txHash,
					}
				}
			}

		case "DENUNCIAR_USUARIO":
			{
				txHash, errTx := submeterRawTxAutenticada(user, true, req.RawTx)
				if errTx != nil {
					res = Resposta{Status: "FALHA", Message: fmt.Sprintf("Denuncia rejeitada na blockchain: %v", errTx)}
				} else {
					res = Resposta{
						Status:  "SUCESSO",
						Message: "Denuncia registrada de forma publica e permanente na blockchain!",
						TxHash:  txHash,
					}
				}
			}

		case "CONSULTAR_REPUTACAO":
			res = handleConsultarReputacao(req.AlvoWallet)

		case "LISTAR_ITINERARIOS_ONCHAIN":
			res = handleListarItinerariosOnChain(user, true)

		case "LISTAR_ROTAS":
			{
				ViagensMoto.mu.Lock()
				viagens := ViagensMoto.Viagens[user]
				ViagensMoto.mu.Unlock()

				mensagem := fmt.Sprintf("%d viagens cadastradas encontradas", len(viagens))

				res = Resposta{
					Status:  "SUCESSO",
					Message: mensagem,
					Viagens: ViagemMapToViagemDataSlice(viagens),
				}
			}

		case "LOG_OUT":
			res = Resposta{
				Status:  "SUCESSO",
				Message: "Usuario será desconectado da conta",
			}
			logout = true

		default:
			res = Resposta{
				Status:  "ERRO",
				Message: fmt.Sprintf("Acao não reconhecida: '%s' . Operação Cancelada", req.Acao),
			}

		}

		if err := encoder.Encode(res); err != nil {
			log.Printf("Erro ao enviar resposta: %v", err)
			break
		}

		if logout {
			usuario, _ := Motoristas.Load(user)

			usuario.(*Usuario).mu.Lock()
			defer usuario.(*Usuario).mu.Unlock()

			usuario.(*Usuario).LoggedIn = false

			log.Printf("Motorista '%s' fez logout ", user)

			return
		}

	}
}
