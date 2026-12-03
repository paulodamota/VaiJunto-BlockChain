package blockchain_test

import (
	"context"
	"math/big"
	"testing"
	"time"

	"vaijunto/blockchain"
	"vaijunto/blockchain/bindings"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/accounts/abi/bind/backends"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core"
	"github.com/ethereum/go-ethereum/crypto"
)

// ambienteSimulado sobe os 3 smart contracts reais na EVM do go-ethereum (SimulatedBackend),
// permitindo validar todas as regras financeiras, criptograficas e de reputacao em `go test`.
type ambienteSimulado struct {
	sim        *backends.SimulatedBackend
	chainID    *big.Int
	empresa1   *blockchain.Carteira
	empresa2   *blockchain.Carteira
	empresa3   *blockchain.Carteira
	tokenAddr  common.Address
	escrowAddr common.Address
	repAddr    common.Address
	token      *bindings.VaiJuntoToken
	escrow     *bindings.VaiJuntoEscrow
	reputacao  *bindings.VaiJuntoReputacao
}

// novoAmbienteComUsuarios cria o ambiente ja alocando ETH inicial para todas as carteiras de teste no genesis.
func novoAmbienteComUsuarios(t *testing.T, janelaSeg int64, retencaoPct int64, qtdUsuarios int) (*ambienteSimulado, []*blockchain.Carteira, []*bind.TransactOpts) {
	t.Helper()

	e1, _ := blockchain.NovaCarteiraAleatoria()
	e2, _ := blockchain.NovaCarteiraAleatoria()
	e3, _ := blockchain.NovaCarteiraAleatoria()

	ethInicial := new(big.Int).Mul(big.NewInt(100), big.NewInt(1e18))
	alloc := core.GenesisAlloc{
		e1.Endereco: {Balance: ethInicial},
		e2.Endereco: {Balance: ethInicial},
		e3.Endereco: {Balance: ethInicial},
	}

	usuarios := make([]*blockchain.Carteira, qtdUsuarios)
	for i := 0; i < qtdUsuarios; i++ {
		u, err := blockchain.NovaCarteiraAleatoria()
		if err != nil {
			t.Fatal(err)
		}
		usuarios[i] = u
		alloc[u.Endereco] = core.GenesisAccount{Balance: ethInicial}
	}

	sim := backends.NewSimulatedBackend(alloc, 30_000_000)
	chainID := big.NewInt(1337)
	authE1, _ := bind.NewKeyedTransactorWithChainID(e1.PrivKey, chainID)

	emissores := []common.Address{e1.Endereco, e2.Endereco, e3.Endereco}
	tokenAddr, _, tokenInst, err := bindings.DeployVaiJuntoToken(authE1, sim, emissores)
	if err != nil {
		t.Fatalf("deploy token: %v", err)
	}
	sim.Commit()

	repAddr, _, repInst, err := bindings.DeployVaiJuntoReputacao(authE1, sim)
	if err != nil {
		t.Fatalf("deploy reputacao: %v", err)
	}
	sim.Commit()

	escrowAddr, _, escrowInst, err := bindings.DeployVaiJuntoEscrow(
		authE1, sim, tokenAddr, repAddr, big.NewInt(janelaSeg), big.NewInt(retencaoPct),
	)
	if err != nil {
		t.Fatalf("deploy escrow: %v", err)
	}
	sim.Commit()

	if _, err := tokenInst.VincularEscrow(authE1, escrowAddr); err != nil {
		t.Fatalf("vincular escrow token: %v", err)
	}
	if _, err := repInst.VincularEscrow(authE1, escrowAddr); err != nil {
		t.Fatalf("vincular escrow reputacao: %v", err)
	}
	sim.Commit()

	auths := make([]*bind.TransactOpts, qtdUsuarios)
	for i, u := range usuarios {
		auths[i], _ = bind.NewKeyedTransactorWithChainID(u.PrivKey, chainID)
	}

	amb := &ambienteSimulado{
		sim:        sim,
		chainID:    chainID,
		empresa1:   e1,
		empresa2:   e2,
		empresa3:   e3,
		tokenAddr:  tokenAddr,
		escrowAddr: escrowAddr,
		repAddr:    repAddr,
		token:      tokenInst,
		escrow:     escrowInst,
		reputacao:  repInst,
	}
	return amb, usuarios, auths
}

func (a *ambienteSimulado) mint(t *testing.T, destino common.Address, reais float64) {
	t.Helper()
	authE1, _ := bind.NewKeyedTransactorWithChainID(a.empresa1.PrivKey, a.chainID)
	if _, err := a.token.Mint(authE1, destino, blockchain.ReaisParaCentavos(reais)); err != nil {
		t.Fatalf("mint falhou: %v", err)
	}
	a.sim.Commit()
}

func (a *ambienteSimulado) saldo(t *testing.T, addr common.Address) float64 {
	t.Helper()
	s, err := a.token.BalanceOf(nil, addr)
	if err != nil {
		t.Fatalf("balanceOf falhou: %v", err)
	}
	return blockchain.CentavosParaReais(s)
}

// 1. Testa Escrow + Distribuicao Atomica entre motoristas de empresas distintas
func TestBlockchain_EscrowEDistribuicaoAtomicaMultiEmpresa(t *testing.T) {
	amb, users, auths := novoAmbienteComUsuarios(t, 120, 30, 3)
	defer amb.sim.Close()

	passageiro, motoSE, motoBA := users[0], users[1], users[2]
	authPass, authMotoSE, authMotoBA := auths[0], auths[1], auths[2]

	// Passageiro recarrega 200 VJT
	amb.mint(t, passageiro.Endereco, 200.00)
	if got := amb.saldo(t, passageiro.Endereco); got != 200.00 {
		t.Fatalf("saldo esperado 200.00, obtido %.2f", got)
	}

	// Reserva multi-trecho: Trecho 1 (SE) = 75.00 VJT, Trecho 2 (BA) = 50.00 VJT (Total = 125.00 VJT)
	id := blockchain.ItinerarioIDToBytes32("itinerario-multi-001")
	partida := big.NewInt(time.Now().Add(1 * time.Hour).Unix())

	_, err := amb.escrow.CriarReservaEscrow(
		authPass,
		id,
		[]common.Address{motoSE.Endereco, motoBA.Endereco},
		[]*big.Int{blockchain.ReaisParaCentavos(75.00), blockchain.ReaisParaCentavos(50.00)},
		[]uint8{1, 2},
		[]*big.Int{partida, partida},
	)
	if err != nil {
		t.Fatalf("criarReservaEscrow falhou: %v", err)
	}
	amb.sim.Commit()

	// Verifica bloqueio imediato no Escrow: passageiro fica com 75.00, contrato com 125.00, motoristas ainda com 0.00
	if got := amb.saldo(t, passageiro.Endereco); got != 75.00 {
		t.Fatalf("passageiro deveria ter 75.00 apos escrow, tem %.2f", got)
	}
	if got := amb.saldo(t, amb.escrowAddr); got != 125.00 {
		t.Fatalf("escrow deveria reter 125.00, tem %.2f", got)
	}
	if got := amb.saldo(t, motoSE.Endereco); got != 0.00 {
		t.Fatalf("motoSE nao deveria receber antes da conclusao, tem %.2f", got)
	}

	// Passageiro NAO pode concluir a viagem: somente motoristas do itinerario podem concluir seus trechos
	if _, err := amb.escrow.ConcluirViagem(authPass, id); err == nil {
		t.Fatal("passageiro nao deveria conseguir concluir a viagem")
	}

	// Motorista SE conclui o trecho 1 -> sucesso, MAS creditos continuam retidos no Escrow ate Motorista BA concluir
	if _, err := amb.escrow.ConcluirViagem(authMotoSE, id); err != nil {
		t.Fatalf("concluirViagem pelo motoSE falhou: %v", err)
	}
	amb.sim.Commit()

	if got := amb.saldo(t, motoSE.Endereco); got != 0.00 {
		t.Fatalf("motoSE nao deveria receber antes de todos os trechos concluirem, recebeu %.2f", got)
	}
	if got := amb.saldo(t, motoBA.Endereco); got != 0.00 {
		t.Fatalf("motoBA nao deveria receber antes de todos os trechos concluirem, recebeu %.2f", got)
	}
	if got := amb.saldo(t, amb.escrowAddr); got != 125.00 {
		t.Fatalf("escrow deveria manter 125.00 retidos ate o ultimo trecho, tem %.2f", got)
	}

	// Motorista SE nao pode concluir o mesmo trecho duas vezes
	if _, err := amb.escrow.ConcluirViagem(authMotoSE, id); err == nil {
		t.Fatal("motoSE nao deveria conseguir concluir o mesmo trecho duas vezes")
	}

	// Motorista BA conclui o ultimo trecho -> distribuicao atomica para motoSE (75.00) e motoBA (50.00)
	if _, err := amb.escrow.ConcluirViagem(authMotoBA, id); err != nil {
		t.Fatalf("concluirViagem pelo motoBA falhou: %v", err)
	}
	amb.sim.Commit()

	if got := amb.saldo(t, motoSE.Endereco); got != 75.00 {
		t.Fatalf("motoSE deveria receber 75.00, recebeu %.2f", got)
	}
	if got := amb.saldo(t, motoBA.Endereco); got != 50.00 {
		t.Fatalf("motoBA deveria receber 50.00, recebeu %.2f", got)
	}
	if got := amb.saldo(t, amb.escrowAddr); got != 0.00 {
		t.Fatalf("escrow deveria zerar apos conclusao, tem %.2f", got)
	}
}

// 2. Testa prevencao de gasto duplo (duas reservas tentando usar o mesmo saldo)
func TestBlockchain_PrevencaoGastoDuplo(t *testing.T) {
	amb, users, auths := novoAmbienteComUsuarios(t, 120, 30, 2)
	defer amb.sim.Close()

	passageiro, moto := users[0], users[1]
	authPass := auths[0]

	amb.mint(t, passageiro.Endereco, 100.00)
	partida := big.NewInt(time.Now().Add(1 * time.Hour).Unix())

	// Primeira reserva consome 80.00 VJT -> sucesso
	_, err := amb.escrow.CriarReservaEscrow(
		authPass,
		blockchain.ItinerarioIDToBytes32("reserva-a"),
		[]common.Address{moto.Endereco},
		[]*big.Int{blockchain.ReaisParaCentavos(80.00)},
		[]uint8{1},
		[]*big.Int{partida},
	)
	if err != nil {
		t.Fatalf("primeira reserva deveria passar: %v", err)
	}
	amb.sim.Commit()

	// Segunda reserva tenta gastar mais 80.00 VJT (saldo livre e apenas 20.00) -> deve reverter!
	_, err = amb.escrow.CriarReservaEscrow(
		authPass,
		blockchain.ItinerarioIDToBytes32("reserva-b"),
		[]common.Address{moto.Endereco},
		[]*big.Int{blockchain.ReaisParaCentavos(80.00)},
		[]uint8{1},
		[]*big.Int{partida},
	)
	if err == nil {
		t.Fatal("segunda reserva (gasto duplo) deveria ter sido rejeitada pela EVM")
	}
}

// 3. Testa regras de cancelamento on-chain (dentro do prazo vs tardio vs motorista)
func TestBlockchain_RegrasCancelamentoOnChain(t *testing.T) {
	amb, users, auths := novoAmbienteComUsuarios(t, 300, 30, 3) // janela = 300s (5 min), retencao tardia = 30%
	defer amb.sim.Close()

	pass, moto1, moto2 := users[0], users[1], users[2]
	authPass, authMoto1 := auths[0], auths[1]

	amb.mint(t, pass.Endereco, 300.00)

	// (A) Cancelamento dentro do prazo (partida daqui a 2 horas > 5 min) -> devolve 100%
	idPrazo := blockchain.ItinerarioIDToBytes32("cancel-no-prazo")
	partidaLonge := big.NewInt(time.Now().Add(2 * time.Hour).Unix())
	if _, err := amb.escrow.CriarReservaEscrow(
		authPass, idPrazo,
		[]common.Address{moto1.Endereco},
		[]*big.Int{blockchain.ReaisParaCentavos(100.00)},
		[]uint8{1},
		[]*big.Int{partidaLonge},
	); err != nil {
		t.Fatal(err)
	}
	amb.sim.Commit()

	if _, err := amb.escrow.CancelarPorPassageiro(authPass, idPrazo); err != nil {
		t.Fatalf("cancelamento dentro do prazo falhou: %v", err)
	}
	amb.sim.Commit()
	if got := amb.saldo(t, pass.Endereco); got != 300.00 {
		t.Fatalf("cancelamento no prazo deveria devolver 100%% (saldo 300.00), obtido %.2f", got)
	}

	// (B) Cancelamento tardio (partida daqui a 60s < janela de 300s) -> devolve 70%, retem 30% + ocorrencia na reputacao
	idTardio := blockchain.ItinerarioIDToBytes32("cancel-tardio")
	hdr, err := amb.sim.HeaderByNumber(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	partidaPerto := big.NewInt(int64(hdr.Time) + 60)
	if _, err := amb.escrow.CriarReservaEscrow(
		authPass, idTardio,
		[]common.Address{moto1.Endereco, moto2.Endereco},
		[]*big.Int{blockchain.ReaisParaCentavos(60.00), blockchain.ReaisParaCentavos(40.00)},
		[]uint8{1, 2},
		[]*big.Int{partidaPerto, partidaPerto},
	); err != nil {
		t.Fatal(err)
	}
	amb.sim.Commit()

	if _, err := amb.escrow.CancelarPorPassageiro(authPass, idTardio); err != nil {
		t.Fatalf("cancelamento tardio falhou: %v", err)
	}
	amb.sim.Commit()

	// Retencao: 30% de 60 = 18 para moto1, 30% de 40 = 12 para moto2; devolucao = 70 -> saldo pass = 270
	if got := amb.saldo(t, moto1.Endereco); got != 18.00 {
		t.Fatalf("moto1 deveria receber 18.00 de retencao, recebeu %.2f", got)
	}
	if got := amb.saldo(t, moto2.Endereco); got != 12.00 {
		t.Fatalf("moto2 deveria receber 12.00 de retencao, recebeu %.2f", got)
	}
	if got := amb.saldo(t, pass.Endereco); got != 270.00 {
		t.Fatalf("passageiro deveria ficar com 270.00 apos cancelamento tardio, ficou com %.2f", got)
	}

	ocors, err := amb.reputacao.ObterOcorrencias(nil, pass.Endereco)
	if err != nil || len(ocors) != 1 || ocors[0].Tipo != 1 { // 1 = CANCELAMENTO_TARDIO
		t.Fatalf("esperava 1 ocorrencia CANCELAMENTO_TARDIO registrada automaticamente, obtido: %+v (err=%v)", ocors, err)
	}

	// (C) Cancelamento pelo motorista -> devolve 100% ao passageiro + ocorrencia contra o motorista
	idMoto := blockchain.ItinerarioIDToBytes32("cancel-motorista")
	if _, err := amb.escrow.CriarReservaEscrow(
		authPass, idMoto,
		[]common.Address{moto1.Endereco},
		[]*big.Int{blockchain.ReaisParaCentavos(50.00)},
		[]uint8{1},
		[]*big.Int{partidaLonge},
	); err != nil {
		t.Fatal(err)
	}
	amb.sim.Commit()

	if _, err := amb.escrow.CancelarPorMotorista(authMoto1, idMoto); err != nil {
		t.Fatalf("cancelarPorMotorista falhou: %v", err)
	}
	amb.sim.Commit()

	if got := amb.saldo(t, pass.Endereco); got != 270.00 {
		t.Fatalf("passageiro deveria receber 100%% de volta (270.00), ficou com %.2f", got)
	}
	ocorsMoto, _ := amb.reputacao.ObterOcorrencias(nil, moto1.Endereco)
	if len(ocorsMoto) != 1 || ocorsMoto[0].Tipo != 3 { // 3 = CANCELAMENTO_MOTORISTA
		t.Fatalf("esperava 1 ocorrencia CANCELAMENTO_MOTORISTA contra moto1, obtido: %+v", ocorsMoto)
	}
}

// 4. Testa reputacao imutavel, atribuicao de origem (rejeita impostor) e bloqueio de avaliacao duplicada
func TestBlockchain_ReputacaoAtribuicaoEImutabilidade(t *testing.T) {
	amb, users, auths := novoAmbienteComUsuarios(t, 120, 30, 3)
	defer amb.sim.Close()

	pass, moto, impostor := users[0], users[1], users[2]
	authPass, authMoto, authImpostor := auths[0], auths[1], auths[2]

	amb.mint(t, pass.Endereco, 100.00)
	id := blockchain.ItinerarioIDToBytes32("itinerario-rep-001")
	partida := big.NewInt(time.Now().Add(1 * time.Hour).Unix())

	if _, err := amb.escrow.CriarReservaEscrow(
		authPass, id,
		[]common.Address{moto.Endereco},
		[]*big.Int{blockchain.ReaisParaCentavos(50.00)},
		[]uint8{1},
		[]*big.Int{partida},
	); err != nil {
		t.Fatal(err)
	}
	amb.sim.Commit()

	// Nao pode avaliar antes da conclusao
	if _, err := amb.reputacao.Avaliar(authPass, id, moto.Endereco, 5, "cedo demais"); err == nil {
		t.Fatal("nao deveria permitir avaliacao antes da conclusao da viagem")
	}

	// Motorista conclui a viagem
	if _, err := amb.escrow.ConcluirViagem(authMoto, id); err != nil {
		t.Fatal(err)
	}
	amb.sim.Commit()

	// Impostor que NAO viajou tenta avaliar o motorista -> DEVE FALHAR
	if _, err := amb.reputacao.Avaliar(authImpostor, id, moto.Endereco, 1, "avaliacao falsa"); err == nil {
		t.Fatal("impostor que nao viajou nao deveria conseguir avaliar")
	}

	// Passageiro real avalia -> SUCESSO
	if _, err := amb.reputacao.Avaliar(authPass, id, moto.Endereco, 5, "Excelente viagem!"); err != nil {
		t.Fatalf("passageiro real deveria conseguir avaliar: %v", err)
	}
	amb.sim.Commit()

	// Avaliacao duplicada no mesmo itinerario -> DEVE FALHAR
	if _, err := amb.reputacao.Avaliar(authPass, id, moto.Endereco, 4, "tentativa duplicada"); err == nil {
		t.Fatal("nao deveria permitir avaliacao duplicada")
	}

	// Verifica auditoria publica
	resumo, err := amb.reputacao.ObterResumoReputacao(nil, moto.Endereco)
	if err != nil {
		t.Fatal(err)
	}
	if resumo.TotalAvaliacoes.Uint64() != 1 || resumo.SomaNotas.Uint64() != 5 {
		t.Fatalf("resumo incorreto: %+v", resumo)
	}

	// Verifica tambem assinatura ECDSA de autenticacao (wallet.go)
	sig, err := pass.AssinarMensagem("VAIJUNTO_AUTH:alice")
	if err != nil {
		t.Fatal(err)
	}
	if !blockchain.VerificarAssinatura("VAIJUNTO_AUTH:alice", sig, pass.Endereco.Hex()) {
		t.Fatal("assinatura ECDSA valida foi rejeitada")
	}
	if blockchain.VerificarAssinatura("VAIJUNTO_AUTH:alice", sig, impostor.Endereco.Hex()) {
		t.Fatal("assinatura ECDSA de outro usuario foi aceita indevidamente")
	}
	_ = crypto.Keccak256
}
