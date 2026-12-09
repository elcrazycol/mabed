#!/usr/bin/env bash
# Shared helpers for the public testnet scripts.
set -euo pipefail

TESTNET_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
ROOT_DIR="$(cd "$TESTNET_DIR/.." && pwd)"
# shellcheck source=../params.env
source "$TESTNET_DIR/params.env"

BIN="${BIN:-$ROOT_DIR/chain/build/mabed}"
if [ ! -x "$BIN" ] && [ -x /usr/local/bin/mabed ]; then
  BIN=/usr/local/bin/mabed
fi
KEYRING="${KEYRING:-test}"

log() { printf '\033[36m[testnet]\033[0m %s\n' "$*" >&2; }
warn() { printf '\033[33m[testnet]\033[0m %s\n' "$*" >&2; }
die() { printf '\033[31m[testnet] %s\033[0m\n' "$*" >&2; exit 1; }

require_cmd() {
  command -v "$1" >/dev/null 2>&1 || die "missing command: $1"
}

require_bin() {
  [ -x "$BIN" ] || die "binary not found: $BIN (run: make build)"
}

node_id() {
  "$BIN" comet show-node-id --home "$1"
}

sha256_file() {
  if command -v sha256sum >/dev/null 2>&1; then
    sha256sum "$1" | cut -d' ' -f1
  else
    shasum -a 256 "$1" | cut -d' ' -f1
  fi
}

# Rewrite the SDK's default stake denom to MBD everywhere in genesis.
patch_denom() {
  local genesis="$1" tmp="$1.tmp"
  jq --arg d "$DENOM" '
    walk(if type == "object" and .denom? == "stake" then .denom = $d else . end)
    | .app_state.staking.params.bond_denom = $d
    | .app_state.mint.params.mint_denom = $d
  ' "$genesis" >"$tmp"
  mv "$tmp" "$genesis"
}

# Configure a node for a public network. Ports can be overridden for rehearsal.
#   patch_public_config <home> [bind_addr]
patch_public_config() {
  local home="$1"
  local bind="${2:-0.0.0.0}"
  local cfg="$home/config/config.toml"
  local app="$home/config/app.toml"

  # --- config.toml ---------------------------------------------------------
  perl -0pi -e 's|(\[rpc\]\n(?:[^\[]*?))laddr = "[^"]*"|${1}laddr = "tcp://'"$bind"':'"$RPC_PORT"'"|s' "$cfg"
  perl -0pi -e 's|(\[rpc\]\n(?:[^\[]*?))cors_allowed_origins = \[[^\]]*\]|${1}cors_allowed_origins = ["*"]|s' "$cfg"
  perl -0pi -e 's|(\[p2p\]\n(?:[^\[]*?))laddr = "[^"]*"|${1}laddr = "tcp://'"$bind"':'"$P2P_PORT"'"|s' "$cfg"
  perl -0pi -e 's/^timeout_commit = .*/timeout_commit = "'"$TIMEOUT_COMMIT"'"/m' "$cfg"
  # Values may contain '@' and '/', so hand them to perl through the
  # environment instead of interpolating them into the substitution.
  EXT_ADDR="${EXTERNAL_ADDRESS:-}" SEED_LIST="${SEEDS:-}" PEER_LIST="${PERSISTENT_PEERS:-}" \
    perl -0pi -e '
      s/^external_address = .*/"external_address = \"" . $ENV{EXT_ADDR} . "\""/me;
      s/^seeds = .*/"seeds = \"" . $ENV{SEED_LIST} . "\""/me;
      s/^persistent_peers = .*/"persistent_peers = \"" . $ENV{PEER_LIST} . "\""/me;
    ' "$cfg"
  perl -0pi -e 's/^pex = .*/pex = '"${PEX_ENABLED:-true}"'/m' "$cfg"
  perl -0pi -e 's/^addr_book_strict = .*/addr_book_strict = false/m' "$cfg"
  perl -0pi -e 's/^indexer = .*/indexer = "kv"/m' "$cfg"
  perl -0pi -e 's/^prometheus = .*/prometheus = true/m' "$cfg"
  perl -0pi -e 's/^prometheus_listen_addr = .*/prometheus_listen_addr = ":'"$PROMETHEUS_PORT"'"/m' "$cfg"
  perl -0pi -e 's/^pprof_laddr = .*/pprof_laddr = "localhost:'"$PPROF_PORT"'"/m' "$cfg"

  # --- app.toml ------------------------------------------------------------
  perl -0pi -e 's/^minimum-gas-prices = .*/minimum-gas-prices = "'"$MIN_GAS_PRICES"'"/m' "$app"
  perl -0pi -e 's/^pruning = .*/pruning = "'"$PRUNING"'"/m' "$app"
  perl -0pi -e 's/^pruning-keep-recent = .*/pruning-keep-recent = "'"$PRUNING_KEEP_RECENT"'"/m' "$app"
  perl -0pi -e 's/^pruning-keep-every = .*/pruning-keep-every = "'"$PRUNING_KEEP_EVERY"'"/m' "$app"
  perl -0pi -e 's/^pruning-interval = .*/pruning-interval = "'"$PRUNING_INTERVAL"'"/m' "$app"
  perl -0pi -e 's/^snapshot-interval = .*/snapshot-interval = '"$SNAPSHOT_INTERVAL"'/m' "$app"
  perl -0pi -e 's/^snapshot-keep-recent = .*/snapshot-keep-recent = '"$SNAPSHOT_KEEP_RECENT"'/m' "$app"

  # Public REST/gRPC. Keep the bind address local in rehearsal.
  perl -0pi -e 's/(\[api\]\n)(?:[^\[]*?)enable = false/${1}enable = true/s' "$app"
  perl -0pi -e 's/^address = "tcp:\/\/localhost:1317"/address = "tcp:\/\/'"$bind"':'"$REST_PORT"'"/m' "$app"
  perl -0pi -e 's/^enabled-unsafe-cors = false/enabled-unsafe-cors = true/m' "$app"
  perl -0pi -e 's/^address = "localhost:9090"/address = "'"$bind"':'"$GRPC_PORT"'"/m' "$app"
}

wait_for_rpc() {
  local port="$1" timeout="${2:-30}"
  local deadline=$((SECONDS + timeout))
  while [ "$SECONDS" -lt "$deadline" ]; do
    if curl -sf --max-time 1 "http://127.0.0.1:$port/status" >/dev/null 2>&1; then
      return 0
    fi
    sleep 0.5
  done
  return 1
}

# Wait for a node to produce blocks. Usage: wait_for_blocks <rpc_port> <height> [timeout]
wait_for_blocks() {
  local port="$1" target="${2:-1}" timeout="${3:-60}"
  local deadline=$((SECONDS + timeout))
  local height=0
  while [ "$SECONDS" -lt "$deadline" ]; do
    height="$(curl -sf --max-time 2 "http://127.0.0.1:$port/status" 2>/dev/null \
      | jq -r '.result.sync_info.latest_block_height // "0"' 2>/dev/null || echo 0)"
    if [ "${height:-0}" -ge "$target" ] 2>/dev/null; then
      return 0
    fi
    sleep 1
  done
  return 1
}
