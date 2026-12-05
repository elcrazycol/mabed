#!/usr/bin/env bash
# App namespace end-to-end:
#   create app -> link token and collection -> counters -> freeze -> blocked -> unfreeze.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
BIN="${BIN:-$ROOT/chain/build/mabed}"
MABED_HOME="${MABED_HOME:-$ROOT/.devnet/node0}"
CHAIN_ID="${CHAIN_ID:-mabed-devnet-1}"
KEYRING="${KEYRING:-test}"
BASE="${BASE:-umbd}"

log() { printf '\033[36m[app]\033[0m %s\n' "$*"; }
fail() { printf '\033[31m[app] %s\033[0m\n' "$*" >&2; exit 1; }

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

ALICE="$(addr alice)"
[ -n "$ALICE" ] || fail "alice is missing; run make dev first"
ensure_key bob
BOB="$(addr bob)"

SUFFIX="$(date +%s)"
SLUG="coffee-$SUFFIX"

log "creating app $SLUG"
CODE="$(wait_code "$BIN" tx apps create-app "$SLUG" \
  --name "Coffee App" --description "Loyalty and payments for a coffee chain" \
  --from alice "${txflags[@]}")"
[ "$CODE" = "0" ] || fail "create-app failed: $CODE"

APP_ID="app/$ALICE/$SLUG"
log "app $APP_ID"
"$BIN" query apps app "$APP_ID" --home "$MABED_HOME" --output json 2>/dev/null \
  | grep '^{' | jq -c '.app | {status, denom_count, class_count}'

log "creating a token inside the app"
CODE="$(wait_code "$BIN" tx tokenfactory create-denom "beans$SUFFIX" \
  --name "Beans" --symbol BEAN --decimals 6 --app-id "$APP_ID" \
  --from alice "${txflags[@]}")"
[ "$CODE" = "0" ] || fail "create-denom failed: $CODE"

log "creating a collection inside the app"
CODE="$(wait_code "$BIN" tx nftfactory create-class "passes$SUFFIX" \
  --name "Coffee Passes" --symbol PASS --app-id "$APP_ID" \
  --from alice "${txflags[@]}")"
[ "$CODE" = "0" ] || fail "create-class failed: $CODE"

log "app counters after two assets:"
"$BIN" query apps app "$APP_ID" --home "$MABED_HOME" --output json 2>/dev/null \
  | grep '^{' | jq -c '.app | {denom_count, class_count}'

log "freezing the app (operator)"
CODE="$(wait_code "$BIN" tx apps set-status "$APP_ID" frozen --from sdk-dev "${txflags[@]}")"
[ "$CODE" = "0" ] || fail "freeze failed: $CODE"

log "token creation inside a frozen app must fail with 1605"
CODE="$(wait_code "$BIN" tx tokenfactory create-denom "beans2$SUFFIX" \
  --name "Beans 2" --symbol BEAN --decimals 6 --app-id "$APP_ID" \
  --from alice "${txflags[@]}")"
[ "$CODE" = "1605" ] || fail "frozen app returned $CODE, expected 1605"
log "frozen app rejected with 1605"

log "unfreezing the app"
CODE="$(wait_code "$BIN" tx apps set-status "$APP_ID" active --from sdk-dev "${txflags[@]}")"
[ "$CODE" = "0" ] || fail "unfreeze failed: $CODE"

log "token creation after unfreeze"
CODE="$(wait_code "$BIN" tx tokenfactory create-denom "beans2$SUFFIX" \
  --name "Beans 2" --symbol BEAN --decimals 6 --app-id "$APP_ID" \
  --from alice "${txflags[@]}")"
[ "$CODE" = "0" ] || fail "create-denom after unfreeze failed: $CODE"

log "final app:"
"$BIN" query apps app "$APP_ID" --home "$MABED_HOME" --output json 2>/dev/null \
  | grep '^{' | jq -c '.app | {status, denom_count, class_count}'

log "apps by owner:"
"$BIN" query apps apps-by-owner "$ALICE" --home "$MABED_HOME" --output json 2>/dev/null \
  | grep '^{' | jq -c '[.apps[] | {app_id, status}]'

log "OK"
