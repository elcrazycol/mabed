#!/usr/bin/env bash
# Mabed local devnet: single validator, fast blocks, REST enabled.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
BIN="${BIN:-$ROOT/chain/build/mabed}"
MABED_HOME="${MABED_HOME:-$ROOT/.devnet/node0}"
CHAIN_ID="${CHAIN_ID:-mabed-devnet-1}"
DENOM="${DENOM:-umbd}"
KEY="${KEY:-alice}"
KEYRING="${KEYRING:-test}"
# Standard Cosmos test mnemonic: public, valueless, devnet only. Matches sdk-ts/.env.example.
SDK_DEV_MNEMONIC="${SDK_DEV_MNEMONIC:-alcohol woman abuse must during monitor noble actual mixed trade anger aisle}"
# Second demo key: the customer in the payment-flow example.
SDK_CUSTOMER_MNEMONIC="${SDK_CUSTOMER_MNEMONIC:-test test test test test test test test test test test junk}"

log() { printf '\033[36m[devnet]\033[0m %s\n' "$*" >&2; }
die() { printf '\033[31m[devnet] %s\033[0m\n' "$*" >&2; exit 1; }

need_bin() {
  [ -x "$BIN" ] || die "binary not found: $BIN (run: make build)"
}

patch_genesis() {
  local genesis="$MABED_HOME/config/genesis.json"
  local tmp="$genesis.tmp"
  jq --arg d "$DENOM" '
    walk(if type == "object" and .denom? == "stake" then .denom = $d else . end)
    | .app_state.staking.params.bond_denom = $d
    | .app_state.mint.params.mint_denom = $d
    | .app_state.accounts.params.min_timelock_seconds = "0"
  ' "$genesis" >"$tmp"
  mv "$tmp" "$genesis"
}

patch_config() {
  # Fast blocks and a reachable REST API for the devnet.
  perl -0pi -e 's/^timeout_commit = .*/timeout_commit = "1s"/m' "$MABED_HOME/config/config.toml"
  perl -0pi -e 's/^minimum-gas-prices = .*/minimum-gas-prices = "0.003333$DENOM"/m' "$MABED_HOME/config/app.toml"
  # The dashboard runs in a browser and talks to RPC directly.
  perl -0pi -e 's/^cors_allowed_origins = .*/cors_allowed_origins = ["*"]/m' "$MABED_HOME/config/config.toml"
  perl -0pi -e 's/(\[api\]\n)(?:[^\[]*?)enable = false/${1}enable = true/s' "$MABED_HOME/config/app.toml"

  # In Docker the node must listen on all interfaces, not loopback.
  if [ "${MABED_BIND_ALL:-0}" = "1" ]; then
    perl -0pi -e 's/^laddr = "tcp:\/\/127\.0\.0\.1:26657"/laddr = "tcp:\/\/0.0.0.0:26657"/m' "$MABED_HOME/config/config.toml"
    perl -0pi -e 's/^address = "tcp:\/\/localhost:1317"/address = "tcp:\/\/0.0.0.0:1317"/m' "$MABED_HOME/config/app.toml"
    perl -0pi -e 's/^address = "localhost:9090"/address = "0.0.0.0:9090"/m' "$MABED_HOME/config/app.toml"
    perl -0pi -e 's/^enabled-unsafe-cors = false/enabled-unsafe-cors = true/m' "$MABED_HOME/config/app.toml"
  fi
}

ensure_key() {
  local name="$1" mnemonic="${2:-}"
  if ! "$BIN" keys show "$name" -a --keyring-backend "$KEYRING" --home "$MABED_HOME" >/dev/null 2>&1; then
    if [ -n "$mnemonic" ]; then
      printf '%s\n' "$mnemonic" | "$BIN" keys add "$name" --recover \
        --keyring-backend "$KEYRING" --home "$MABED_HOME" >/dev/null 2>&1
    else
      log "creating dev key '$name'"
      "$BIN" keys add "$name" --keyring-backend "$KEYRING" --home "$MABED_HOME" >/dev/null
    fi
  fi
  "$BIN" keys show "$name" -a --keyring-backend "$KEYRING" --home "$MABED_HOME"
}

fund_account() {
  local addr="$1" amount="$2"
  if ! jq -e --arg a "$addr" '[.app_state.auth.accounts[]?.address] | index($a)' \
      "$MABED_HOME/config/genesis.json" >/dev/null; then
    log "funding $addr"
    "$BIN" genesis add-genesis-account "$addr" "$amount" \
      --keyring-backend "$KEYRING" --home "$MABED_HOME" >/dev/null
  fi
}

cmd_init() {
  need_bin
  if [ ! -f "$MABED_HOME/config/genesis.json" ]; then
    log "initialising $CHAIN_ID in $MABED_HOME"
    "$BIN" init devnet --chain-id "$CHAIN_ID" --home "$MABED_HOME" >/dev/null
  fi

  patch_genesis
  patch_config

  local addr sdk_addr customer_addr
  addr="$(ensure_key "$KEY")"
  sdk_addr="$(ensure_key sdk-dev "$SDK_DEV_MNEMONIC")"
  customer_addr="$(ensure_key demo-customer "$SDK_CUSTOMER_MNEMONIC")"

  # sdk-dev is the dashboard key, so the operator flows (app freezes and
  # fee-token reviews) are demoable without governance.
  local genesis="$MABED_HOME/config/genesis.json"
  jq --arg op "$sdk_addr" '
    .app_state.apps.params.operator = $op
    | .app_state.fees.params.operator = $op
  ' "$genesis" >"$genesis.tmp"
  mv "$genesis.tmp" "$genesis"

  fund_account "$addr" "1000000000000$DENOM"
  fund_account "$sdk_addr" "500000000$DENOM"
  fund_account "$customer_addr" "100000000$DENOM"

  if ! compgen -G "$MABED_HOME/config/gentx/gentx-*.json" >/dev/null; then
    log "creating genesis transaction"
    "$BIN" genesis gentx "$KEY" "1000000000$DENOM" \
      --chain-id "$CHAIN_ID" --keyring-backend "$KEYRING" --home "$MABED_HOME" >/dev/null
    "$BIN" genesis collect-gentxs --home "$MABED_HOME" >/dev/null
  fi

  log "ready: $addr (sdk dev key: $sdk_addr)"
}

cmd_start() {
  need_bin
  [ -f "$MABED_HOME/config/genesis.json" ] || die "devnet not initialised (run: make init)"
  exec "$BIN" start --home "$MABED_HOME" \
    --minimum-gas-prices "0.003333$DENOM" --api.enable
}

cmd_stop() {
  pkill -f "mabed start.*$MABED_HOME" 2>/dev/null && log "stopped" || log "not running"
}

cmd_status() {
  curl -s --max-time 3 "http://127.0.0.1:26657/status" | jq -r '.result.sync_info | "height=\(.latest_block_height) catching_up=\(.catching_up)"'
}

cmd_reset() {
  cmd_stop || true
  rm -rf "$ROOT/.devnet"
  log "removed $ROOT/.devnet"
}

case "${1:-}" in
  init)   cmd_init ;;
  start)  cmd_start ;;
  stop)   cmd_stop ;;
  status) cmd_status ;;
  reset)  cmd_reset ;;
  *)      die "usage: $0 {init|start|stop|status|reset}" ;;
esac
