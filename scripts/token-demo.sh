#!/usr/bin/env bash
# Token factory end-to-end: create -> mint -> transfer -> freeze -> burn.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
BIN="${BIN:-$ROOT/chain/build/mabed}"
MABED_HOME="${MABED_HOME:-$ROOT/.devnet/node0}"
CHAIN_ID="${CHAIN_ID:-mabed-devnet-1}"
KEYRING="${KEYRING:-test}"
BASE="${BASE:-umbd}"

log() { printf '\033[36m[token]\033[0m %s\n' "$*"; }
fail() { printf '\033[31m[token] %s\033[0m\n' "$*" >&2; exit 1; }

addr() { "$BIN" keys show "$1" -a --keyring-backend "$KEYRING" --home "$MABED_HOME" 2>/dev/null; }

ensure_key() {
  local name="$1"
  if ! "$BIN" keys show "$name" -a --keyring-backend "$KEYRING" --home "$MABED_HOME" >/dev/null 2>&1; then
    "$BIN" keys add "$name" --keyring-backend "$KEYRING" --home "$MABED_HOME" >/dev/null 2>&1
  fi
}

txflags=(
  --chain-id "$CHAIN_ID"
  --keyring-backend "$KEYRING"
  --home "$MABED_HOME"
  --gas 400000
  --fees 2000"$BASE"
)

broadcast() {
  "$@" -y --output json 2>/dev/null | grep '^{' | tail -1
}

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

ensure_key bob
ensure_key carol

ALICE="$(addr alice)"
[ -n "$ALICE" ] || fail "alice is missing; run make dev first"
BOB="$(addr bob)"
CAROL="$(addr carol)"

# Fund bob so he can pay fees; the token itself is minted below.
CODE="$(wait_code "$BIN" tx bank send alice "$BOB" 100000"$BASE" --from alice "${txflags[@]}")"
[ "$CODE" = "0" ] || fail "funding bob failed: $CODE"
sleep 1

SUBDENOM="coffee$(date +%s)"
log "creating token $SUBDENOM"
CODE="$(wait_code "$BIN" tx tokenfactory create-denom "$SUBDENOM" \
  --name "Coffee Coin" --symbol COFFEE --decimals 6 \
  --description "Beans, on chain" --uri "https://example.com/coffee" \
  --from alice "${txflags[@]}")"
[ "$CODE" = "0" ] || fail "create-denom failed: $CODE"

DENOM="factory/$ALICE/$SUBDENOM"
log "denom $DENOM"
"$BIN" query tokenfactory denom "$DENOM" --home "$MABED_HOME" --output json 2>/dev/null \
  | grep '^{' | jq -c '.denom | {symbol, decimals, admin}'

log "minting 1,000,000 to bob"
CODE="$(wait_code "$BIN" tx tokenfactory mint "$DENOM" 1000000"$DENOM" "$BOB" \
  --from alice "${txflags[@]}")"
[ "$CODE" = "0" ] || fail "mint failed: $CODE"

log "bob sends 1500 to carol"
CODE="$(wait_code "$BIN" tx bank send "$BOB" "$CAROL" 1500"$DENOM" \
  --from bob "${txflags[@]}")"
[ "$CODE" = "0" ] || fail "transfer failed: $CODE"

log "freezing bob for this token"
CODE="$(wait_code "$BIN" tx tokenfactory freeze "$DENOM" "$BOB" true \
  --from alice "${txflags[@]}")"
[ "$CODE" = "0" ] || fail "freeze failed: $CODE"

log "frozen bob must not be able to send"
CODE="$(wait_code "$BIN" tx bank send "$BOB" "$CAROL" 1"$DENOM" \
  --from bob "${txflags[@]}")"
[ "$CODE" = "1406" ] || fail "frozen send returned $CODE, expected 1406"
log "frozen transfer rejected with 1406"

log "unfreezing bob"
CODE="$(wait_code "$BIN" tx tokenfactory freeze "$DENOM" "$BOB" false \
  --from alice "${txflags[@]}")"
[ "$CODE" = "0" ] || fail "unfreeze failed: $CODE"

log "burning 500 from bob"
CODE="$(wait_code "$BIN" tx tokenfactory burn "$DENOM" 500"$DENOM" "$BOB" \
  --from alice "${txflags[@]}")"
[ "$CODE" = "0" ] || fail "burn failed: $CODE"

log "balances:"
for who in "$BOB" "$CAROL"; do
  "$BIN" query bank balances "$who" --home "$MABED_HOME" --output json 2>/dev/null \
    | jq -c --arg who "$who" '{who: $who, balances}'
done

log "OK"
