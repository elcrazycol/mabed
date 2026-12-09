# Mabed public testnet

This directory is the operational kit for `mabed-testnet-1`: genesis ceremony,
validator install, node join and local rehearsals. The goal of the testnet is
to let people outside the repository run a node, use the SDK and break things
before mainnet.

Everything here is testnet-only. Tokens have no value and the keys are not
protected like mainnet keys.

## Network

| Parameter | Value |
| --- | --- |
| Chain ID | `mabed-testnet-1` |
| Denom | `umbd`, displayed as `MBD` |
| Address prefix | `mbd` |
| Minimum gas price | `0.003333umbd` |
| Block time | `2s` |
| RPC / gRPC | `26657` / `9090` |
| REST | `1317` |
| P2P | `26656` |
| Prometheus | `26660` |

All values live in [`params.env`](params.env). Changing them after the genesis
is published requires a coordinated upgrade.

## Current network

The bootstrap validator is live. It is a single validator for now; more
validators join through `create-validator`.

| | |
| --- | --- |
| Moniker | `mabed-1` |
| Node ID | `4762c78799ad86661d2503fb8b27167fedec8e3f` |
| Seed | `4762c78799ad86661d2503fb8b27167fedec8e3f@87.232.123.210:26656` |
| Genesis sha256 | `310eae611322508c6a93c7b5f0cc88e1f55f28b09ee55bd1b96eda170d5f1c33` |

The published genesis is in [`genesis/`](genesis/).

## Roles

- **Coordinator** produces the final genesis from founders' gentxs. One person.
- **Founder** runs a validator that is in the genesis. Needs a gentx.
- **Joiner** runs a full node or becomes a validator after genesis via a
  `create-validator` transaction and faucet funds.

## Genesis ceremony

The coordinator never sees a founder's private keys, only `founder.json` and
`gentx.json`.

1. A founder prepares the node on its own machine:

   ```bash
   ./testnet/scripts/init-founder.sh anna /var/lib/mabed
   ```

   This creates the validator key, funds it in a local genesis, creates a
   gentx and writes `/var/lib/mabed/founder.json`.

2. The founder sends `founder.json` and `gentx.json` to the coordinator.

3. The coordinator builds the published genesis:

   ```bash
   GENESIS_TIME=2026-12-12T12:00:00Z \
     ./testnet/scripts/build-genesis.sh \
     testnet/genesis \
     founders/anna/founder.json founders/bob/founder.json ...
   ```

   `testnet/genesis/genesis.json` and `genesis.sha256` are the files to
   publish. Every node verifies the checksum; a mismatch means a different
   network.

4. Founders replace their local genesis and start:

   ```bash
   GENESIS_URL=https://<host>/genesis.json \
   GENESIS_SHA256=<sha256> \
     finalize-founder.sh anna
   ```

## Fresh VPS

Tested on Debian 12 and Ubuntu 24.04. The install script creates the `mabed`
system user, installs the binary, writes a systemd unit and starts the service.

Build a release binary on the machine that has the repository:

```bash
make release
# dist/mabed-linux-amd64, dist/mabed-linux-arm64, dist/SHA256SUMS
scp dist/mabed-linux-amd64 root@<vps>:/root/
```

### Founder

```bash
# on the VPS
FOUNDER=1 MABED_BIN_SRC=/root/mabed-linux-amd64 \
  ./testnet/scripts/install-node.sh anna
```

The service is installed but not started. Send `founder.json` and `gentx.json`
to the coordinator, then after the genesis is published:

```bash
GENESIS_URL=https://<host>/genesis.json \
  ./testnet/scripts/finalize-founder.sh anna
```

Open `26656/tcp` between validators. Keep `26657` and `1317` closed until a
reverse proxy with TLS and rate limits is in place.

### Joiner

```bash
GENESIS_URL=https://<host>/genesis.json \
SEEDS=<node-id>@<seed-host>:26656 \
  ./testnet/scripts/install-node.sh bob
```

Once the node is synced and funded from the faucet, turn it into a validator:

```bash
STAKE=100000000000umbd ./testnet/scripts/create-validator.sh bob /var/lib/mabed
```

## Local rehearsals

Two rehearsals are available. Both use the real scripts, not a mock.

```bash
# Five validators in Docker, each on its own IP. This is the full rehearsal.
COUNT=5 ./testnet/scripts/rehearse-docker.sh

# Two validators on loopback, much faster. Good for checking genesis edits.
COUNT=2 ./testnet/scripts/rehearse-local.sh
```

The Docker rehearsal is the reference: it starts five containers on a bridge
network, waits for three blocks and checks that all five validators are bonded.

Loopback with three or more nodes is not a meaningful test: CometBFT rejects
simultaneous loopback connections as duplicates. Use Docker or real hosts.

## Operations

- Logs: `journalctl -u mabed -f`
- Status: `curl -s http://127.0.0.1:26657/status | jq .result.sync_info`
- Version: `mabed version --long`
- Stop / start: `systemctl stop mabed`, `systemctl start mabed`
- Config: `/var/lib/mabed/config/config.toml` and `app.toml`
- Data and keys: `/var/lib/mabed`

Back up `config/priv_validator_key.json`, `config/node_key.json` and the
validator mnemonic. Losing the validator key means losing the validator.

## Not in this phase

Monitoring, alerting, status page and the explorer are 7.5 and 7.3. This kit
only gets a node onto the network and keeps the genesis ceremony honest.
