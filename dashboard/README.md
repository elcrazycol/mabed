# Mabed developer dashboard

Vite + React + TypeScript. A client-side dashboard for the Mabed chain: connect a
devnet key, create app namespaces and see the tokens and NFT collections linked to
each app.

## Run

```bash
# repository root, terminal 1
make dev

# terminal 2
make dashboard
```

Open <http://127.0.0.1:5173> and press **«Использовать тестовый ключ девнета»**.
The key is the public `sdk-dev` key created by the devnet script.

## What works

- Connect with a mnemonic (kept in `sessionStorage`, never sent anywhere).
- List app namespaces owned by the connected key.
- Create an app (name, slug, description) with a fee paid from the wallet.
- App detail: status, quotas, linked tokens and NFT collections.
- Create a token from the app screen (name, symbol, decimals, denom).
- Create an NFT collection and mint NFTs into it.
- Token detail: total supply, mint, burn, freeze and unfreeze accounts.
- Fee allowlist: token admin proposes a price, operator approves it, then the
  token can pay gas.
- Operator console: fee proposals, history, app freeze/unfreeze.
- Global tabs: all tokens and collections created by the connected key, with
  supply and a "gas" badge when a token is accepted for fees.
- Collection detail: NFT list with owners, mint, transfer and burn.
- Payments tab: the merchant back office and integration sandbox for intents,
  escrow holds and subscription mandates. Create, settle, refund, release,
  charge and revoke; switch to "Тест покупателя" to run a checkout with the
  same key. Payments can be scoped to an app, and the app screen links to that
  filtered view.
- Indexer tab: indexer status, webhook endpoints, delivery log with retries,
  test deliveries and the latest payment events.
- `make dashboard` binds to <http://127.0.0.1:5173>.

## Roles

This is a developer tool, not the consumer wallet. The merchant side (create
invoices, settle, refund, charge subscriptions) belongs here; paying an invoice
and managing personal subscriptions move to the PWA wallet in phase 5. The
"Тест покупателя" mode exists only to exercise the whole flow locally.

## Next

- Indexer-backed payment history (the indexer API is live; the dashboard still
  reads the node directly).
- Webhook endpoint management for apps.
- Raw transaction playground.
- App metadata editing and API keys.
- Token detail: change admin, update metadata.

## Notes

- The devnet must allow browser CORS on RPC; `scripts/devnet.sh` sets
  `cors_allowed_origins = ["*"]`.
- The dashboard imports `@mabed/sdk` from the workspace (`sdk-ts`), so
  `pnpm install` must run at the repository root.
