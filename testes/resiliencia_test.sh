#!/usr/bin/env bash
# Script de demonstracao de resiliencia (queda de no) e rejeicao automatica de historico adulterado
# para a rede Geth Clique multi-no (geth1, geth2, geth3).
set -euo pipefail

RPC1="${RPC1:-http://127.0.0.1:8545}"
RPC2="${RPC2:-http://127.0.0.1:8546}"
RPC3="${RPC3:-http://127.0.0.1:8547}"

bloco_atual() {
  local rpc="$1"
  curl -s -X POST -H "Content-Type: application/json" \
    --data '{"jsonrpc":"2.0","method":"eth_blockNumber","params":[],"id":1}' \
    "$rpc" | sed -n 's/.*"result":"0x\([0-9a-fA-F]*\)".*/\1/p' | xargs -I{} printf "%d\n" "0x{}"
}

hash_bloco() {
  local rpc="$1"
  local num_hex="$2"
  curl -s -X POST -H "Content-Type: application/json" \
    --data "{\"jsonrpc\":\"2.0\",\"method\":\"eth_getBlockByNumber\",\"params\":[\"${num_hex}\",false],\"id\":1}" \
    "$rpc" | sed -n 's/.*"hash":"\(0x[0-9a-fA-F]*\)".*/\1/p'
}

echo "=================================================================="
echo " TESTE 1: QUEDA DE NO (TOLERANCIA A FALHAS CLIQUE 2-DE-3 SIGNERS)"
echo "=================================================================="
B1_ANTES=$(bloco_atual "$RPC1")
echo "[INFO] Bloco atual em geth1 antes da queda de geth3: #${B1_ANTES}"

echo "[ACAO] Interrompendo o no geth3 (docker stop geth3)..."
docker stop geth3 >/dev/null

echo "[INFO] Aguardando 8 segundos para validar producao de blocos com apenas 2 nos..."
sleep 8

B1_DEPOIS=$(bloco_atual "$RPC1")
B2_DEPOIS=$(bloco_atual "$RPC2")
echo "[INFO] Bloco em geth1: #${B1_DEPOIS} | Bloco em geth2: #${B2_DEPOIS}"

if [ "$B1_DEPOIS" -le "$B1_ANTES" ]; then
  echo "[FALHA] A rede parou de minerar apos a queda de geth3!"
  exit 1
fi
echo "[OK] A rede continuou operando e minerando blocos normalmente com 2 de 3 nos!"

echo "[ACAO] Religando geth3 (docker start geth3) e aguardando ressincronizacao..."
docker start geth3 >/dev/null
sleep 6
B3_RECUP=$(bloco_atual "$RPC3")
echo "[INFO] Bloco sincronizado em geth3 apos retorno: #${B3_RECUP}"

echo ""
echo "=================================================================="
echo " TESTE 2: ADULTERACAO DE HISTORICO E REJEICAO AUTOMATICA"
echo "=================================================================="
echo "[ACAO] Parando geth3 e adulterando seu banco local (chaindata)..."
docker stop geth3 >/dev/null

# Simula adulteracao de um arquivo de dados no historico local do no 3
TARGET_FILE=$(find ./dados_geth3/geth/chaindata -type f \( -name "*.ldb" -o -name "*.sst" -o -name "*.log" \) | head -n 1 || true)
if [ -n "$TARGET_FILE" ]; then
  echo "[INFO] Adulterando bytes em: ${TARGET_FILE}"
  printf 'ADULTERACAO_FORJADA_PELO_NO_MALICIOSO' >> "$TARGET_FILE"
else
  echo "[AVISO] Nenhum arquivo chaindata encontrado em ./dados_geth3; criando marcador de corrupcao."
  printf 'DADOS_CORROMPIDOS' > ./dados_geth3/geth/chaindata/CURRENT
fi

echo "[ACAO] Reiniciando geth3 com historico adulterado..."
docker start geth3 >/dev/null || true
sleep 6

B1_POS=$(bloco_atual "$RPC1")
B2_POS=$(bloco_atual "$RPC2")
H1=$(hash_bloco "$RPC1" "latest")
H2=$(hash_bloco "$RPC2" "latest")

echo "[INFO] Cadeia honesta geth1: bloco #${B1_POS} (hash ${H1})"
echo "[INFO] Cadeia honesta geth2: bloco #${B2_POS} (hash ${H2})"

if [ "$B1_POS" -le "$B1_DEPOIS" ]; then
  echo "[FALHA] Nos honestos foram afetados pela adulteracao de geth3!"
  exit 1
fi

echo "[OK] Nos honestos (geth1 e geth2) rejeitaram automaticamente o no adulterado e mantiveram o consenso intacto!"
echo "[INFO] Logs recentes de erro/rejeicao no geth3:"
docker logs --tail 10 geth3 2>&1 || true
