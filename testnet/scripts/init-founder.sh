#!/usr/bin/env bash
# Prepare a founding validator: init the home, create the validator key, fund it
# in a local genesis and produce a gentx. Run this on the founder's own machine
# and hand the resulting founder.json + gentx.json to the genesis coordinator.
#
# Usage: init-founder.sh <moniker> [home]
#   MNEMONIC="..." init-founder.sh anna   # recover an existing key
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=lib.sh
source "$SCRIPT_DIR/lib.sh"

MONIKER="${1:-}"
HOME_DIR="${2:-}"
[ -n "$MONIKER" ] || die "usage: $0 <moniker> [home]"

require_bin
require_cmd jq
HOME_DIR="${HOME_DIR:-$TESTNET_DIR/founders/$MONIKER}"

if [ -f "$HOME_DIR/config/genesis.json" ]; then
  die "$HOME_DIR already initialised; remove it or pick another home"
fi

log "initialising $MONIKER in $HOME_DIR"
mkdir -p "$HOME_DIR"
cd "$HOME_DIR"
"$BIN" init "$MONIKER" --chain-id "$CHAIN_ID" --home "$HOME_DIR" >/dev/null
patch_denom "$HOME_DIR/config/genesis.json"

if [ -n "${MNEMONIC:-}" ]; then
  printf '%s\n' "$MNEMONIC" | "$BIN" keys add validator --recover \
    --keyring-backend "$KEYRING" --home "$HOME_DIR" >/dev/null 2>&1
else
  "$BIN" keys add validator --keyring-backend "$KEYRING" --home "$HOME_DIR" \
    --output json >"$HOME_DIR/validator-key.json"
  chmod 600 "$HOME_DIR/validator-key.json"
  jq -r '.mnemonic' "$HOME_DIR/validator-key.json" >"$HOME_DIR/mnemonic.txt"
  chmod 600 "$HOME_DIR/mnemonic.txt"
  warn "write down the mnemonic in $HOME_DIR/mnemonic.txt and keep it offline"
fi

ACCOUNT="$("$BIN" keys show validator -a --keyring-backend "$KEYRING" --home "$HOME_DIR")"
VALOPER="$("$BIN" keys show validator --bech val -a --keyring-backend "$KEYRING" --home "$HOME_DIR")"

log "funding $ACCOUNT with $FOUNDER_BALANCE"
"$BIN" genesis add-genesis-account "$ACCOUNT" "$FOUNDER_BALANCE" \
  --keyring-backend "$KEYRING" --home "$HOME_DIR" >/dev/null

log "creating gentx for $GENTX_STAKE"
if ! "$BIN" genesis gentx validator "$GENTX_STAKE" \
    --chain-id "$CHAIN_ID" --keyring-backend "$KEYRING" --home "$HOME_DIR" \
    >/dev/null 2>"$HOME_DIR/gentx.log"; then
  cat "$HOME_DIR/gentx.log" >&2
  die "gentx failed"
fi

GENTX="$(ls "$HOME_DIR"/config/gentx/gentx-*.json 2>/dev/null | head -1)"
[ -n "$GENTX" ] || die "gentx was not created"
cp "$GENTX" "$HOME_DIR/gentx.json"

NODE_ID="$(node_id "$HOME_DIR")"
jq -n \
  --arg moniker "$MONIKER" \
  --arg account "$ACCOUNT" \
  --arg valoper "$VALOPER" \
  --arg node_id "$NODE_ID" \
  --arg gentx "$(cd "$(dirname "$HOME_DIR/gentx.json")" && pwd)/gentx.json" \
  --arg gentx_sha256 "$(sha256sum "$HOME_DIR/gentx.json" 2>/dev/null | cut -d' ' -f1 || shasum -a 256 "$HOME_DIR/gentx.json" | cut -d' ' -f1)" \
  --arg amount "$GENTX_STAKE" \
  --arg balance "$FOUNDER_BALANCE" \
  '{
    moniker: $moniker,
    account: $account,
    valoper: $valoper,
    node_id: $node_id,
    gentx: $gentx,
    gentx_sha256: $gentx_sha256,
    amount: $amount,
    balance: $balance
  }' >"$HOME_DIR/founder.json"

cat <<EOF

Founder ready: $MONIKER
  account:  $ACCOUNT
  valoper:  $VALOPER
  node id:  $NODE_ID
  gentx:    $HOME_DIR/gentx.json
  manifest: $HOME_DIR/founder.json

Send founder.json and gentx.json to the genesis coordinator. Keep
priv_validator_key.json, node_key.json and mnemonic.txt on this machine.
EOF
