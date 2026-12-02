package main

import (
	"sync"
	"vaijunto/blockchain"
	. "vaijunto/shared"
)

/*
Cadastro
verifica se já há usuario com aquele nome antes de permitir cadastro
ativa flag de login ao cadastra e fazer login do usario
*/
func Cadastrar(req Request, usuarios *sync.Map) Resposta {
	if req.Nome == "" || req.Senha == "" {
		return Resposta{
			Status:  "ERRO",
			Message: "Campo vazio",
		}
	}

	// Se o cliente enviou carteira e assinatura, valida prova de posse da chave privada ECDSA
	if req.Wallet != "" && req.Assinatura != "" {
		if !blockchain.VerificarAssinatura("VAIJUNTO_AUTH:"+req.Nome, req.Assinatura, req.Wallet) {
			return Resposta{
				Status:  "FALHA",
				Message: "Assinatura criptografica da carteira invalida",
			}
		}
	}

	_, existe := usuarios.Load(req.Nome)
	if existe {
		return Resposta{
			Status:  "FALHA",
			Message: "Nome de usuario já cadastrado",
		}
	} else {
		usuarios.Store(req.Nome, NovoUsuario(req.Nome, req.Senha, req.Wallet))

		usuario, _ := usuarios.Load(req.Nome)
		user := usuario.(*Usuario)
		user.LoggedIn = true

		if req.Wallet != "" {
			proverGasInicialAsync(req.Wallet)
		}

		return Resposta{
			Status:  "SUCESSO",
			Message: "Cadastro concluido",
		}
	}

}

/*
login
verifica se o usario existe e se senha informada esta corrreta
*/
func Login(req Request, usuarios *sync.Map) Resposta {
	if req.Nome == "" || req.Senha == "" {
		return Resposta{
			Status:  "ERRO",
			Message: "Campo vazio",
		}
	}

	usuario, existe := usuarios.Load(req.Nome)
	// resposta de usuario não exitente
	if !existe {
		return Resposta{
			Status:  "FALHA",
			Message: "Usuario não encontrado",
		}

		// resposta de senha errada
	} else if usuario.(*Usuario).Senha != req.Senha {
		return Resposta{
			Status:  "FALHA",
			Message: "Senha incorreta",
		}

		// resposta de login concluido
	} else {
		user := usuario.(*Usuario)

		user.mu.Lock()
		defer user.mu.Unlock()

		if user.LoggedIn {
			return Resposta{
				Status:  "FALHA",
				Message: "Usuario já logado",
			}
		}

		// Atualiza/vincula carteira se o usuario ainda nao tinha ou valida assinatura se enviada
		if req.Wallet != "" {
			if req.Assinatura != "" && !blockchain.VerificarAssinatura("VAIJUNTO_AUTH:"+req.Nome, req.Assinatura, req.Wallet) {
				return Resposta{
					Status:  "FALHA",
					Message: "Assinatura criptografica da carteira invalida",
				}
			}
			if user.Wallet == "" {
				user.Wallet = req.Wallet
				proverGasInicialAsync(req.Wallet)
			}
		}

		user.LoggedIn = true

		return Resposta{
			Status:  "SUCESSO",
			Message: "Login concluido",
		}
	}
}
