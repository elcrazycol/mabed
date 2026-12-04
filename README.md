# Mabed

**A chain for money inside apps.** Native human accounts (no seed phrases), fees in any
asset, tokens and NFTs without writing contracts, and an SDK that ships with indexing and
webhooks.

Mabed is not trying to be a general-purpose smart-contract L1. It is a small, honest,
permissioned chain with a first-class account and asset model, built so that a developer
with a side project can accept payments in an afternoon and a first-time user never has to
learn what "gas" means.

- **Status:** pre-alpha. Phase 0 complete. Phase 1 complete: protocol accounts,
  key rotation and recovery, payments with order-id idempotency, fee allowlist
  and cap, sponsored gas, TypeScript SDK and a checkout example. Phase 2 in
  progress: token factory, NFT factory and app namespaces are live.
- **Stack:** Cosmos SDK + CometBFT, no general VM in v1.
- **License:** Apache-2.0 (`LICENSE` file to be added before the first public release).

## Layout

```
chain/           Cosmos SDK application (binary: mabed)
proto/           Protobuf definitions for mabed modules
spikes/passkey/  De-risking spike: on-chain WebAuthn/P-256 verification
sdk-ts/          TypeScript SDK, generated from proto
wallet/          PWA wallet (no seed phrase)
dashboard/       Developer dashboard (tokens, NFTs, apps, webhooks)
devnet/          Local multi-node devnet assets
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
make payments-demo   # memo, order-id idempotency, fee cap (CLI)
make recovery-demo   # create account, guardians, recovery, key rotation
```

The developer dashboard:

```bash
make dev             # terminal 1
make dashboard       # terminal 2 → http://127.0.0.1:5173
```

Use the "тестовый ключ девнета" button to connect with the funded dev key.

`make dev` creates two funded dev keys: `alice` (validator) and `sdk-dev`
(the public Cosmos test mnemonic used by the SDK examples). See
`sdk-ts/.env.example`.

```bash
make status          # block height
make stop            # stop the node
make reset           # wipe devnet state
make test            # Go tests, including the passkey spike
```

## Documents

- [`docs/PLAN.md`](docs/PLAN.md) — phased plan, scope, estimates (Russian).
- [`docs/adr/`](docs/adr/) — architecture decision records.
- [`docs/protocol/params.md`](docs/protocol/params.md) — network and protocol parameters.

## Principles

1. **Thin vertical slice through every layer** beats a wide layer that never ships.
2. **Native operations instead of a VM.** New scenarios are parameters, not contracts.
3. **Honest centralization.** 3–5 known validators, stated openly in the docs.
4. **One repo, one `make dev`.** Everything runs locally in a minute.
