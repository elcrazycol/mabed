#!/usr/bin/env bash
# Proves the v1 payment semantics: memo, order-id idempotency, fee cap.
# Works on a fresh devnet (no account rotation needed).
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
BIN="${BIN:-$ROOT/chain/build/mabed}"
MABED_HOME="${MABED_HOME:-$ROOT/.devnet/node0}"
CHAIN_ID="${CHAIN_ID:-mabed-devnet-1}"
KEYRING="${KEYRING:-test}"
DENOM="${DENOM:-umbd}"

log() { printf '\033[36m[payments]\033[0m %s\n' "$*"; }
fail() { printf '\033[31m[payments] %s\033[0m\n' "$*" >&2; exit 1; }

addr() { "$BIN" keys show "$1" -a --keyring-backend "$KEYRING" --home "$MABED_HOME" 2>/dev/null; }

txflags=(
  --chain-id "$CHAIN_ID"
  --keyring-backend "$KEYRING"
  --home "$MABED_HOME"
  --gas 300000
)

broadcast() {
  "$@" -y --output json 2>/dev/null | grep '^{' | tail -1
}

# wait_code broadcasts, waits for inclusion and prints the DeliverTx code.
wait_code() {
  local out hash res
  out="$(broadcast "$@")"
  [ -n "$out" ] || fail "no response from node"
  hash="$(jq -r '.txhash' <<<"$out")"
  for _ in $(seq 1 40); do
    res="$("$BIN" query tx "$hash" --home "$MABED_HOME" --output json 2>/dev/null | grep '^{' | tail -1 || true)"
    if [ -n "$res" ]; then
      printf '%s' "$(jq -r '.code' <<<"$res")"
      return 0
    fi
    sleep 0.5
  done
  fail "transaction $hash was not included"
}

ALICE="$(addr alice)"
[ -n "$ALICE" ] || fail "alice is missing; run make dev first"
BOB="$(addr bob 2>/dev/null || true)"
if [ -z "$BOB" ]; then
  "$BIN" keys add bob --keyring-backend "$KEYRING" --home "$MABED_HOME" >/dev/null 2>&1
  BOB="$(addr bob)"
fi

ORDER="demo-$(date +%s)"
log "transfer with memo and order id $ORDER"
CODE="$(wait_code "$BIN" tx payments transfer "$BOB" 5000"$DENOM" \
  --memo "invoice 42" --order-id "$ORDER" --from alice --fees 1000"$DENOM" "${txflags[@]}")"
[ "$CODE" = "0" ] || fail "first transfer failed with code $CODE"

log "order index:"
"$BIN" query payments transfer-by-order "$ALICE" "$ORDER" --home "$MABED_HOME" --output json 2>/dev/null \
  | grep '^{' | jq -c '.transfer'

log "duplicate order id must fail with 1200"
CODE="$(wait_code "$BIN" tx payments transfer "$BOB" 5000"$DENOM" \
  --order-id "$ORDER" --from alice --fees 1000"$DENOM" "${txflags[@]}")"
[ "$CODE" = "1200" ] || fail "duplicate order returned code $CODE, expected 1200"
log "duplicate rejected"

log "fee above the cap must be rejected in the ante handler"
OUT="$(broadcast "$BIN" tx payments transfer "$BOB" 5000"$DENOM" \
  --order-id "${ORDER}-cap" --from alice --fees 20000"$DENOM" "${txflags[@]}")"
CODE="$(jq -r '.code // 0' <<<"$OUT")"
[ "$CODE" = "1301" ] || fail "fee cap returned code $CODE, expected 1301"
log "fee cap enforced"

log "balances:"
"$BIN" query bank balances "$BOB" --home "$MABED_HOME" --output json 2>/dev/null | jq -c '.balances'

log "OK"
