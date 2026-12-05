# ADR-010: A small JSON-RPC indexer, not a second chain client

- Status: accepted
- Date: 2026-12-05

## Context

The SDK promise needs more than a node RPC can give cheaply: payment history,
object state (`intent`, `escrow`, `mandate`), balances, live events and
webhooks. Querying the node for every screen would be slow, would hit public
RPC limits, and cannot deliver "a webhook when a payment happens".

The obvious options are:

- a full Cosmos SDK indexer framework (more dependencies, its own schema and
  query language, more moving parts than the product needs);
- an off-chain database fed by a chain event stream (Kafka/NATS) (another
  service to run for a devnet);
- a small sidecar that polls CometBFT, stores events in Postgres and serves the
  shapes the SDK and dashboard actually use.

Mabed has instant finality and a single writer (the validator set), so the
indexer does not need reorg handling in v0.1.

## Decision

1. **A separate Go module** in `indexer/`, built as `mabed-indexer`. It talks to
   CometBFT over the stable JSON-RPC endpoints (`status`, `block`,
   `block_results`, `genesis`) instead of importing the chain module. The
   sidecar can be released independently and a node upgrade does not rebuild
   it.
2. **Postgres is the store.** Tables cover blocks, transactions, raw events,
   transfers, payment events, intents, escrows, mandates, charges, balances and
   webhooks. State is a projection of events; the block height is the cursor.
3. **Balances are derived from events**, not from a separate ledger. Genesis
   bank balances are loaded once from the Comet `genesis` endpoint so replaying
   height 1 does not start every account at zero. Every `coin_spent` and
   `coin_received` event is applied as a signed delta.
4. **Payment objects are projections.** `mabed.payments.v1.*` events update the
   `intents`, `escrows`, `mandates` and `mandate_charges` tables. The raw event
   is kept as well, so a new projection can be added later without replaying
   the chain.
5. **Webhooks are first-class.** An endpoint has a URL, event filters, an
   optional `app_id` and a secret. Matching payment events create a delivery
   row in the same database transaction as the block. A worker sends them with
   HMAC-SHA256, retries with backoff, and records every attempt. Delivery is
   at-least-once; the event id is the idempotency key.
6. **WebSocket for live UI.** The same payment event payload is fanned out over
   `/v1/ws` with `types` and `address` filters. Webhooks are for servers,
   WebSocket is for dashboards.
7. **No auth in v0.1.** The indexer and faucet are dev tools, bound to localhost
   by default. A public deployment needs API keys and secret encryption before
   it leaves a trusted machine.
8. **The faucet lives in the node binary.** `mabed faucet serve` signs bank
   sends with a normal devnet keyring and applies an in-memory per-address and
   per-IP cooldown. It needs no extra service image and can share the node's
   keyring volume in Compose.

## Consequences

Positive:

- One binary and one database give history, balances, webhooks and live events.
- The indexer is testable without a chain: event parsing, HMAC and SQL are
  separate layers.
- Webhook retries are durable: a restart does not lose pending deliveries.
- The SDK gets the `connectIndexer` client, so the "subscribe to a payment"
  story is a few lines of TypeScript.

Negative:

- The indexer is a second source of truth. A bug in event projection is a bug
  in the API; raw events and a replayable height cursor are the escape hatch.
- Genesis seeding is only correct when starting at height 1. Starting above
  height 1 needs a balance snapshot, which is not implemented yet.
- PostgreSQL and the sidecar are extra processes. `make dev-docker` exists so a
  developer does not have to assemble them by hand.
- Webhook secrets are stored in plaintext in the dev database. A production
  deployment must encrypt them at rest and rotate them.
- At-least-once means duplicates are possible. Receivers must deduplicate by
  `X-Mabed-Event-Id` or `Idempotency-Key`.

## Alternatives considered

- **Query the node directly from the SDK/dashboard.** No history, no webhooks,
  no stable pagination.
- **Cosmos SDK indexer frameworks.** Useful at larger scale, but a large
  dependency and configuration surface for four payment objects.
- **Kafka or NATS between node and indexer.** More operational pieces than a
  devnet needs; Postgres already provides durable delivery rows.
- **A separate faucet microservice.** More images and key management for a
  service that is just "sign and send a bank transfer".

## References

- `indexer/` — sidecar, schema, API, webhook worker.
- `docs/indexer.md` — API, signature and event reference.
- `sdk-ts/src/indexer.ts` — typed client.
- `sdk-ts/examples/webhooks.ts` — signed webhook + WebSocket demo.
- `devnet/docker-compose.yml` — node + faucet + indexer + Postgres.
