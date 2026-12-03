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
NODEKEY_FILE="/network/keys/node${NODE_ID}/nodekey"

mkdir -p "${DATADIR}/geth" "${DATADIR}/keystore"

# Copia keystore apenas se ainda nao estiver presente no datadir
if [ -z "$(ls -A ${DATADIR}/keystore 2>/dev/null)" ]; then
  cp /network/keys/node${NODE_ID}/keystore/* "${DATADIR}/keystore/"
fi
cp "${NODEKEY_FILE}" "${DATADIR}/geth/nodekey"

# Inicializa bloco genesis apenas na primeira execucao (preserva historico em reinicios)
if [ ! -d "${DATADIR}/geth/chaindata" ]; then
  echo "[GETH ${NODE_ID}] Inicializando genesis.json..."
  geth --datadir "${DATADIR}" init /network/genesis.json
fi

# Resolve hostnames para IPv4 com retry (geth static-nodes exige IPv4 literal)
resolve_ip() {
  HOST="$1"
  case "$HOST" in
    *[!0-9.]*)
      TENT=0
      while [ "$TENT" -lt 20 ]; do
        RESOLVED=$(getent ahostsv4 "$HOST" 2>/dev/null | awk '{print $1}' | head -n 1)
        if [ -z "$RESOLVED" ]; then
          RESOLVED=$(getent hosts "$HOST" 2>/dev/null | awk '{print $1}' | head -n 1)
        fi
        if [ -n "$RESOLVED" ]; then
          echo "$RESOLVED"
          return 0
        fi
        TENT=$((TENT + 1))
        sleep 1
      done
      echo "$HOST"
      ;;
    *)
      echo "$HOST"
      ;;
  esac
}

R_IP1=$(resolve_ip "$IP1")
R_IP2=$(resolve_ip "$IP2")
R_IP3=$(resolve_ip "$IP3")

ENODE1="enode://${ENODE_PUB_1}@${R_IP1}:${P2P_PORT_1}?discport=0"
ENODE2="enode://${ENODE_PUB_2}@${R_IP2}:${P2P_PORT_2}?discport=0"
ENODE3="enode://${ENODE_PUB_3}@${R_IP3}:${P2P_PORT_3}?discport=0"

# Monta static-nodes.json com os outros dois nos (sem ponto unico de falha)
PEERS="["
SEP=""
if [ "$NODE_ID" != "1" ]; then
  PEERS="${PEERS}${SEP}\"${ENODE1}\""
  SEP=","
fi
if [ "$NODE_ID" != "2" ]; then
  PEERS="${PEERS}${SEP}\"${ENODE2}\""
  SEP=","
fi
if [ "$NODE_ID" != "3" ]; then
  PEERS="${PEERS}${SEP}\"${ENODE3}\""
fi
PEERS="${PEERS}]"

# Grava static-nodes.json em ambos os caminhos reconhecidos pelo Geth
echo "${PEERS}" > "${DATADIR}/geth/static-nodes.json"
echo "${PEERS}" > "${DATADIR}/static-nodes.json"

echo "[GETH ${NODE_ID}] Signer: ${SIGNER_ADDR}"
echo "[GETH ${NODE_ID}] Static peers: ${PEERS}"

# Conector resiliente em background: garante pareamento via admin_addPeer mesmo se outro no subir depois
(
  sleep 4
  while true; do
    if [ "$NODE_ID" != "1" ]; then
      wget -qO- --header="Content-Type: application/json" \
        --post-data="{\"jsonrpc\":\"2.0\",\"method\":\"admin_addPeer\",\"params\":[\"${ENODE1}\"],\"id\":1}" \
        "http://127.0.0.1:${PORT_RPC}" >/dev/null 2>&1 || true
    fi
    if [ "$NODE_ID" != "2" ]; then
      wget -qO- --header="Content-Type: application/json" \
        --post-data="{\"jsonrpc\":\"2.0\",\"method\":\"admin_addPeer\",\"params\":[\"${ENODE2}\"],\"id\":2}" \
        "http://127.0.0.1:${PORT_RPC}" >/dev/null 2>&1 || true
    fi
    if [ "$NODE_ID" != "3" ]; then
      wget -qO- --header="Content-Type: application/json" \
        --post-data="{\"jsonrpc\":\"2.0\",\"method\":\"admin_addPeer\",\"params\":[\"${ENODE3}\"],\"id\":3}" \
        "http://127.0.0.1:${PORT_RPC}" >/dev/null 2>&1 || true
    fi
    sleep 10
  done
) &

exec geth \
  --datadir "${DATADIR}" \
  --nodekey "${NODEKEY_FILE}" \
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
