#!/bin/sh
set -e

NODE_ID="${NODE_ID:-1}"
IP1="${IP1:-geth1}"
IP2="${IP2:-geth2}"
IP3="${IP3:-geth3}"
PORT_P2P="${PORT_P2P:-30303}"
PORT_RPC="${PORT_RPC:-8545}"
P2P_PORT_1="${P2P_PORT_1:-30303}"
P2P_PORT_2="${P2P_PORT_2:-30303}"
P2P_PORT_3="${P2P_PORT_3:-30303}"

DATADIR="/data/geth"

# Carrega chaves publicas enode geradas deterministicamente
. /network/enodes.env

SIGNER_ADDR=$(cat "/network/keys/node${NODE_ID}/signer.addr")

mkdir -p "${DATADIR}/geth" "${DATADIR}/keystore"

# Copia keystore e nodekey apenas se ainda nao estiverem presentes no datadir
if [ -z "$(ls -A ${DATADIR}/keystore 2>/dev/null)" ]; then
  cp /network/keys/node${NODE_ID}/keystore/* "${DATADIR}/keystore/"
fi
cp "/network/keys/node${NODE_ID}/nodekey" "${DATADIR}/geth/nodekey"

# Inicializa bloco genesis apenas na primeira execucao (preserva historico em reinicios)
if [ ! -d "${DATADIR}/geth/chaindata" ]; then
  echo "[GETH ${NODE_ID}] Inicializando genesis.json..."
  geth --datadir "${DATADIR}" init /network/genesis.json
fi

# Resolve hostnames para IPv4 quando necessario (geth static-nodes exige IP ou hostname resolvivel)
resolve_ip() {
  HOST="$1"
  # Se ja for IP numerico, retorna direto
  case "$HOST" in
    *[!0-9.]*)
      RESOLVED=$(getent hosts "$HOST" | awk '{print $1}' | head -n 1)
      if [ -n "$RESOLVED" ]; then
        echo "$RESOLVED"
      else
        echo "$HOST"
      fi
      ;;
    *)
      echo "$HOST"
      ;;
  esac
}

R_IP1=$(resolve_ip "$IP1")
R_IP2=$(resolve_ip "$IP2")
R_IP3=$(resolve_ip "$IP3")

# Monta static-nodes.json com os outros dois nos (sem ponto unico de falha / sem bootnode unico)
PEERS="["
SEP=""
if [ "$NODE_ID" != "1" ]; then
  PEERS="${PEERS}${SEP}\"enode://${ENODE_PUB_1}@${R_IP1}:${P2P_PORT_1}\""
  SEP=","
fi
if [ "$NODE_ID" != "2" ]; then
  PEERS="${PEERS}${SEP}\"enode://${ENODE_PUB_2}@${R_IP2}:${P2P_PORT_2}\""
  SEP=","
fi
if [ "$NODE_ID" != "3" ]; then
  PEERS="${PEERS}${SEP}\"enode://${ENODE_PUB_3}@${R_IP3}:${P2P_PORT_3}\""
fi
PEERS="${PEERS}]"

echo "${PEERS}" > "${DATADIR}/geth/static-nodes.json"
echo "[GETH ${NODE_ID}] Signer: ${SIGNER_ADDR}"
echo "[GETH ${NODE_ID}] Static peers: ${PEERS}"

exec geth \
  --datadir "${DATADIR}" \
  --networkid 13370 \
  --port "${PORT_P2P}" \
  --http \
  --http.addr 0.0.0.0 \
  --http.port "${PORT_RPC}" \
  --http.corsdomain "*" \
  --http.vhosts "*" \
  --http.api "eth,net,web3,personal,clique,admin,txpool,debug" \
  --unlock "${SIGNER_ADDR}" \
  --password /network/password.txt \
  --allow-insecure-unlock \
  --mine \
  --miner.etherbase "${SIGNER_ADDR}" \
  --miner.gasprice 0 \
  --nodiscover \
  --syncmode "full" \
  --verbosity 3
