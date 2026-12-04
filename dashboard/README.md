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
- `make dashboard` binds to <http://127.0.0.1:5173>.

## Next

- Freeze/unfreeze an app (operator key).
- Token and collection list tabs in the top bar.
- Raw transaction playground.
- Freeze/unfreeze an app (operator key).
- Raw transaction playground.

## Notes

- The devnet must allow browser CORS on RPC; `scripts/devnet.sh` sets
  `cors_allowed_origins = ["*"]`.
- The dashboard imports `@mabed/sdk` from the workspace (`sdk-ts`), so
  `pnpm install` must run at the repository root.
