<p align="center"><img src="assets/mbd-logo.png" width="88" alt="Mabed"></p>

# Mabed

[![ci](https://github.com/elcrazycol/mabed/actions/workflows/ci.yml/badge.svg)](https://github.com/elcrazycol/mabed/actions/workflows/ci.yml)
[![license](https://img.shields.io/badge/license-Apache--2.0-blue.svg)](LICENSE)
[![testnet](https://img.shields.io/badge/testnet-live-1668ff)](https://wallet.87-232-123-210.sslip.io)

**A chain for money inside apps.** Native human accounts (no seed phrases), fees in any
asset, tokens and NFTs without writing contracts, and an SDK that ships with indexing and
webhooks.

Mabed is not trying to be a general-purpose smart-contract L1. It is a small, honest,
permissioned chain with a first-class account and asset model, built so that a developer
with a side project can accept payments in an afternoon and a first-time user never has to
learn what "gas" means.

- **Status:** pre-alpha, public testnet live. Phase 5 is complete: wallet, SDK,
  names, payments and the public testnet bootstrap. Protocol accounts, key
  rotation, fees, tokens, NFTs, app namespaces, payment intents/escrow/mandates,
  the indexer and signed webhooks are done. Phase 6 passkeys and phase 7
  hardening are next.
- **Stack:** Cosmos SDK + CometBFT, no general VM in v1.
- **License:** Apache-2.0.

## Live testnet

- Wallet: <https://wallet.87-232-123-210.sslip.io>
- RPC: <https://rpc.87-232-123-210.sslip.io>
- REST: <https://rest.87-232-123-210.sslip.io>
- Faucet: <https://faucet.87-232-123-210.sslip.io>
- Chain ID: `mabed-testnet-1`

The network currently runs one bootstrap validator. Genesis, the install scripts
and the node-join flow are in [`testnet/`](testnet/README.md).

## Repositories

- [`mabed`](https://github.com/elcrazycol/mabed) — chain, indexer, SDK, dashboard, testnet.
- [`mabed-wallet`](https://github.com/elcrazycol/mabed-wallet) — PWA wallet.
- [`mabed-shop`](https://github.com/elcrazycol/mabed-shop) — merchant checkout demo.
- [`mabed-game`](https://github.com/elcrazycol/mabed-game) — provably fair dice demo.

## Layout

```
chain/           Cosmos SDK application (binary: mabed)
indexer/         Indexer sidecar: Postgres, REST, WebSocket, webhooks
docker/          Dev images for the node and the indexer
proto/           Protobuf definitions for mabed modules
spikes/passkey/  De-risking spike: on-chain WebAuthn/P-256 verification
sdk-ts/          TypeScript SDK, generated from proto
../mabed-wallet/ PWA wallet (github.com/elcrazycol/mabed-wallet)
dashboard/       Developer dashboard (tokens, NFTs, apps, webhooks)
devnet/          Local multi-node devnet assets
testnet/         Public testnet genesis ceremony, VPS install, node join
docs/            Plan, ADRs, protocol parameters
scripts/         Devnet and proto tooling
```

## Quick start

```bash
make dev             # build mabed and run a single-node devnet (foreground)
```

In a second terminal:

```bash
make demo-transfer   # send a transfer to alice through the TypeScript SDK
make checkout-demo   # signup, pay with an order id, retry is rejected
make payment-flow    # intents, escrow and mandates end to end
make payments-demo   # memo, order-id idempotency, fee cap (CLI)
make indexer         # Postgres + indexer on :8088 (needs Docker)
make webhook-demo    # signed webhook and live WebSocket event
make faucet          # devnet faucet on :8090
make recovery-demo   # create account, guardians, recovery, key rotation

# Wallet (separate repository, sibling checkout)
cd ../mabed-wallet && pnpm install && pnpm dev   # http://localhost:5174
```

The whole dev stack in Docker (node + faucet + indexer + Postgres):

```bash
make dev-docker
make dev-down
```

The wallet lives in a **separate repository** (`../mabed-wallet`) and depends on
`mabed-sdk`. It is not part of the chain repository.

The developer dashboard:

```bash
make dev             # terminal 1
make dashboard       # terminal 2 → http://127.0.0.1:5173
```

Use the "тестовый ключ девнета" button to connect with the funded dev key.

`make dev` creates three funded dev keys: `alice` (validator), `sdk-dev` (the
public test mnemonic used by the SDK examples and the dashboard) and
`demo-customer` (the buyer in `make payment-flow`). See `sdk-ts/.env.example`.

```bash
make status          # block height
make stop            # stop the node
make reset           # wipe devnet state
make test            # Go tests, including the passkey spike
```

## Public testnet

`testnet/` contains the genesis ceremony, the systemd/VPS installer and the
join scripts for `mabed-testnet-1`. See [`testnet/README.md`](testnet/README.md).

```bash
make release                                  # linux binaries + checksums
./testnet/scripts/rehearse-docker.sh          # five validators locally
```

## Documents

- [`docs/PLAN.md`](docs/PLAN.md) — phased plan, scope, estimates (Russian).
- [`docs/adr/`](docs/adr/) — architecture decision records.
- [`docs/protocol/params.md`](docs/protocol/params.md) — network and protocol parameters.

## Wallet

The PWA wallet lives in `mabed-wallet/` as a sibling repository. It talks to the
node RPC and the indexer, keeps the signing key in an encrypted local vault and
uses a platform passkey only as a biometric unlock. Real P-256 passkey
signatures are a Phase 6 protocol change; v0.1 deliberately keeps the chain
unchanged.

## Principles

1. **Thin vertical slice through every layer** beats a wide layer that never ships.
2. **Native operations instead of a VM.** New scenarios are parameters, not contracts.
3. **Honest centralization.** 3–5 known validators, stated openly in the docs.
4. **One repository per product.** The chain and protocol live here; the
   consumer wallet lives in `../mabed-wallet`. `make dev` still brings the whole
   local network up in a minute.
