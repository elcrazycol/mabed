#!/usr/bin/env bash
# Turn a synced, funded full node into a validator.
#
# Usage: create-validator.sh <moniker> [home]
#   STAKE=100000000000umbd create-validator.sh bob /var/lib/mabed
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=lib.sh
source "$SCRIPT_DIR/lib.sh"

MONIKER="${1:-}"
HOME_DIR="${2:-${MABED_HOME:-/var/lib/mabed}}"
[ -n "$MONIKER" ] || die "usage: $0 <moniker> [home]"

require_bin
require_cmd jq
require_cmd curl

STAKE="${STAKE:-$GENTX_STAKE}"
NODE="${NODE:-tcp://127.0.0.1:26657}"
RPC_HTTP="${NODE/tcp:/http:}"
REST="${REST:-http://127.0.0.1:1317}"
KEY="validator"

if ! "$BIN" keys show "$KEY" -a --keyring-backend "$KEYRING" --home "$HOME_DIR" >/dev/null 2>&1; then
  log "creating validator key"
  "$BIN" keys add "$KEY" --keyring-backend "$KEYRING" --home "$HOME_DIR" \
    --output json >"$HOME_DIR/validator-key.json"
  chmod 600 "$HOME_DIR/validator-key.json"
  jq -r '.mnemonic' "$HOME_DIR/validator-key.json" >"$HOME_DIR/mnemonic.txt"
  chmod 600 "$HOME_DIR/mnemonic.txt"
  warn "mnemonic saved to $HOME_DIR/mnemonic.txt"
fi

ACCOUNT="$("$BIN" keys show "$KEY" -a --keyring-backend "$KEYRING" --home "$HOME_DIR")"

if ! curl -sf --max-time 3 "$RPC_HTTP/status" | jq -e '.result.sync_info.catching_up == false' >/dev/null; then
  die "node is not synced yet; wait for catching_up=false"
fi

BALANCE="$(curl -sf "$REST/cosmos/bank/v1beta1/balances/$ACCOUNT" \
  | jq -r --arg d "$DENOM" '.balances[] | select(.denom == $d) | .amount // "0"')"
[ -n "$BALANCE" ] || BALANCE=0
log "account $ACCOUNT has $BALANCE$DENOM"

NEED="${STAKE%"$DENOM"}"
if [ "$BALANCE" -lt "$NEED" ] 2>/dev/null; then
  die "not enough funds: need $STAKE, have $BALANCE$DENOM. Use the faucet first."
fi

PUBKEY="$("$BIN" comet show-validator --home "$HOME_DIR")"

log "submitting create-validator for $MONIKER with $STAKE"
"$BIN" tx staking create-validator \
  --amount "$STAKE" \
  --pubkey "$PUBKEY" \
  --moniker "$MONIKER" \
  --chain-id "$CHAIN_ID" \
  --commission-rate 0.10 \
  --commission-max-rate 0.20 \
  --commission-max-change-rate 0.01 \
  --min-self-delegation 1 \
  --from "$KEY" \
  --keyring-backend "$KEYRING" \
  --home "$HOME_DIR" \
  --node "$NODE" \
  --gas auto --gas-adjustment 1.4 \
  --fees 5000"$DENOM" \
  --yes

cat <<EOF

Validator transaction submitted.
  check: $BIN query staking validator \$("$BIN" keys show "$KEY" --bech val -a --keyring-backend "$KEYRING" --home "$HOME_DIR") --node "$NODE"
EOF
