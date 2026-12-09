#!/usr/bin/env bash
# Rehearse the public testnet with five validators in Docker. Unlike the
# loopback rehearsal, every node gets its own IP, which is how real validators
# see each other.
#
# Usage: rehearse-docker.sh
#   COUNT=3 rehearse-docker.sh
#   KEEP=1 rehearse-docker.sh   # leave containers running
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=lib.sh
source "$SCRIPT_DIR/lib.sh"

require_cmd docker
require_cmd jq
require_cmd curl

COUNT="${COUNT:-5}"
HOST_BIN="${HOST_BIN:-$ROOT_DIR/chain/build/mabed}"
REH="$TESTNET_DIR/.rehearsal-docker"
NET="mabed-rehearsal"
SUBNET="172.28.0.0/24"
SUBNET_PREFIX="172.28.0"
FIRST_IP=11
NODE1_RPC_PORT="${NODE1_RPC_PORT:-36657}"
NODE1_REST_PORT="${NODE1_REST_PORT:-31317}"

case "$(uname -m)" in
  arm64 | aarch64) GOARCH=arm64 ;;
  x86_64 | amd64) GOARCH=amd64 ;;
  *) die "unsupported host architecture: $(uname -m)" ;;
esac

CONTAINERS=()
cleanup() {
  if [ "${KEEP:-0}" = "1" ]; then
    warn "KEEP=1: containers are still running"
    warn "  logs:   docker logs -f mabed-rehearsal-node1"
    warn "  rpc:    http://127.0.0.1:$NODE1_RPC_PORT"
    warn "  stop:   docker rm -f $(printf 'mabed-rehearsal-node%s ' $(seq 1 "$COUNT"))"
    return
  fi
  for name in "${CONTAINERS[@]:-}"; do
    docker rm -f "$name" >/dev/null 2>&1 || true
  done
  docker network rm "$NET" >/dev/null 2>&1 || true
}
trap cleanup EXIT

log "building linux/$GOARCH binary"
mkdir -p "$REH/bin"
(cd "$ROOT_DIR/chain" && GOOS=linux GOARCH="$GOARCH" CGO_ENABLED=0 \
  go build -trimpath -o "$REH/bin/mabed" ./cmd/mabed)

cat >"$REH/Dockerfile" <<'EOF'
FROM debian:bookworm-slim
RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates curl jq \
    && rm -rf /var/lib/apt/lists/*
COPY bin/mabed /usr/local/bin/mabed
ENTRYPOINT ["/usr/local/bin/mabed"]
EOF
docker build -q -t mabed-rehearsal:local -f "$REH/Dockerfile" "$REH" >/dev/null

rm -rf "$REH/founder"*
mkdir -p "$REH"
MANIFESTS=()
for i in $(seq 1 "$COUNT"); do
  KEYRING=test BIN="$HOST_BIN" \
    bash "$SCRIPT_DIR/init-founder.sh" "docker$i" "$REH/founder$i" >/dev/null 2>&1
  MANIFESTS+=("$REH/founder$i/founder.json")
done

GENESIS_TIME="${GENESIS_TIME:-$(date -u +%Y-%m-%dT%H:%M:%SZ)}" BIN="$HOST_BIN" \
  bash "$SCRIPT_DIR/build-genesis.sh" "$REH/genesis" "${MANIFESTS[@]}" >/dev/null

for i in $(seq 1 "$COUNT"); do
  home="$REH/founder$i"
  cp "$REH/genesis/genesis.json" "$home/config/genesis.json"

  # Fixed ports inside each container; the IP is what differs.
  RPC_PORT=26657
  P2P_PORT=26656
  REST_PORT=1317
  GRPC_PORT=9090
  PROMETHEUS_PORT=26660
  PPROF_PORT=6060

  PEERS=""
  for j in $(seq 1 "$COUNT"); do
    [ "$j" -le "$i" ] && continue
    peer_id="$(jq -r '.node_id' "$REH/founder$j/founder.json")"
    PEERS="${PEERS:+$PEERS,}$peer_id@$SUBNET_PREFIX.$((FIRST_IP + j)):26656"
  done
  PERSISTENT_PEERS="$PEERS"
  SEEDS=""
  PEX_ENABLED=false
  patch_public_config "$home" 0.0.0.0
done

docker network rm "$NET" >/dev/null 2>&1 || true
docker network create --subnet "$SUBNET" "$NET" >/dev/null

for i in $(seq 1 "$COUNT"); do
  name="$NET-node$i"
  home="$REH/founder$i"
  ip="$SUBNET_PREFIX.$((FIRST_IP + i))"
  args=(
    -d --name "$name" --network "$NET" --ip "$ip"
    -v "$home:/mabed" -e HOME=/tmp
    --user "$(id -u):$(id -g)"
  )
  if [ "$i" = "1" ]; then
    args+=(-p "$NODE1_RPC_PORT:26657" -p "$NODE1_REST_PORT:1317")
  fi
  log "starting node$i at $ip"
  docker run "${args[@]}" mabed-rehearsal:local start --home /mabed >/dev/null
  CONTAINERS+=("$name")
done

if ! wait_for_blocks "$NODE1_RPC_PORT" 3 120; then
  for i in $(seq 1 "$COUNT"); do
    warn "node$i log tail:"
    docker logs --tail 15 "$NET-node$i" >&2 || true
  done
  die "network did not produce 3 blocks in 120s"
fi

HEIGHT="$(curl -sf "http://127.0.0.1:$NODE1_RPC_PORT/status" | jq -r '.result.sync_info.latest_block_height')"
VALIDATORS="$(curl -sf "http://127.0.0.1:$NODE1_REST_PORT/cosmos/staking/v1beta1/validators?status=BOND_STATUS_BONDED" | jq '.validators | length')"
GENESIS_HASH="$(sha256_file "$REH/genesis/genesis.json")"

cat <<EOF

Docker rehearsal passed
  chain:      $CHAIN_ID
  height:     $HEIGHT
  validators: $VALIDATORS / $COUNT bonded
  genesis:    $GENESIS_HASH
  data:       $REH
EOF
