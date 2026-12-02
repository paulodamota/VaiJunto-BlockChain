package main

import "sync"

type Usuario struct {
	Nome         string
	Senha        string
	Wallet       string // Endereco Ethereum (0x...) da carteira controlada pelo cliente
	LoggedIn     bool
	Notificacoes []string

	mu sync.Mutex
}

func NovoUsuario(nome string, senha string, wallet string) *Usuario {
	return &Usuario{
		Nome:   nome,
		Senha:  senha,
		Wallet: wallet,
	}
}

func (u *Usuario) AdicionarNotificacao(mensagem string) {
	u.mu.Lock()
	defer u.mu.Unlock()

	u.Notificacoes = append(u.Notificacoes, mensagem)
}
