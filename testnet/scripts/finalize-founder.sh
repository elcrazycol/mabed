#!/usr/bin/env bash
# Finish a founding validator after the genesis has been published: replace the
# local genesis, apply the public config, install and start the service.
#
# Usage: finalize-founder.sh <moniker>
#   GENESIS_URL=https://host/genesis.json finalize-founder.sh anna
#   GENESIS_FILE=/root/genesis.json GENESIS_SHA256=<hash> finalize-founder.sh anna
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=lib.sh
source "$SCRIPT_DIR/lib.sh"

MONIKER="${1:-}"
[ -n "$MONIKER" ] || die "usage: $0 <moniker>   (env: GENESIS_URL or GENESIS_FILE)"

[ "$(id -u)" -eq 0 ] || die "run as root"
command -v systemctl >/dev/null 2>&1 || die "systemd is required"

HOME_DIR="${MABED_HOME:-/var/lib/mabed}"
INSTALL_DIR="/opt/mabed/testnet"
BIN_PATH="/usr/local/bin/mabed"

[ -f "$HOME_DIR/founder.json" ] || die "$HOME_DIR is not a founder home"
[ -x "$BIN_PATH" ] || die "binary not installed at $BIN_PATH"

TMP=""
if [ -n "${GENESIS_FILE:-}" ]; then
  GENESIS_SRC="$GENESIS_FILE"
elif [ -n "${GENESIS_URL:-}" ]; then
  TMP="$(mktemp)"
  log "downloading genesis from $GENESIS_URL"
  curl -fsSL "$GENESIS_URL" -o "$TMP"
  GENESIS_SRC="$TMP"
else
  die "set GENESIS_URL or GENESIS_FILE"
fi

if [ -n "${GENESIS_SHA256:-}" ]; then
  ACTUAL="$(sha256_file "$GENESIS_SRC")"
  [ "$ACTUAL" = "$GENESIS_SHA256" ] || die "genesis checksum mismatch: expected $GENESIS_SHA256, got $ACTUAL"
  log "genesis checksum verified"
fi

as_mabed() {
  runuser -u mabed -- env \
    HOME="$HOME_DIR" \
    BIN="$BIN_PATH" \
    KEYRING="${KEYRING:-test}" \
    "$@"
}

log "stopping the service before replacing the genesis"
systemctl stop mabed 2>/dev/null || true

# /root is not readable by the mabed user, so stage the genesis in its home.
install -m 0644 -o mabed -g mabed "$GENESIS_SRC" "$HOME_DIR/genesis.json"
cd /
as_mabed env GENESIS_FILE="$HOME_DIR/genesis.json" BIND_ADDR=0.0.0.0 \
  bash "$INSTALL_DIR/scripts/join-node.sh" "$MONIKER" "$HOME_DIR"

install -m 0644 "$TESTNET_DIR/systemd/mabed.service" /etc/systemd/system/mabed.service
systemctl daemon-reload
systemctl enable mabed >/dev/null
systemctl restart mabed

if wait_for_blocks 26657 1 60; then
  log "node is producing blocks: $(curl -sf http://127.0.0.1:26657/status | jq -r '.result.sync_info.latest_block_height')"
else
  warn "node is running but has not produced a block yet; check journalctl -u mabed -f"
fi

cat <<EOF

Founding validator is live.

  node id: $(node_id "$HOME_DIR")
  logs:    journalctl -u mabed -f

Open 26656/tcp to other validators. Update testnet/params.env with this
node id as SEEDS once the address is public.
EOF
