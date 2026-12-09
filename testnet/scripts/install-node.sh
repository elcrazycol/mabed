#!/usr/bin/env bash
# Install a Mabed testnet node on a fresh Debian/Ubuntu VPS.
#
# Founder (first validator, before genesis is published):
#   FOUNDER=1 MABED_BIN_SRC=/root/mabed-linux-amd64 install-node.sh anna
#   ... send /var/lib/mabed/founder.json and gentx.json to the coordinator,
#   ... then after the genesis is published run finalize-founder.sh.
#
# Joiner (full node or later validator):
#   GENESIS_URL=https://.../genesis.json SEEDS=<id>@<host>:26656 \
#     MABED_BIN_SRC=/root/mabed-linux-amd64 install-node.sh bob
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=lib.sh
source "$SCRIPT_DIR/lib.sh"

MONIKER="${1:-}"
[ -n "$MONIKER" ] || die "usage: $0 <moniker>   (env: FOUNDER=1, GENESIS_URL, SEEDS)"

[ "$(id -u)" -eq 0 ] || die "run as root"
command -v systemctl >/dev/null 2>&1 || die "systemd is required"
command -v runuser >/dev/null 2>&1 || die "runuser is required (util-linux)"
require_cmd jq
require_cmd curl

HOME_DIR="${MABED_HOME:-/var/lib/mabed}"
INSTALL_DIR="/opt/mabed/testnet"
BIN_PATH="/usr/local/bin/mabed"

log "creating the mabed system user"
if ! getent group mabed >/dev/null 2>&1; then
  groupadd --system mabed
fi
if ! id -u mabed >/dev/null 2>&1; then
  useradd --system --gid mabed --create-home --home-dir "$HOME_DIR" \
    --shell /usr/sbin/nologin mabed
fi
install -d -o mabed -g mabed "$HOME_DIR"

if [ -n "${MABED_BIN_SRC:-}" ]; then
  log "installing $MABED_BIN_SRC as $BIN_PATH"
  install -m 0755 "$MABED_BIN_SRC" "$BIN_PATH"
elif [ ! -x "$BIN_PATH" ]; then
  die "no binary at $BIN_PATH; set MABED_BIN_SRC=/path/to/mabed"
fi

log "installing testnet scripts into $INSTALL_DIR"
rm -rf "$INSTALL_DIR"
install -d "$INSTALL_DIR/scripts" "$INSTALL_DIR/systemd"
cp "$SCRIPT_DIR"/*.sh "$INSTALL_DIR/scripts/"
cp "$TESTNET_DIR/params.env" "$INSTALL_DIR/"
cp "$TESTNET_DIR/systemd/mabed.service" "$INSTALL_DIR/systemd/"
if [ -d "$TESTNET_DIR/genesis" ]; then
  install -d "$INSTALL_DIR/genesis"
  cp "$TESTNET_DIR/genesis/"* "$INSTALL_DIR/genesis/"
fi

as_mabed() {
  runuser -u mabed -- env \
    HOME="$HOME_DIR" \
    BIN="$BIN_PATH" \
    KEYRING="${KEYRING:-test}" \
    "$@"
}

install_service() {
  install -m 0644 "$TESTNET_DIR/systemd/mabed.service" /etc/systemd/system/mabed.service
  systemctl daemon-reload
  systemctl enable mabed >/dev/null
}

if [ "${FOUNDER:-0}" = "1" ]; then
  log "initialising the founding validator as mabed"
  cd /
  as_mabed bash "$INSTALL_DIR/scripts/init-founder.sh" "$MONIKER" "$HOME_DIR"
  install_service
  cat <<EOF

Founding validator initialised, service installed but not started.

  1. Copy these two files to the genesis coordinator:
       $HOME_DIR/founder.json
       $HOME_DIR/gentx.json
  2. After the genesis is published, run as root:
       GENESIS_URL=https://<host>/genesis.json finalize-founder.sh
  3. Keep secret and backed up:
       $HOME_DIR/mnemonic.txt
       $HOME_DIR/config/priv_validator_key.json
       $HOME_DIR/config/node_key.json
EOF
  exit 0
fi

log "joining $CHAIN_ID as a full node"
cd /
as_mabed env BIND_ADDR=0.0.0.0 \
  bash "$INSTALL_DIR/scripts/join-node.sh" "$MONIKER" "$HOME_DIR"

install_service
systemctl restart mabed
log "service started: systemctl status mabed"

cat <<EOF

Node is syncing.

  rpc:    http://127.0.0.1:26657
  rest:   http://127.0.0.1:1317
  logs:   journalctl -u mabed -f

Open p2p 26656/tcp in the firewall. Keep 26657/1317 private behind a proxy
until phase 7.5 adds rate limits and TLS.

To become a validator after the node is synced and funded:
  scripts/create-validator.sh <moniker> $HOME_DIR
EOF
