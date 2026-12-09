#!/usr/bin/env bash
# Rehearse the whole public-testnet flow locally: five founders, one collected
# genesis, five nodes on loopback with separate ports. Proves that the genesis
# ceremony works before spending money on VPS machines.
#
# Usage: rehearse-local.sh
#   COUNT=3 rehearse-local.sh   # smaller network
#   KEEP=1 rehearse-local.sh   # leave the nodes running for manual checks
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=lib.sh
source "$SCRIPT_DIR/lib.sh"

require_bin
require_cmd jq
require_cmd curl

REH="$TESTNET_DIR/.rehearsal"
COUNT="${COUNT:-5}"

RPC_BASE="$RPC_PORT"
P2P_BASE="$P2P_PORT"
REST_BASE="$REST_PORT"
GRPC_BASE="$GRPC_PORT"
PROM_BASE="$PROMETHEUS_PORT"
PPROF_BASE="$PPROF_PORT"

PIDS=()
cleanup() {
  if [ "${KEEP:-0}" = "1" ]; then
    warn "KEEP=1: nodes are still running"
    for i in $(seq 1 "$COUNT"); do
      warn "  node$i rpc=$((RPC_BASE + i * 10)) log=$REH/founder$i/node.log"
    done
    return
  fi
  for pid in "${PIDS[@]:-}"; do
    kill "$pid" 2>/dev/null || true
  done
  wait 2>/dev/null || true
}
trap cleanup EXIT

log "cleaning $REH"
rm -rf "$REH"
mkdir -p "$REH"

MANIFESTS=()
for i in $(seq 1 "$COUNT"); do
  KEYRING=test BIN="$BIN" \
    bash "$SCRIPT_DIR/init-founder.sh" "node$i" "$REH/founder$i" >/dev/null 2>&1
  MANIFESTS+=("$REH/founder$i/founder.json")
done

log "building shared genesis"
GENESIS_TIME="${GENESIS_TIME:-$(date -u +%Y-%m-%dT%H:%M:%SZ)}" \
  bash "$SCRIPT_DIR/build-genesis.sh" "$REH/genesis" "${MANIFESTS[@]}" >/dev/null

GENESIS_FILE="$REH/genesis/genesis.json"
for i in $(seq 1 "$COUNT"); do
  home="$REH/founder$i"
  cp "$GENESIS_FILE" "$home/config/genesis.json"

  RPC_PORT=$((RPC_BASE + i * 10))
  P2P_PORT=$((P2P_BASE + i * 10))
  REST_PORT=$((REST_BASE + i * 10))
  GRPC_PORT=$((GRPC_BASE + i * 10))
  PROMETHEUS_PORT=$((PROM_BASE + i * 10))
  PPROF_PORT=$((PPROF_BASE + i * 10))

  # Dial only higher-index peers so every pair has exactly one dialer and no
  # simultaneous connections. The result is still fully connected: node1 dials
  # node2/node3, node2 dials node3. PEX is off so the rehearsal does not depend
  # on address discovery; production nodes keep PEX on and use seeds.
  PEERS=""
  for j in $(seq 1 "$COUNT"); do
    [ "$j" -le "$i" ] && continue
    peer_id="$(jq -r '.node_id' "$REH/founder$j/founder.json")"
    PEERS="${PEERS:+$PEERS,}$peer_id@127.0.0.1:$((P2P_BASE + j * 10))"
  done
  PERSISTENT_PEERS="$PEERS"
  SEEDS=""
  PEX_ENABLED=false
  patch_public_config "$home" 127.0.0.1
done

# Start from the highest index down: persistent peers are already listening
# when the lower-index nodes dial them.
for i in $(seq "$COUNT" -1 1); do
  home="$REH/founder$i"
  rpc=$((RPC_BASE + i * 10))
  p2p=$((P2P_BASE + i * 10))
  log "starting node$i (rpc $rpc, p2p $p2p)"
  "$BIN" start --home "$home" >"$home/node.log" 2>&1 &
  PIDS+=("$!")
  if ! wait_for_rpc "$rpc" 30; then
    tail -n 20 "$home/node.log" >&2 || true
    die "node$i did not open rpc port $rpc"
  fi
done

if ! wait_for_blocks "$((RPC_BASE + 10))" 3 90; then
  for i in $(seq 1 "$COUNT"); do
    warn "node$i log tail:"
    tail -n 15 "$REH/founder$i/node.log" >&2 || true
  done
  die "network did not produce 3 blocks in 90s"
fi

HEIGHT="$(curl -sf "http://127.0.0.1:$((RPC_BASE + 10))/status" | jq -r '.result.sync_info.latest_block_height')"
VALIDATORS="$(curl -sf "http://127.0.0.1:$((REST_BASE + 10))/cosmos/staking/v1beta1/validators?status=BOND_STATUS_BONDED" | jq '.validators | length')"
GENESIS_HASH="$(sha256_file "$REH/genesis/genesis.json")"

cat <<EOF

Rehearsal passed
  chain:      $CHAIN_ID
  height:     $HEIGHT
  validators: $VALIDATORS / $COUNT bonded
  genesis:    $GENESIS_HASH
  data:       $REH
EOF
