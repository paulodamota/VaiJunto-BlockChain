package blockchain

import (
	"crypto/ecdsa"
	"encoding/hex"
	"fmt"
	"math"
	"math/big"
	"os"
	"path/filepath"
	"strings"

	"vaijunto/blockchain/bindings"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
)

const (
	// GasLimitPadrao cobre criacao de escrow multi-trecho, conclusao e avaliacoes com folga.
	GasLimitPadrao uint64 = 1_500_000
	// GasPricePadrao de 20 Gwei (folga acima do baseFee inicial de 1 Gwei do EIP-1559/London).
	GasPricePadrao int64 = 20_000_000_000
)

// Carteira representa a identidade criptografica ECDSA (secp256k1) de um usuario (passageiro ou motorista).
// A chave privada permanece exclusivamente no lado do cliente, garantindo nao-repudio.
type Carteira struct {
	PrivKey  *ecdsa.PrivateKey
	Endereco common.Address
}

// NovaCarteiraAleatoria gera um novo par de chaves ECDSA em memoria (util em testes).
func NovaCarteiraAleatoria() (*Carteira, error) {
	priv, err := crypto.GenerateKey()
	if err != nil {
		return nil, fmt.Errorf("erro ao gerar chave ECDSA: %w", err)
	}
	return &Carteira{
		PrivKey:  priv,
		Endereco: crypto.PubkeyToAddress(priv.PublicKey),
	}, nil
}

// CarregarOuCriarCarteira carrega a chave privada local do usuario em <pasta>/<nome>.key,
// ou gera e persiste uma nova chave caso ainda nao exista.
func CarregarOuCriarCarteira(pasta, nomeUsuario string) (*Carteira, error) {
	if err := os.MkdirAll(pasta, 0700); err != nil {
		return nil, fmt.Errorf("erro ao criar pasta de carteiras: %w", err)
	}
	nomeLimpo := strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' || r == '-' {
			return r
		}
		return '_'
	}, nomeUsuario)
	caminho := filepath.Join(pasta, nomeLimpo+".key")

	if dados, err := os.ReadFile(caminho); err == nil {
		priv, err := crypto.HexToECDSA(strings.TrimSpace(string(dados)))
		if err != nil {
			return nil, fmt.Errorf("erro ao decodificar chave salva em %s: %w", caminho, err)
		}
		return &Carteira{
			PrivKey:  priv,
			Endereco: crypto.PubkeyToAddress(priv.PublicKey),
		}, nil
	}

	c, err := NovaCarteiraAleatoria()
	if err != nil {
		return nil, err
	}
	keyHex := hex.EncodeToString(crypto.FromECDSA(c.PrivKey))
	if err := os.WriteFile(caminho, []byte(keyHex), 0600); err != nil {
		return nil, fmt.Errorf("erro ao salvar chave em %s: %w", caminho, err)
	}
	return c, nil
}

// AssinarMensagem assina um texto arbitrario com a chave privada ECDSA para prova de posse da carteira.
func (c *Carteira) AssinarMensagem(mensagem string) (string, error) {
	hash := crypto.Keccak256Hash([]byte(mensagem))
	sig, err := crypto.Sign(hash.Bytes(), c.PrivKey)
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(sig), nil
}

// VerificarAssinatura valida se a assinatura hex corresponde ao endereco Ethereum esperado.
func VerificarAssinatura(mensagem, assinaturaHex, enderecoEsperado string) bool {
	sig, err := hex.DecodeString(strings.TrimPrefix(assinaturaHex, "0x"))
	if err != nil || len(sig) != 65 {
		return false
	}
	hash := crypto.Keccak256Hash([]byte(mensagem))
	pubKey, err := crypto.SigToPub(hash.Bytes(), sig)
	if err != nil {
		return false
	}
	recuperado := crypto.PubkeyToAddress(*pubKey)
	return strings.EqualFold(recuperado.Hex(), enderecoEsperado)
}

// ItinerarioIDToBytes32 converte o ID string (UUID do 2PC) em um bytes32 deterministico para os contratos.
// Se o id ja for um hash bytes32 em hex ("0x" + 64 chars hex), decodifica diretamente sem aplicar novo hash.
func ItinerarioIDToBytes32(id string) [32]byte {
	limpo := strings.TrimSpace(id)
	if strings.HasPrefix(limpo, "0x") && len(limpo) == 66 {
		if b, err := hex.DecodeString(limpo[2:]); err == nil && len(b) == 32 {
			var out [32]byte
			copy(out[:], b)
			return out
		}
	}
	return crypto.Keccak256Hash([]byte(limpo))
}

// ReaisParaCentavos converte um valor em float64 (ex.: 45.50) para centavos de VJT (*big.Int = 4550).
func ReaisParaCentavos(valor float64) *big.Int {
	centavos := int64(math.Round(valor * 100))
	if centavos < 0 {
		centavos = 0
	}
	return big.NewInt(centavos)
}

// CentavosParaReais converte centavos de VJT (*big.Int) para float64.
func CentavosParaReais(centavos *big.Int) float64 {
	if centavos == nil {
		return 0
	}
	f, _ := new(big.Float).SetInt(centavos).Float64()
	return f / 100.0
}

// assinarChamadaContrato empacota a chamada ABI, cria uma transacao Ethereum e a assina localmente (EIP-155).
func (c *Carteira) assinarChamadaContrato(
	chainID *big.Int,
	nonce uint64,
	contratoAddr common.Address,
	abiJSON string,
	metodo string,
	args ...interface{},
) (string, error) {
	parsedABI, err := abi.JSON(strings.NewReader(abiJSON))
	if err != nil {
		return "", fmt.Errorf("erro ao carregar ABI: %w", err)
	}
	data, err := parsedABI.Pack(metodo, args...)
	if err != nil {
		return "", fmt.Errorf("erro ao empacotar chamada %s: %w", metodo, err)
	}

	tx := types.NewTransaction(
		nonce,
		contratoAddr,
		big.NewInt(0),
		GasLimitPadrao,
		big.NewInt(GasPricePadrao),
		data,
	)

	signer := types.LatestSignerForChainID(chainID)
	signedTx, err := types.SignTx(tx, signer, c.PrivKey)
	if err != nil {
		return "", fmt.Errorf("erro ao assinar transacao %s: %w", metodo, err)
	}

	rawBytes, err := signedTx.MarshalBinary()
	if err != nil {
		return "", fmt.Errorf("erro ao serializar transacao assinada: %w", err)
	}
	return hex.EncodeToString(rawBytes), nil
}

// AssinarCriarReservaEscrow assina offline a transacao de bloqueio de creditos (escrow) pelo passageiro.
func (c *Carteira) AssinarCriarReservaEscrow(
	chainID *big.Int,
	nonce uint64,
	escrowAddr common.Address,
	itinerarioID string,
	motoristas []common.Address,
	valores []*big.Int,
	empresaIDs []uint8,
	horarios []*big.Int,
) (string, error) {
	return c.assinarChamadaContrato(
		chainID,
		nonce,
		escrowAddr,
		bindings.VaiJuntoEscrowMetaData.ABI,
		"criarReservaEscrow",
		ItinerarioIDToBytes32(itinerarioID),
		motoristas,
		valores,
		empresaIDs,
		horarios,
	)
}

// AssinarConcluirViagem assina offline a conclusao da viagem (distribuicao atomica aos motoristas).
func (c *Carteira) AssinarConcluirViagem(chainID *big.Int, nonce uint64, escrowAddr common.Address, itinerarioID string) (string, error) {
	return c.assinarChamadaContrato(
		chainID,
		nonce,
		escrowAddr,
		bindings.VaiJuntoEscrowMetaData.ABI,
		"concluirViagem",
		ItinerarioIDToBytes32(itinerarioID),
	)
}

// AssinarCancelarPorPassageiro assina offline o cancelamento da reserva pelo passageiro (regras on-chain).
func (c *Carteira) AssinarCancelarPorPassageiro(chainID *big.Int, nonce uint64, escrowAddr common.Address, itinerarioID string) (string, error) {
	return c.assinarChamadaContrato(
		chainID,
		nonce,
		escrowAddr,
		bindings.VaiJuntoEscrowMetaData.ABI,
		"cancelarPorPassageiro",
		ItinerarioIDToBytes32(itinerarioID),
	)
}

// AssinarCancelarPorMotorista assina offline o cancelamento da viagem por um motorista participante.
func (c *Carteira) AssinarCancelarPorMotorista(chainID *big.Int, nonce uint64, escrowAddr common.Address, itinerarioID string) (string, error) {
	return c.assinarChamadaContrato(
		chainID,
		nonce,
		escrowAddr,
		bindings.VaiJuntoEscrowMetaData.ABI,
		"cancelarPorMotorista",
		ItinerarioIDToBytes32(itinerarioID),
	)
}

// AssinarRegistrarNoShow assina offline o registro de ausencia do passageiro no embarque.
func (c *Carteira) AssinarRegistrarNoShow(chainID *big.Int, nonce uint64, escrowAddr common.Address, itinerarioID string) (string, error) {
	return c.assinarChamadaContrato(
		chainID,
		nonce,
		escrowAddr,
		bindings.VaiJuntoEscrowMetaData.ABI,
		"registrarNoShow",
		ItinerarioIDToBytes32(itinerarioID),
	)
}

// AssinarAvaliar assina offline uma avaliacao publica e imutavel (nota 1 a 5).
func (c *Carteira) AssinarAvaliar(
	chainID *big.Int,
	nonce uint64,
	repAddr common.Address,
	itinerarioID string,
	avaliado common.Address,
	nota uint8,
	comentario string,
) (string, error) {
	return c.assinarChamadaContrato(
		chainID,
		nonce,
		repAddr,
		bindings.VaiJuntoReputacaoMetaData.ABI,
		"avaliar",
		ItinerarioIDToBytes32(itinerarioID),
		avaliado,
		nota,
		comentario,
	)
}

// AssinarRegistrarDenuncia assina offline uma denuncia publica e imutavel contra outro participante.
func (c *Carteira) AssinarRegistrarDenuncia(
	chainID *big.Int,
	nonce uint64,
	repAddr common.Address,
	itinerarioID string,
	acusado common.Address,
	descricao string,
) (string, error) {
	return c.assinarChamadaContrato(
		chainID,
		nonce,
		repAddr,
		bindings.VaiJuntoReputacaoMetaData.ABI,
		"registrarDenuncia",
		ItinerarioIDToBytes32(itinerarioID),
		acusado,
		descricao,
	)
}
