#!/usr/bin/env bash
# NFT factory end-to-end: create collection -> mint -> transfer -> burn.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
BIN="${BIN:-$ROOT/chain/build/mabed}"
MABED_HOME="${MABED_HOME:-$ROOT/.devnet/node0}"
CHAIN_ID="${CHAIN_ID:-mabed-devnet-1}"
KEYRING="${KEYRING:-test}"
BASE="${BASE:-umbd}"

log() { printf '\033[36m[nft]\033[0m %s\n' "$*"; }
fail() { printf '\033[31m[nft] %s\033[0m\n' "$*" >&2; exit 1; }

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

CODE="$(wait_code "$BIN" tx bank send alice "$BOB" 100000"$BASE" --from alice "${txflags[@]}")"
[ "$CODE" = "0" ] || fail "funding bob failed: $CODE"
sleep 1

SUBDENOM="tickets$(date +%s)"
log "creating collection $SUBDENOM"
CODE="$(wait_code "$BIN" tx nftfactory create-class "$SUBDENOM" \
  --name "Event Tickets" --symbol TIX \
  --description "Entry passes" --uri "https://example.com/collection.json" \
  --from alice "${txflags[@]}")"
[ "$CODE" = "0" ] || fail "create-class failed: $CODE"

CLASS="class/$ALICE/$SUBDENOM"
log "class $CLASS"
"$BIN" query nftfactory class "$CLASS" --home "$MABED_HOME" --output json 2>/dev/null \
  | grep '^{' | jq -c '.class | {symbol, admin}'

log "minting ticket-1 to bob"
CODE="$(wait_code "$BIN" tx nftfactory mint "$CLASS" ticket-1 "$BOB" \
  --uri "https://example.com/ticket-1.json" \
  --from alice "${txflags[@]}")"
[ "$CODE" = "0" ] || fail "mint failed: $CODE"

log "nft after mint:"
"$BIN" query nftfactory nft "$CLASS" ticket-1 --home "$MABED_HOME" --output json 2>/dev/null \
  | grep '^{' | jq -c '.nft | {nft_id, owner}'

log "bob transfers to carol"
CODE="$(wait_code "$BIN" tx nftfactory transfer "$CLASS" ticket-1 "$CAROL" \
  --from bob "${txflags[@]}")"
[ "$CODE" = "0" ] || fail "transfer failed: $CODE"

log "bob must no longer be able to transfer"
CODE="$(wait_code "$BIN" tx nftfactory transfer "$CLASS" ticket-1 "$BOB" \
  --from bob "${txflags[@]}")"
[ "$CODE" = "1504" ] || fail "non-owner transfer returned $CODE, expected 1504"
log "non-owner transfer rejected with 1504"

log "carol owns:"
"$BIN" query nftfactory owned "$CLASS" "$CAROL" --home "$MABED_HOME" --output json 2>/dev/null \
  | grep '^{' | jq -c '.nfts[] | {nft_id, owner}'

log "admin burns ticket-1"
CODE="$(wait_code "$BIN" tx nftfactory burn "$CLASS" ticket-1 --from alice "${txflags[@]}")"
[ "$CODE" = "0" ] || fail "burn failed: $CODE"

log "nft count after burn:"
"$BIN" query nftfactory nfts "$CLASS" --home "$MABED_HOME" --output json 2>/dev/null \
  | grep '^{' | jq -c '.nfts | length'

log "OK"
