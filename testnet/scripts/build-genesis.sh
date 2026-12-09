#!/usr/bin/env bash
# Build the public genesis from founding validators' gentxs.
#
# Usage: build-genesis.sh <out-dir> <founder.json>...
#   GENESIS_TIME="2026-12-10T12:00:00Z" build-genesis.sh genesis founders/*.json
#
# founder.json is produced by init-founder.sh. The coordinator only needs
# founder.json and gentx.json from each founder, never their private keys.
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=lib.sh
source "$SCRIPT_DIR/lib.sh"

OUT="${1:-}"
shift || true
[ -n "$OUT" ] || die "usage: $0 <out-dir> <founder.json>..."
[ "$#" -gt 0 ] || die "at least one founder.json is required"

require_bin
require_cmd jq

BUILD="$OUT/.build"
GENESIS="$BUILD/config/genesis.json"

rm -rf "$BUILD"
mkdir -p "$OUT" "$BUILD"
log "initialising coordinator home"
"$BIN" init genesis-coordinator --chain-id "$CHAIN_ID" --home "$BUILD" >/dev/null
mkdir -p "$BUILD/config/gentx"
patch_denom "$GENESIS"

for manifest in "$@"; do
  [ -f "$manifest" ] || die "manifest not found: $manifest"
  account="$(jq -r '.account' "$manifest")"
  balance="$(jq -r '.balance' "$manifest")"
  moniker="$(jq -r '.moniker' "$manifest")"
  [ -n "$account" ] && [ "$account" != "null" ] || die "no account in $manifest"
  log "adding $moniker ($account)"
  "$BIN" genesis add-genesis-account "$account" "$balance" --home "$BUILD" >/dev/null

  gentx="$(jq -r '.gentx' "$manifest")"
  [ -f "$gentx" ] || die "gentx not found for $moniker: $gentx"
  cp "$gentx" "$BUILD/config/gentx/gentx-$moniker.json"
done

if [ -n "${FAUCET_ADDR:-}" ]; then
  log "adding faucet account $FAUCET_ADDR"
  "$BIN" genesis add-genesis-account "$FAUCET_ADDR" "${FAUCET_BALANCE:-1000000000000umbd}" \
    --home "$BUILD" >/dev/null
fi

if [ -n "${OPERATOR_ADDR:-}" ]; then
  if ! jq -e --arg a "$OPERATOR_ADDR" \
      '[.app_state.auth.accounts[]?.address] | index($a)' "$GENESIS" >/dev/null; then
    warn "operator $OPERATOR_ADDR is not a founder; adding it with 1$DENOM"
    "$BIN" genesis add-genesis-account "$OPERATOR_ADDR" "1$DENOM" --home "$BUILD" >/dev/null
  fi
fi

log "collecting gentxs"
if ! "$BIN" genesis collect-gentxs --home "$BUILD" >/dev/null 2>"$BUILD/collect-gentxs.log"; then
  cat "$BUILD/collect-gentxs.log" >&2
  die "collect-gentxs failed"
fi

log "applying public testnet parameters"
jq \
  --arg app "mabed" \
  --arg max_bytes "$BLOCK_MAX_BYTES" \
  --arg max_gas "$BLOCK_MAX_GAS" \
  --arg operator "${OPERATOR_ADDR:-}" \
  --arg name_fee "$NAME_REGISTRATION_FEE" \
  '.app_name = $app
   | .consensus.params.block.max_bytes = $max_bytes
   | .consensus.params.block.max_gas = $max_gas
   | .app_state.fees.params.operator = $operator
   | .app_state.apps.params.operator = $operator
   | .app_state.names.params.registration_fee_umbd = $name_fee' \
  "$GENESIS" >"$GENESIS.tmp"
mv "$GENESIS.tmp" "$GENESIS"

if [ -n "${GENESIS_TIME:-}" ]; then
  log "setting genesis time to $GENESIS_TIME"
  jq --arg t "$GENESIS_TIME" '.genesis_time = $t' "$GENESIS" >"$GENESIS.tmp"
  mv "$GENESIS.tmp" "$GENESIS"
fi

log "validating genesis"
"$BIN" genesis validate "$GENESIS" >/dev/null

cp "$GENESIS" "$OUT/genesis.json"
sha256_file "$OUT/genesis.json" >"$OUT/genesis.sha256"

jq -r '.app_state.genutil.gen_txs[] | "  " + .body.memo' "$OUT/genesis.json" \
  | sed 's/^  @//' >"$OUT/validators.txt" || true

cat >"$OUT/genesis.env" <<EOF
CHAIN_ID=$CHAIN_ID
DENOM=$DENOM
DISPLAY_DENOM=$DISPLAY_DENOM
MIN_GAS_PRICES=$MIN_GAS_PRICES
GENESIS_SHA256=$(cat "$OUT/genesis.sha256")
EOF

cat <<EOF

Genesis ready
  file:    $OUT/genesis.json
  sha256:  $(cat "$OUT/genesis.sha256")
  chain:   $CHAIN_ID
  genesis: $(jq -r '.genesis_time' "$OUT/genesis.json")
  gentxs:  $(jq '.app_state.genutil.gen_txs | length' "$OUT/genesis.json")

Publish genesis.json and genesis.sha256. Every node must verify the checksum
before joining; a mismatch means a different network.
EOF
