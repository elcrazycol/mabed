# Indexer and webhooks

`mabed-indexer` is a sidecar that follows the chain over CometBFT JSON-RPC,
writes history and payment state to Postgres, serves a REST/WebSocket API and
delivers signed webhooks.

```
CometBFT RPC ──> mabed-indexer ──> Postgres
                      │
                      ├── REST  :8088/v1/*
                      ├── WS    :8088/v1/ws
                      └── hooks ──> your HTTPS endpoint
```

## Run locally

```bash
# terminal 1
make dev

# terminal 2 — starts Postgres in Docker, then the indexer
make indexer

# terminal 3 — signed webhook + WebSocket demo
make webhook-demo
```

The demo registers `http://127.0.0.1:8787/hook`, sends a payment and verifies
the HMAC signature of the delivered event.

Everything in one compose, including the node and faucet:

```bash
make dev-docker     # node :26657, REST :1317, faucet :8090, indexer :8088
make dev-down
```

## Configuration

| Variable | Default | Meaning |
|---|---|---|
| `DATABASE_URL` | `postgres://mabed:mabed@127.0.0.1:5433/mabed?sslmode=disable` | Postgres |
| `MABED_RPC` | `http://127.0.0.1:26657` | CometBFT RPC |
| `MABED_INDEXER_ADDR` | `127.0.0.1:8088` | HTTP listen address |
| `MABED_INDEXER_START_HEIGHT` | `1` | First height; `0` means current head |
| `MABED_INDEXER_POLL_MS` | `500` | Poll interval when caught up |
| `MABED_WEBHOOK_MAX_ATTEMPTS` | `8` | Delivery attempt budget |

Starting at height 1 seeds balances from the genesis endpoint. Starting above
height 1 without a snapshot produces partial balances; it is meant for
throwaway experiments only.

## REST API

```bash
curl localhost:8088/v1/status
curl 'localhost:8088/v1/payments?address=mbd1...&limit=10'
curl 'localhost:8088/v1/payments?type=payment.intent.paid&app_id=app%2Fmbd1...%2Fcoffee'
curl 'localhost:8088/v1/transfers?address=mbd1...'
curl 'localhost:8088/v1/balances/mbd1...'
curl 'localhost:8088/v1/intents?address=mbd1...&status=PAID'
curl 'localhost:8088/v1/intents/pi_...'
curl 'localhost:8088/v1/escrows?address=mbd1...'
curl 'localhost:8088/v1/mandates?address=mbd1...'
curl 'localhost:8088/v1/mandates/mn_.../charges'
curl 'localhost:8088/v1/events?type=transfer&limit=5'
```

Webhooks:

```bash
curl -X POST localhost:8088/v1/webhooks \
  -H 'Content-Type: application/json' \
  -d '{
    "url": "https://example.com/mabed",
    "events": ["payment.*"],
    "app_id": "",
    "secret": "whsec_at_least_16_chars"
  }'

curl localhost:8088/v1/webhooks
curl 'localhost:8088/v1/webhooks/whe_.../deliveries'
curl -X POST localhost:8088/v1/webhooks/whe_.../test
curl -X DELETE localhost:8088/v1/webhooks/whe_...
```

The secret is returned only once, when the endpoint is created. Generate it
client-side or let the indexer generate one. `events` accepts exact names,
`payment.*` prefixes and `*`.

## Webhook payload and signature

```json
{
  "id": "evt_fbe3ce6eb6473f7723e0817f176836a8",
  "type": "payment.transfer",
  "height": 2420,
  "tx_hash": "5021539C...",
  "block_time": "2026-12-05T01:28:32Z",
  "data": {
    "sender": "mbd1...",
    "recipient": "mbd1...",
    "amount": "123umbd",
    "memo": "webhook test",
    "order_id": "hook-42",
    "app_id": ""
  }
}
```

Headers:

| Header | Meaning |
|---|---|
| `X-Mabed-Event` | Event type, e.g. `payment.transfer` |
| `X-Mabed-Event-Id` | Stable event id; use it for deduplication |
| `X-Mabed-Delivery` | Delivery attempt id |
| `X-Mabed-Timestamp` | Unix seconds used in the signature |
| `X-Mabed-Signature` | `sha256=HMAC_SHA256(secret, "<timestamp>.<body>")` |
| `Idempotency-Key` | Same as `X-Mabed-Event-Id` |

Verify in Node:

```ts
const expected =
  "sha256=" +
  createHmac("sha256", secret)
    .update(`${timestamp}.`)
    .update(body)
    .digest("hex");
// timing-safe compare with the X-Mabed-Signature header
```

Delivery is **at-least-once**. The worker retries 2s, 4s, 8s, 16s, 32s, 64s,
128s, then gives up after `MABED_WEBHOOK_MAX_ATTEMPTS`. Delivery status and the
last response are visible in `/v1/webhooks/{id}/deliveries`.

## Event types

| Type | When |
|---|---|
| `payment.transfer` | A `MsgTransfer` was executed |
| `payment.intent.created` | Merchant created an invoice |
| `payment.intent.paid` | Customer paid the invoice |
| `payment.intent.settled` | Merchant released the money |
| `payment.intent.refunded` | Merchant refunded the payer |
| `payment.intent.cancelled` | Merchant cancelled an unpaid invoice |
| `payment.intent.expired` | Deadline passed without payment |
| `payment.escrow.funded` | Escrow funded |
| `payment.escrow.released` | Payer released the hold |
| `payment.escrow.refunded` | Payee (or payer after expiry) refunded |
| `payment.escrow.expired` | TTL passed; funds returned automatically |
| `payment.mandate.created` | Subscription mandate created |
| `payment.mandate.charged` | Payee charged the mandate |
| `payment.mandate.revoked` | Owner revoked the mandate |
| `payment.mandate.expired` | Mandate reached its expiry |

## WebSocket

```ts
const indexer = connectIndexer("http://127.0.0.1:8088");
const stop = indexer.subscribe(
  { types: ["payment.*"], address: "mbd1..." },
  (event) => console.log(event.type, event.data),
);
```

The client reconnects automatically. Filters are sent as
`{"types":["payment.*"],"address":"mbd1..."}`; an empty `types` means all
payment events.

## SDK

```ts
import { connectIndexer } from "@mabed/sdk";

const indexer = connectIndexer();
await indexer.payments({ address: "mbd1..." });
await indexer.intents({ app_id: "app/mbd1.../coffee", status: "PAID" });
await indexer.createWebhook({ url: "https://example.com/hook", events: ["payment.*"] });
```

## Faucet

```bash
make faucet
curl -X POST localhost:8090/faucet \
  -H 'Content-Type: application/json' \
  -d '{"address":"mbd1..."}'
```

`mabed faucet serve` signs a bank send with the `--from` key from the node
keyring. In-memory cooldowns apply per address and per IP; restarting the
faucet resets them. This is a devnet tool, not a public service.

## Limits

- No API authentication or rate limiting on the indexer.
- Webhook secrets are plaintext in Postgres.
- Balances rely on genesis seeding when starting at height 1.
- Payment object projections are updated from events; a malformed event is
  visible in `events` but may be skipped by a projection.
- The indexer is a single process; multiple instances would duplicate webhook
  attempts. Use one instance per database in v0.1.
