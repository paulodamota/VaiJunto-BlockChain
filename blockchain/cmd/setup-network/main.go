// Ferramenta de inicializacao da rede privada Geth (Clique PoA) com 3 validadores (SE, BA, MG).
// Gera deterministica e criptograficamente as chaves dos 3 signers, seus keystores JSON v3,
// as nodekeys P2P, os IDs enode e o arquivo genesis.json com o extraData Clique valido.
package main

import (
	"crypto/ecdsa"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/ethereum/go-ethereum/accounts/keystore"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

type NodeInfo struct {
	ID            int    `json:"id"`
	Nome          string `json:"nome"`
	SignerAddress string `json:"signer_address"`
	SignerPrivKey string `json:"signer_privkey"`
	NodeKey       string `json:"nodekey"`
	EnodePubKey   string `json:"enode_pubkey"`
	RPCPort       int    `json:"rpc_port"`
	P2PPort       int    `json:"p2p_port"`
}

const senhaPadrao = "vaijunto123"

// Sementes deterministicas para gerar as 3 chaves de validadores e 3 nodekeys
// (reprodutiveis em qualquer maquina do laboratorio).
func chaveDeterministica(seed string) *ecdsa.PrivateKey {
	hash := crypto.Keccak256([]byte(seed))
	priv, err := crypto.ToECDSA(hash)
	if err != nil {
		log.Fatalf("erro ao derivar chave para %s: %v", seed, err)
	}
	return priv
}

func main() {
	baseDir := filepath.Join("blockchain", "network")
	keysDir := filepath.Join(baseDir, "keys")
	if err := os.MkdirAll(keysDir, 0755); err != nil {
		log.Fatalf("erro ao criar diretorio keys: %v", err)
	}

	nomes := []string{"Sergipe (SE)", "Bahia (BA)", "Minas Gerais (MG)"}
	rpcPorts := []int{8545, 8546, 8547}
	p2pPorts := []int{30303, 30304, 30305}

	var nodes []NodeInfo
	var signerAddrs []common.Address

	// Salva arquivo de senha usado pelo Geth para desbloquear o signer Clique
	passFile := filepath.Join(baseDir, "password.txt")
	if err := os.WriteFile(passFile, []byte(senhaPadrao+"\n"), 0644); err != nil {
		log.Fatalf("erro ao salvar password.txt: %v", err)
	}

	for i := 0; i < 3; i++ {
		id := i + 1
		signerPriv := chaveDeterministica(fmt.Sprintf("vaijunto-clique-signer-empresa-%d-v1", id))
		nodePriv := chaveDeterministica(fmt.Sprintf("vaijunto-p2p-nodekey-empresa-%d-v1", id))

		signerAddr := crypto.PubkeyToAddress(signerPriv.PublicKey)
		signerAddrs = append(signerAddrs, signerAddr)

		// Gera keystore JSON v3 oficial do Geth para cada no
		nodeKeyDir := filepath.Join(keysDir, fmt.Sprintf("node%d", id))
		_ = os.RemoveAll(nodeKeyDir)
		ksDir := filepath.Join(nodeKeyDir, "keystore")
		if err := os.MkdirAll(ksDir, 0755); err != nil {
			log.Fatalf("erro ao criar keystore node%d: %v", id, err)
		}

		ks := keystore.NewKeyStore(ksDir, keystore.LightScryptN, keystore.LightScryptP)
		if _, err := ks.ImportECDSA(signerPriv, senhaPadrao); err != nil {
			log.Fatalf("erro ao importar chave no keystore node%d: %v", id, err)
		}

		// Salva nodekey (32 bytes hex sem 0x) e enode pubkey (64 bytes hex sem prefixo 04)
		nodeKeyHex := hex.EncodeToString(crypto.FromECDSA(nodePriv))
		if err := os.WriteFile(filepath.Join(nodeKeyDir, "nodekey"), []byte(nodeKeyHex), 0644); err != nil {
			log.Fatalf("erro ao salvar nodekey node%d: %v", id, err)
		}

		pubBytes := crypto.FromECDSAPub(&nodePriv.PublicKey) // 65 bytes (0x04 + X + Y)
		enodePubHex := hex.EncodeToString(pubBytes[1:])      // 64 bytes (128 hex chars)

		// Salva endereco do signer em arquivo texto para o entrypoint-geth.sh
		if err := os.WriteFile(filepath.Join(nodeKeyDir, "signer.addr"), []byte(signerAddr.Hex()), 0644); err != nil {
			log.Fatalf("erro ao salvar signer.addr node%d: %v", id, err)
		}

		nodes = append(nodes, NodeInfo{
			ID:            id,
			Nome:          nomes[i],
			SignerAddress: signerAddr.Hex(),
			SignerPrivKey: hex.EncodeToString(crypto.FromECDSA(signerPriv)),
			NodeKey:       nodeKeyHex,
			EnodePubKey:   enodePubHex,
			RPCPort:       rpcPorts[i],
			P2PPort:       p2pPorts[i],
		})
	}

	// Monta extraData no formato Clique:
	// 32 bytes vanity (zeros) + N*20 bytes signers + 65 bytes proposer seal (zeros)
	var extraBuilder strings.Builder
	extraBuilder.WriteString("0x")
	extraBuilder.WriteString(strings.Repeat("00", 32))
	for _, addr := range signerAddrs {
		extraBuilder.WriteString(strings.ToLower(strings.TrimPrefix(addr.Hex(), "0x")))
	}
	extraBuilder.WriteString(strings.Repeat("00", 65))

	// Aloca 1.000.000 ETH nativos para cada empresa (usado apenas para gas na rede privada)
	alloc := make(map[string]map[string]string)
	for _, addr := range signerAddrs {
		alloc[strings.ToLower(strings.TrimPrefix(addr.Hex(), "0x"))] = map[string]string{
			"balance": "1000000000000000000000000",
		}
	}

	genesis := map[string]interface{}{
		"config": map[string]interface{}{
			"chainId":             13370,
			"homesteadBlock":      0,
			"eip150Block":         0,
			"eip155Block":         0,
			"eip158Block":         0,
			"byzantiumBlock":      0,
			"constantinopleBlock": 0,
			"petersburgBlock":     0,
			"istanbulBlock":       0,
			"berlinBlock":         0,
			"londonBlock":         0,
			"clique": map[string]interface{}{
				"period": 2,
				"epoch":  30000,
			},
		},
		"difficulty": "1",
		"gasLimit":   "30000000",
		"extraData":  extraBuilder.String(),
		"alloc":      alloc,
	}

	genesisBytes, err := json.MarshalIndent(genesis, "", "  ")
	if err != nil {
		log.Fatalf("erro ao serializar genesis.json: %v", err)
	}
	if err := os.WriteFile(filepath.Join(baseDir, "genesis.json"), genesisBytes, 0644); err != nil {
		log.Fatalf("erro ao gravar genesis.json: %v", err)
	}

	nodesBytes, err := json.MarshalIndent(nodes, "", "  ")
	if err != nil {
		log.Fatalf("erro ao serializar nodes.json: %v", err)
	}
	if err := os.WriteFile(filepath.Join(baseDir, "nodes.json"), nodesBytes, 0644); err != nil {
		log.Fatalf("erro ao gravar nodes.json: %v", err)
	}

	// Gera arquivo env com os enode pubkeys para o entrypoint-geth.sh
	var enodeEnv strings.Builder
	for _, n := range nodes {
		enodeEnv.WriteString(fmt.Sprintf("ENODE_PUB_%d=%s\n", n.ID, n.EnodePubKey))
	}
	if err := os.WriteFile(filepath.Join(baseDir, "enodes.env"), []byte(enodeEnv.String()), 0644); err != nil {
		log.Fatalf("erro ao gravar enodes.env: %v", err)
	}

	fmt.Println("Rede Geth Clique gerada com sucesso em blockchain/network/!")
	for _, n := range nodes {
		fmt.Printf("  No %d (%s): Signer=%s | EnodePub=%.16s...\n", n.ID, n.Nome, n.SignerAddress, n.EnodePubKey)
	}
}
