#!/usr/bin/env bash
# Initialise a full node that joins the public testnet.
#
# Usage: join-node.sh <moniker> [home]
#   BIN=/usr/local/bin/mabed join-node.sh anna /var/lib/mabed
#
# The genesis is taken from GENESIS_FILE, then testnet/genesis/genesis.json,
# then downloaded from GENESIS_URL. Its sha256 is verified when available.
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

GENESIS_SRC="${GENESIS_FILE:-$TESTNET_DIR/genesis/genesis.json}"
CHECKSUM_SRC="${GENESIS_SHA256_FILE:-$TESTNET_DIR/genesis/genesis.sha256}"
TMP_GENESIS=""

if [ ! -f "$GENESIS_SRC" ] && [ -n "${GENESIS_URL:-}" ]; then
  TMP_GENESIS="$(mktemp)"
  log "downloading genesis from $GENESIS_URL"
  curl -fsSL "$GENESIS_URL" -o "$TMP_GENESIS"
  GENESIS_SRC="$TMP_GENESIS"
fi
[ -f "$GENESIS_SRC" ] || die "genesis not found; set GENESIS_FILE or GENESIS_URL"

EXPECTED="${GENESIS_SHA256:-}"
if [ -z "$EXPECTED" ] && [ -f "$CHECKSUM_SRC" ]; then
  EXPECTED="$(cut -d' ' -f1 <"$CHECKSUM_SRC")"
fi
if [ -n "$EXPECTED" ]; then
  ACTUAL="$(sha256_file "$GENESIS_SRC")"
  [ "$EXPECTED" = "$ACTUAL" ] || die "genesis checksum mismatch: expected $EXPECTED, got $ACTUAL"
  log "genesis checksum verified"
fi

if [ ! -f "$HOME_DIR/config/config.toml" ]; then
  log "initialising $MONIKER in $HOME_DIR"
  mkdir -p "$HOME_DIR"
  "$BIN" init "$MONIKER" --chain-id "$CHAIN_ID" --home "$HOME_DIR" >/dev/null
else
  log "reusing existing home $HOME_DIR"
fi

cp "$GENESIS_SRC" "$HOME_DIR/config/genesis.json"
patch_public_config "$HOME_DIR" "${BIND_ADDR:-0.0.0.0}"

NODE_ID="$(node_id "$HOME_DIR")"
log "node id: $NODE_ID"
log "configured $CHAIN_ID; start with: $BIN start --home $HOME_DIR"

if [ -n "${SEEDS:-}" ] || [ -n "${PERSISTENT_PEERS:-}" ]; then
  log "seeds: ${SEEDS:-none}"
  log "persistent peers: ${PERSISTENT_PEERS:-none}"
else
  warn "SEEDS and PERSISTENT_PEERS are empty; set them in testnet/params.env"
fi
