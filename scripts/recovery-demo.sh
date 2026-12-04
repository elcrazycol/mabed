#!/usr/bin/env bash
# End-to-end proof of the v1 account model:
#   create account -> set guardians -> collect guardian signatures ->
#   initiate recovery -> execute after timelock -> sign with the new key.
#
# Requires a running devnet (make dev) and the devnet home created by it.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
BIN="${BIN:-$ROOT/chain/build/mabed}"
MABED_HOME="${MABED_HOME:-$ROOT/.devnet/node0}"
CHAIN_ID="${CHAIN_ID:-mabed-devnet-1}"
KEYRING="${KEYRING:-test}"
DENOM="${DENOM:-umbd}"
FEES="1000$DENOM"
TIMELOCK="${TIMELOCK:-2}"
RID="${RID:-00112233445566778899aabbccddeeff}"

log() { printf '\033[36m[recovery]\033[0m %s\n' "$*"; }
fail() { printf '\033[31m[recovery] %s\033[0m\n' "$*" >&2; exit 1; }

addr() { "$BIN" keys show "$1" -a --keyring-backend "$KEYRING" --home "$MABED_HOME" 2>/dev/null; }

# pubhex prints a key's compressed public key as hex.
pubhex() {
  "$BIN" keys show "$1" --keyring-backend "$KEYRING" --home "$MABED_HOME" --output json 2>/dev/null \
    | grep '^{' | jq -r '.pubkey' | jq -r '.key' | base64 -d | xxd -p -c 200
}

ensure_key() {
  local name="$1"
  if ! "$BIN" keys show "$name" -a --keyring-backend "$KEYRING" --home "$MABED_HOME" >/dev/null 2>&1; then
    "$BIN" keys add "$name" --keyring-backend "$KEYRING" --home "$MABED_HOME" >/dev/null 2>&1
  fi
}

# send runs a tx command with -y --output json and fails on a non-zero code.
send() {
  local out
  out="$("$@" -y --output json 2>/dev/null | grep '^{' | tail -1)"
  [ -n "$out" ] || fail "no response from node"
  local code
  code="$(jq -r '.code // 0' <<<"$out")"
  if [ "$code" != "0" ]; then
    jq . <<<"$out"
    fail "transaction rejected"
  fi
  jq -r '.txhash' <<<"$out"
}

txflags=(
  --chain-id "$CHAIN_ID"
  --keyring-backend "$KEYRING"
  --home "$MABED_HOME"
  --fees "$FEES"
  --gas 300000
)

ensure_key bob
ensure_key carol
ensure_key newalice
ensure_key device
ensure_key sdk-dev

ALICE="$(addr alice)"
[ -n "$ALICE" ] || fail "alice is missing; run make dev first"
BOB_PK="$(pubhex bob)"
CAROL_PK="$(pubhex carol)"
NEW_PK="$(pubhex newalice)"
DEVICE_PK="$(pubhex device)"

log "alice account: $ALICE"

if ! "$BIN" query accounts account "$ALICE" --home "$MABED_HOME" --output json >/dev/null 2>&1; then
  log "creating alice account"
  send "$BIN" tx accounts create-account --from alice "${txflags[@]}"
  sleep 2
fi

log "setting guardians (bob, carol; 2-of-2; timelock ${TIMELOCK}s)"
send "$BIN" tx accounts set-guardians \
  --guardian "$BOB_PK" --guardian "$CAROL_PK" \
  --threshold 2 --timelock "$TIMELOCK" \
  --from alice "${txflags[@]}"
sleep 2

log "collecting guardian approvals off-chain"
APP1="$("$BIN" tx accounts recovery-signature "$ALICE" "$NEW_PK" "$RID" \
  --from bob --keyring-backend "$KEYRING" --home "$MABED_HOME" --chain-id "$CHAIN_ID" 2>/dev/null | grep ':' | tail -1)"
APP2="$("$BIN" tx accounts recovery-signature "$ALICE" "$NEW_PK" "$RID" \
  --from carol --keyring-backend "$KEYRING" --home "$MABED_HOME" --chain-id "$CHAIN_ID" 2>/dev/null | grep ':' | tail -1)"
[ -n "$APP1" ] && [ -n "$APP2" ] || fail "failed to collect approvals"

log "initiating recovery (relayed by sdk-dev)"
send "$BIN" tx accounts initiate-recovery "$ALICE" "$NEW_PK" "$RID" \
  --approval "$APP1" --approval "$APP2" \
  --from sdk-dev "${txflags[@]}"
sleep 2

log "pending recovery:"
"$BIN" query accounts pending-recovery "$ALICE" --home "$MABED_HOME" --output json 2>/dev/null \
  | grep '^{' | jq -c '{execute_after, approvals: (.request.approvals|length)}'

log "waiting for timelock"
sleep $((TIMELOCK + 2))

log "executing recovery"
send "$BIN" tx accounts execute-recovery "$ALICE" --from sdk-dev "${txflags[@]}"
sleep 2

ACTIVE_B64="$("$BIN" query accounts account "$ALICE" --home "$MABED_HOME" --output json 2>/dev/null \
  | grep '^{' | jq -r '.account.keys[] | select(.role=="KEY_ROLE_ACTIVE") | .pubkey')"
EXPECTED_B64="$(printf '%s' "$NEW_PK" | xxd -r -p | base64)"
[ "$ACTIVE_B64" = "$EXPECTED_B64" ] || fail "active key was not rotated"

log "active key rotated to newalice"

log "old key must be rejected"
if "$BIN" tx accounts add-key "$DEVICE_PK" readonly --from alice --account "$ALICE" "${txflags[@]}" \
    -y --output json 2>/dev/null | grep '^{' | jq -e '.code != 0' >/dev/null; then
  log "old key correctly rejected"
else
  fail "old key was still able to sign"
fi

log "new key must be accepted for the same account address"
send "$BIN" tx accounts add-key "$DEVICE_PK" readonly --from newalice --account "$ALICE" "${txflags[@]}"
sleep 2

log "final account keys:"
"$BIN" query accounts account "$ALICE" --home "$MABED_HOME" --output json 2>/dev/null \
  | grep '^{' | jq -c '.account.keys[] | {role, pubkey}'

log "OK"
