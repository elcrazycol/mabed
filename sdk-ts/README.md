# mabed-sdk

> Published as `mabed-sdk@0.1.0`. The package will move to `@mabedd/sdk` once
> the scoped npm account is available. The API is unchanged; only the import name
> changes.

Typed TypeScript client for the Mabed chain. It registers the chain's custom
messages on top of [CosmJS](https://github.com/cosmos/cosmjs), so you can keep
using `SigningStargateClient` and the wallet primitives you already know.

The SDK covers accounts and `@names`, payments with idempotent order ids,
instant intents, escrow, subscription mandates, tokens, NFTs, apps, recovery,
and signed indexer webhooks.

- Node 18+, Bun, Deno, browsers and edge runtimes (ESM).
- Amount helpers for the chain's six-decimal assets.
- Webhook signature verification via WebCrypto.
- Wallet deep-link builders for payments and subscriptions.

## Install

```bash
pnpm add mabed-sdk
```

### CosmJS and `@scure/base`

CosmJS 0.39 calls `bech32.decode(..., Infinity)`, which `@scure/base` 2.4
rejects. Pin the last compatible release in your app until CosmJS fixes the
call:

```json
{
  "pnpm": { "overrides": { "@scure/base": "2.0.0" } },
  "overrides": { "@scure/base": "2.0.0" }
}
```

## Quick start

```ts
import { connectMabed, transfer, waitForTx } from "mabed-sdk";

const ctx = await connectMabed({
  rpc: "http://127.0.0.1:26657",
  mnemonic: process.env.MABED_MNEMONIC!,
});

// `orderId` is an idempotency key: the same sender cannot pay it twice.
const result = await transfer(ctx, {
  to: "mbd1...",
  amount: "8900000", // 8.9 MBD in base units
  memo: "order 42",
  orderId: "order-42",
});
if (result.code !== 0) throw new Error(result.rawLog);

await waitForTx(ctx.client, result.transactionHash);
ctx.client.disconnect();
```

`connectMabed` accepts `rpc`, `mnemonic` (or a custom `signer`), and an optional
`signingAddress`. The last one lets a rotated recovery key keep signing as the
stable account address.

## Amounts

The chain uses integer base units (`umbd`, six decimals).

```ts
import { formatUnits, parseUnits } from "mabed-sdk";

formatUnits("8900000"); // "8.9"
parseUnits("8.9"); // "8900000"
```

## Fees and gas

Transactions estimate gas by simulating themselves. The SDK adds a 35% buffer
plus 5000 gas, converts the limit at the node's gas price and returns the real
fee:

```ts
import { estimateTransfer } from "mabed-sdk";

const quote = await estimateTransfer(ctx, {
  to: recipient,
  amount: "1000000",
});
quote.gasUsed;   // gas reported by the simulation
quote.gasLimit;  // buffered limit used for the transaction
quote.feeAmount; // fee in base units of quote.feeDenom
```

`connectMabed` enables automatic fees by default. Every wrapper simulates its
own message and falls back to a predictable fee if simulation is unavailable.
The gas price comes from `ctx.gasPrice` when set, otherwise from
`DEFAULT_GAS_PRICE_UMBD` (`0.003333` per gas). `loadMinGasPrice(queries)` reads
the node's configured price when the node exposes it.

### Fee assets

`umbd` always pays fees. A chain can allow more assets through `x/fees`;
`loadFeeParams(queries)` returns the allowlist and prices. Pass an asset to
`connectMabed` or call `setFeeAsset`:

```ts
setFeeAsset(ctx, { denom: "uCOFFEE", priceUmbd: "0.5", decimals: 6 });
```

The estimate is rounded up in the chosen asset, and the fee is capped by the
chain's `max_fee_umbd` policy. Sponsored fees stay in the grant's denom.

### Sponsorship

A sponsor can pay fees through `x/feegrant`:

```ts
import {
  connectMabedQueries,
  grantFeeAllowance,
  loadFeeGrants,
  setFeeGranter,
  usableFeeGrant,
  defaultFee,
} from "mabed-sdk";

const grants = await loadFeeGrants(queries, customerAddress);
const grant = usableFeeGrant(grants, defaultFee().amount[0].amount);
if (grant) setFeeGranter(ctx, grant.granter); // the sponsor pays the fee

// A sponsor can create an allowance:
await grantFeeAllowance(sponsorCtx, {
  grantee: customerAddress,
  spendLimit: "100000",
  expiresAt: Math.floor(Date.now() / 1000) + 30 * 24 * 3600,
});
```

Passing `feeGranter` to `connectMabed` applies the grant to every transaction
from that context. If the allowance has expired or run out, the broadcast is
retried once with the signer's own balance and the granter is cleared from the
context. The fee amount is unchanged; only the payer changes.

## Payments

### Instant checkout

A merchant creates an intent signed by its own key; the customer pays it from
the wallet. Instant intents release funds to the payee in the same block.

```ts
import { buildIntentUri, createIntent } from "mabed-sdk";

const { intentId, response } = await createIntent(merchant, {
  amount: parseUnits("12.90"),
  orderId: `shop-${order.id}`,
  memo: `Order ${order.number}`,
  metadata: JSON.stringify({ items: order.items.length }),
  instant: true,
  ttlSeconds: 15 * 60,
});
if (response.code !== 0) throw new Error(response.rawLog);

// Put this in a QR code or a button.
const link = buildIntentUri(intentId); // mbd:pay?intent=pi_...
```

### Held intents and escrow

Drop `instant: true` to hold funds in the module until the payee settles or
refunds. Escrow is payer-funded and released by the payer:

```ts
import { createEscrow, releaseEscrow, refundEscrow } from "mabed-sdk";

const { escrowId } = await createEscrow(customer, {
  payee: merchant.address,
  amount: parseUnits("50"),
  orderId: "rent-2026-12",
});

await releaseEscrow(customer, escrowId);
// or, from the payee side:
await refundEscrow(merchant, escrowId, "cancelled");
```

### Reading state

Queries do not need a key:

```ts
import { connectMabedQueries } from "mabed-sdk";

const queries = await connectMabedQueries(rpc);
const { intent } = await queries.payments.Intent({ intentId });
console.log(intent?.status, intent?.amount);

queries.disconnect();
```

## Subscriptions

A mandate lets a payee pull funds up to a limit per period. Only the owner can
create or revoke it; only the payee can charge it. Charges are idempotent by
`orderId`.

```ts
import { createMandate, chargeMandate, revokeMandate } from "mabed-sdk";

const { mandateId } = await createMandate(customer, {
  payee: merchant.address,
  limitPerPeriod: parseUnits("39"),
  periodSeconds: 30 * 24 * 60 * 60,
  orderId: "club-anna",
  memo: "BITE Club",
});

// Later, on the merchant side:
await chargeMandate(merchant, {
  mandateId,
  amount: parseUnits("39"),
  orderId: `club-${mandateId}-2026-12`,
});

// The customer can stop it at any time:
await revokeMandate(customer, mandateId);
```

Hand the subscription to the wallet with a link:

```ts
import { buildSubscribeUri } from "mabed-sdk";

buildSubscribeUri({
  payee: merchant.address,
  limitPerPeriod: "39",
  orderId: "club-anna",
  memo: "BITE Club",
});
// mbd:subscribe?payee=...&limit=39&period=2592000&order=club-anna
```

## Webhooks

The indexer can sign and deliver payment events to an HTTP endpoint, with
retries, delivery logs and a test endpoint. Register one with the indexer
client:

```ts
import { connectIndexer } from "mabed-sdk";

const indexer = connectIndexer("http://127.0.0.1:8088");
const { webhook, secret } = await indexer.createWebhook({
  url: "https://shop.example/api/webhooks/mabed",
  events: ["payment.intent.paid", "payment.mandate.charged"],
});
console.log(webhook.id, secret);
```

Verify the raw body before parsing it:

```ts
import {
  parseWebhookEvent,
  verifyWebhookSignature,
} from "mabed-sdk";

export async function POST(request: Request) {
  const body = await request.text();
  const valid = await verifyWebhookSignature({
    secret: process.env.MABED_WEBHOOK_SECRET!,
    timestamp: request.headers.get("x-mabed-timestamp") ?? "",
    signature: request.headers.get("x-mabed-signature") ?? "",
    body,
  });
  if (!valid) return new Response("bad signature", { status: 400 });

  const event = parseWebhookEvent(body);
  if (event.type === "payment.intent.paid") {
    await markOrderPaid(event.data.order_id, event.data.amount);
  }
  return new Response("ok");
}
```

Relevant headers: `X-Mabed-Event`, `X-Mabed-Event-Id`, `X-Mabed-Delivery`,
`X-Mabed-Timestamp`, `X-Mabed-Signature` (`sha256=` HMAC over
`<timestamp>.<raw body>`). Reply `2xx` quickly; the indexer retries failures.

Events: `payment.intent.*`, `payment.escrow.*`, `payment.mandate.*` and
`payment.transfer`. See `WEBHOOK_EVENT_TYPES` for the exact list.

## Accounts, names and recovery

```ts
import {
  addressToBytes,
  claimName,
  createAccount,
  resolveName,
  setGuardians,
} from "mabed-sdk";

await createAccount(ctx); // idempotent; code 1101 means it already exists
await claimName(ctx, "anna");
const anna = await resolveName(queries, "anna");

await setGuardians(ctx, {
  keys: ["mbd1...", "mbd1...", "mbd1..."].map(addressToBytes),
  threshold: 2,
  timelockSeconds: 172800,
});
```

Recovery is a two-step flow: guardians sign
`RecoverySignBytes(account, newPubkey, recoveryId)`, the request is initiated,
then executed after the timelock. Helpers: `signRecoveryApproval`,
`verifyRecoveryApproval`, `initiateRecovery`, `executeRecovery`,
`cancelRecovery`.

## Tokens, NFTs and apps

```ts
import {
  createApp,
  createNftCollection,
  createToken,
  mintNft,
  mintToken,
} from "mabed-sdk";

const { denom } = await createToken(ctx, {
  subdenom: "coffee",
  name: "Coffee Coin",
  symbol: "COFFEE",
  decimals: 6,
});
await mintToken(ctx, { denom, amount: "1000000", recipient: ctx.address });

const { classId } = await createNftCollection(ctx, {
  subdenom: "passes",
  name: "Mabed Passes",
  symbol: "PASS",
  uri: "ipfs://...",
});
await mintNft(ctx, {
  classId,
  nftId: "1",
  recipient: ctx.address,
  uri: "ipfs://...",
});

const { appId } = await createApp(ctx, {
  slug: "bite",
  name: "BITE",
  description: "Food court",
});
```

## Local development

```bash
pnpm install
pnpm typecheck
pnpm test
pnpm build
pnpm gen   # regenerate src/gen from ../proto (protoc required)
```

Examples run against a local devnet and indexer:

```bash
make dev        # terminal 1
make indexer    # terminal 2
cd sdk-ts && pnpm payment-flow
cd sdk-ts && pnpm webhook-demo
```

## License

MIT
