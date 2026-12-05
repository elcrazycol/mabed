# @mabed/sdk

Typed TypeScript client for Mabed. It registers the chain's custom messages on
top of CosmJS, so you can keep using `SigningStargateClient`.

## Quick start

```bash
pnpm install
pnpm gen        # regenerate src/gen from ../proto (protoc required)
```

```ts
import { connectMabed, createAccount, transfer } from "@mabed/sdk";

const ctx = await connectMabed({
  rpc: "http://127.0.0.1:26657",
  mnemonic: "your twelve words",
});

// Signup: creates the protocol account for this key. Idempotent from the
// caller's point of view: a second call returns code 1101 ("already exists").
const signup = await createAccount(ctx);
if (signup.code !== 0 && signup.code !== 1101) {
  throw new Error(signup.rawLog);
}

// Pay with an order id. The same id cannot be used twice by the same sender.
const payment = await transfer(ctx, {
  to: "mbd1...",
  amount: "2500",
  memo: "flat white",
  orderId: "order-42",
});
console.log(payment.code, payment.transactionHash);
```

## Token factory

```ts
import { connectMabed, createToken, mintToken, freezeToken } from "@mabed/sdk";

const ctx = await connectMabed({ rpc, mnemonic });

const { denom } = await createToken(ctx, {
  subdenom: "coffee",
  name: "Coffee Coin",
  symbol: "COFFEE",
  decimals: 6,
});

await mintToken(ctx, { denom, amount: "1000000", recipient: ctx.address });
await freezeToken(ctx, { denom, account: "mbd1...", frozen: true });
```

## NFT factory

```ts
import { connectMabed, createNftCollection, mintNft, transferNft } from "@mabed/sdk";

const ctx = await connectMabed({ rpc, mnemonic });

const { classId } = await createNftCollection(ctx, {
  subdenom: "tickets",
  name: "Event Tickets",
  symbol: "TIX",
});

await mintNft(ctx, { classId, nftId: "ticket-1", recipient: ctx.address });
await transferNft(ctx, { classId, nftId: "ticket-1", recipient: "mbd1..." });
```

## Names

```ts
import { claimName, releaseName, resolveName, nameOf } from "@mabed/sdk";

const queries = await connectMabedQueries(rpc);

await claimName(ctx, "@anna");
const record = await resolveName(queries, "anna");
const mine = await nameOf(queries, ctx.address);
console.log(record?.name, record?.owner, mine?.name);
```

Names are on-chain (`x/names`), one per account, lowercase Latin, 3–20
characters. `@` is optional on input and is never stored.

## Indexer and webhooks

```ts
import { connectIndexer } from "@mabed/sdk";

const indexer = connectIndexer("http://127.0.0.1:8088");
await indexer.payments({ address: "mbd1..." });
const stop = indexer.subscribe(
  { types: ["payment.*"], address: "mbd1..." },
  (event) => console.log(event.type, event.data),
);
```

See `docs/indexer.md` for the REST surface, WebSocket filters and the HMAC
webhook signature.

## App namespaces

```ts
import { connectMabed, createApp, createToken } from "@mabed/sdk";

const ctx = await connectMabed({ rpc, mnemonic });

const { appId } = await createApp(ctx, {
  slug: "coffee",
  name: "Coffee App",
});

await createToken(ctx, {
  subdenom: "beans",
  name: "Beans",
  symbol: "BEAN",
  appId, // links the token to the app and its quota
});
```

## What is covered

- `connectMabed` — wallet + signing client with the Mabed registry.
- `createAccount` — protocol account creation (requires a fee or a sponsor).
- `transfer` — payment with memo and idempotent `orderId`.
- `createToken`, `mintToken`, `burnToken`, `freezeToken`, `denomFor`.
- `createNftCollection`, `mintNft`, `transferNft`, `burnNft`, `classIdFor`.
- `createApp`, `updateApp`, `setAppStatus`, `appIdFor`.
- `claimName`, `releaseName`, `resolveName`, `nameOf` — on-chain `@names`.
- `connectIndexer` — history, balances, payment objects, webhooks, `subscribe`.
- `waitForTx` — wait until a transaction is indexed.
- `addressFromMnemonic`, `pubkeyFromMnemonic`, `addressFromBytes`, `moduleAddress`.

## Not yet

- **Signing as a rotated account.** CosmJS signs with the wallet's own address,
  so the SDK covers the normal case (sender == wallet). Signing with a new key
  on behalf of an old account is supported by the chain and the CLI
  (`--from newkey --account mbd1...`), but not yet by this SDK.
- **P-256 passkey signatures.** v0.1 uses secp256k1; the passkey is a local
  unlock in the wallet. The on-chain verifier is Phase 6.

## Devnet

The examples use public, valueless keys:

```bash
make dev            # repository root, terminal 1
pnpm checkout       # signup, pay, receipt, duplicate rejected
pnpm token-demo     # create, mint, transfer, freeze, unfreeze, burn
pnpm nft-demo       # create collection, mint, transfer, burn
pnpm app-demo       # create app, link token and collection
pnpm transfer       # plain bank send through the same registry
```

## Note on `@scure/base`

`pnpm-workspace.yaml` pins `@scure/base` to `2.0.0`. CosmJS 0.39 passes
`Infinity` as a bech32 limit, which newer `@scure/base` releases reject. Remove
the pin once CosmJS fixes it.
