package main

import (
	"encoding/json"
	"fmt"
	"log"
	. "vaijunto/cmd/servidor/relogioLogico"
	. "vaijunto/shared"
)

func PassageiroConn(encoder *json.Encoder, decoder *json.Decoder, user string) {
	for {
		var logout bool
		var req Request
		err := decoder.Decode(&req)

		if err != nil {
			pass, _ := Passageiros.Load(user)
			pass.(*Usuario).LoggedIn = false
			log.Printf("Conexão de passageiro '%s' encerrada no handle com erro: %v", user, err)
			break
		}

		var res Resposta

		switch req.Acao {
		case "BUSCAR_E_RESERVAR":
			{
				log.Printf("Tentativa de reserva de rota enviada pelo passageiro %s: Origem: %s, Destino: %s", user, req.Origem, req.Destino)

				itinerarios := grafo.BuscarRotas(req.Origem, req.Destino, req.Data)

				//caso não haja rotas
				if len(itinerarios) == 0 {
					res = Resposta{
						Status:  "FALHA",
						Message: "Nenhum itinerário encontrado para esta rota.",
					}
					break
				}

				ts := relogioDeLamport.Carimbo()
				err := loopEscolhareserva(itinerarios, user, encoder, decoder, &req, &res, ts)
				if err != nil {
					break //esse break é inutil kk
				}

			}

		case "REMOVER_RESERVA":
			{
				log.Printf("Solicitação de remoção de reserva de id: %s , pelo passageiro %s", req.ID, user)

				var txHash string
				if clienteBC != nil && req.RawTx != "" {
					var errTx error
					txHash, errTx = submeterRawTxAutenticada(user, false, req.RawTx)
					if errTx != nil {
						res = Resposta{Status: "FALHA", Message: fmt.Sprintf("Cancelamento rejeitado na blockchain: %v", errTx)}
						break
					}
					log.Printf("[BLOCKCHAIN] Cancelamento on-chain confirmado (tx=%s)", txHash)
				}

				ok, msg := RemoverReserva2PC(user, req.ID)
				if !ok {
					res = Resposta{Status: "FALHA", Message: msg, TxHash: txHash}
					break
				}
				res = Resposta{Status: "SUCESSO", Message: msg, TxHash: txHash}
			}

		case "GET_BLOCKCHAIN_PARAMS":
			res = handleGetBlockchainParams(user, false)

		case "CONSULTAR_SALDO":
			res = handleConsultarSaldo(user, false)

		case "RECARREGAR_CREDITOS":
			res = handleRecarregarCreditos(user, req.Valor)

		case "CONCLUIR_VIAGEM":
			{
				txHash, errTx := submeterRawTxAutenticada(user, false, req.RawTx)
				if errTx != nil {
					res = Resposta{Status: "FALHA", Message: fmt.Sprintf("Falha ao concluir viagem na blockchain: %v", errTx)}
				} else {
					res = Resposta{
						Status:  "SUCESSO",
						Message: "Viagem concluida! Creditos liberados atomicamente aos motoristas.",
						TxHash:  txHash,
					}
				}
			}

		case "AVALIAR_USUARIO":
			{
				txHash, errTx := submeterRawTxAutenticada(user, false, req.RawTx)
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
				txHash, errTx := submeterRawTxAutenticada(user, false, req.RawTx)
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
			res = handleListarItinerariosOnChain(user, false)

		case "LISTAR_RESERVAS":
			{
				ReservasPass.mu.Lock()
				viagens := ReservasPass.Reservas[user]
				ReservasPass.mu.Unlock()

				mensagem := fmt.Sprintf("%d viagens cadastradas encontradas", len(viagens))

				res = Resposta{
					Status:  "SUCESSO",
					Message: mensagem,
					Viagens: ViagemDataMapToViagemDataSlice(viagens),
				}
			}

		case "GET_NOTI":
			{
				passageiro, _ := Passageiros.Load(user)
				noti := passageiro.(*Usuario).Notificacoes
				mensagem := fmt.Sprintf("Notificações encontradas: [%d]", len(noti))
				res = Resposta{
					Status:       "SUCESSO",
					Message:      mensagem,
					Notificacoes: noti,
				}

			}

		case "LOG_OUT":
			{
				res = Resposta{
					Status:  "SUCESSO",
					Message: "Usuário será desconectado da conta",
				}

				logout = true
			}

		default:
			log.Printf("Ação de passageiro inválida ou não reconhecida: %s", req.Acao)
			res = Resposta{
				Status:  "ERRO",
				Message: "Ação inválida para passageiro",
			}
		}

		if err := encoder.Encode(res); err != nil {
			log.Printf("Erro ao enviar resposta para passageiro: %v", err)
			break
		}

		if logout {

			usuario, _ := Passageiros.Load(user)

			usuario.(*Usuario).mu.Lock()
			defer usuario.(*Usuario).mu.Unlock()

			usuario.(*Usuario).LoggedIn = false

			log.Printf("Passageiro '%s' fez logout ", user)

			return
		}
	}
}

/*
loop para tratar a escoha da reserva do passageiro
*/
func loopEscolhareserva(itinerarios []*ViagemData, user string, encoder *json.Encoder, decoder *json.Decoder, req *Request, res *Resposta, ts Timestamp) error {
	var encerrar_loop bool
	for _, i := range itinerarios {
		var trecho_preparado ViagemData

		// Garante que os servidores participantes sejam deduzidos diretamente dos trechos
		servidoresParticipantes := i.ObterServidoresParticipantes()
		i.Servidores = servidoresParticipantes

		transacaoID, disponivel := ReservaPrepare(i, ts) //mudança necessaria para trechos entre servidores

		log.Printf("[PASS CON ESCOLHA RESERVA] servidores participantes: %v", servidoresParticipantes)

		if !disponivel {
			ReservaAbort(transacaoID, servidoresParticipantes)
			continue
		}

		GravarWAL(EntradaWAL{
			Tipo:       WALPrepared,
			TxID:       transacaoID,
			Passageiro: user,
			Servidores: servidoresParticipantes,
			Viagem:     i,
		})

		log.Printf("Ola esperando usuario decidir sobre rota preparada")

		//++++++++++constroi e envia a resposta+++++++
		trecho_preparado = *i
		trecho_preparado.ID = transacaoID
		*res = Resposta{
			Status:      "SUCESSO",
			Message:     "Busca de rota realizada com sucesso",
			Viagens:     []ViagemData{trecho_preparado},
			TransacaoID: transacaoID,
		}
		if clienteBC != nil {
			params := handleGetBlockchainParams(user, false)
			if params.Status == "SUCESSO" {
				res.ChainID = params.ChainID
				res.EscrowAddr = params.EscrowAddr
				res.ReputacaoAddr = params.ReputacaoAddr
				res.Nonce = params.Nonce
				res.SaldoVJT = params.SaldoVJT
			}
		}
		if err := encoder.Encode(res); err != nil {
			ReservaAbort(transacaoID, servidoresParticipantes)
			GravarWAL(EntradaWAL{Tipo: WALDone, TxID: transacaoID})
			log.Printf("Erro ao enviar resposta: %v. Operação cancelada", err)
			return err
		}
		//++++++++++++++++++++++++++++++++++++++++++++

		//===========lê requisição do cliente============
		err := decoder.Decode(req)
		if err != nil {
			ReservaAbort(transacaoID, servidoresParticipantes)
			GravarWAL(EntradaWAL{Tipo: WALDone, TxID: transacaoID})
			log.Printf("Operação cancelada. Conexão do passagerio '%s' encerrada, durante escolha da reserva: %v", user, err)
			return err
		}
		//===============================================

		switch req.Acao {
		case "CONFIRMAR_ROTA":
			{
				// Se a blockchain esta ativa, bloqueia os creditos no Escrow ANTES de efetivar o Commit 2PC.
				// Caso falhe (saldo insuficiente, gasto duplo ou assinatura invalida), aborta o 2PC sem prender assentos.
				var txHash string
				if clienteBC != nil {
					var errTx error
					txHash, errTx = submeterRawTxAutenticada(user, false, req.RawTx)
					if errTx != nil {
						ReservaAbort(transacaoID, servidoresParticipantes)
						GravarWAL(EntradaWAL{Tipo: WALDone, TxID: transacaoID})
						log.Printf("[BLOCKCHAIN] Escrow falhou para transacao %s: %v. 2PC abortado.", transacaoID, errTx)
						*res = Resposta{
							Status:  "FALHA",
							Message: fmt.Sprintf("Pagamento/Escrow rejeitado na blockchain (reserva abortada): %v", errTx),
						}
						encerrar_loop = true
						break
					}
					log.Printf("[BLOCKCHAIN] Escrow bloqueado on-chain para transacao %s (tx=%s)", transacaoID, txHash)
				}

				//o id da viagem eh adicionado aqui
				i.ID = transacaoID

				GravarWAL(EntradaWAL{
					Tipo:       WALCommitted,
					TxID:       transacaoID,
					Passageiro: user,
					Servidores: servidoresParticipantes,
					Viagem:     i,
				})

				aceito, completo := ReservaCommit(transacaoID, user, servidoresParticipantes)

				if aceito {
					ReservasPass.mu.Lock()
					if ReservasPass.Reservas[user] == nil {
						ReservasPass.Reservas[user] = InicializarReservasByUser()
					}
					ReservasPass.Reservas[user][i.ID] = i
					ReservasPass.mu.Unlock()
					log.Printf("Reserva de id %s realizada com sucesso para o passageiro '%s' (completo=%t)", i.ID, user, completo)

					msg := "Itinerário reservado com sucesso!"
					if !completo {
						msg = "Itinerário reservado! A confirmação em alguns servidores será concluída automaticamente em segundo plano."
					}
					*res = Resposta{
						Status:      "SUCESSO",
						Message:     msg,
						TxHash:      txHash,
						TransacaoID: i.ID,
					}
				} else {
					log.Printf("Reserva de id %s recusada para o passageiro '%s'", i.ID, user)
					*res = Resposta{
						Status:  "FALHA",
						Message: "Não foi possível reservar o itinerário.",
					}
				}

				encerrar_loop = true

			}
		case "PROXIMA_ROTA":
			{
				//A resposta ao ciente será dada na proxima iteração do loop
				// ja com a proxima rota indexada
				ReservaAbort(transacaoID, servidoresParticipantes)
				GravarWAL(EntradaWAL{Tipo: WALDone, TxID: transacaoID})
			}
		case "CANCELAR":
			{
				encerrar_loop = true
				ReservaAbort(transacaoID, servidoresParticipantes)
				GravarWAL(EntradaWAL{Tipo: WALDone, TxID: transacaoID})
				*res = Resposta{
					Status:  "SUCESSO",
					Message: "Operação Cancelada",
				}
			}
		default:
			encerrar_loop = true
			ReservaAbort(transacaoID, servidoresParticipantes)
			GravarWAL(EntradaWAL{Tipo: WALDone, TxID: transacaoID})
			*res = Resposta{
				Status:  "ERRO",
				Message: fmt.Sprintf("Acao não reconhecida: '%s' . Operação Cancelada", req.Acao),
			}
		}

		//se o cliente escolheu a rota atual (ou cancelou a operação), quebra o loop
		if encerrar_loop {
			return nil
		}
	}
	//o loop pode ter terminado pq o usuario cancelou ou escolheu, e houve break, ou por ter esgotados as opções
	if req.Acao == "PROXIMA_ROTA" {
		*res = Resposta{
			Status:  "FALHA",
			Message: "Não há mais opcoes de rota, operação encerrada.",
		}
	}

	return nil

}
