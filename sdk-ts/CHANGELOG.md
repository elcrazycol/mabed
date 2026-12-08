# Changelog

## 0.1.1

- Standard Cosmos messages are now available in the default registry.
- Fee granters: set `feeGranter` on the context or via `setFeeGranter`; every
  wrapper applies it through `feeFor`.
- `loadFeeGrants`, `usableFeeGrant` and `grantFeeAllowance` for sponsored fees.
- `DEFAULT_FEE_AMOUNT` and `DEFAULT_GAS_LIMIT` helpers.

## 0.1.0

- First public package: ESM `dist` plus declarations, exports and semver
  metadata.
- Payments: accounts, transfers, intents (instant and held), escrow, refunds.
- Subscriptions: mandates, charges, revoke.
- Names, guardian recovery and rotated-key signing.
- Indexer client with webhooks, deliveries and live events.
- Webhook signature verification and typed event parsing.
- Exact amount helpers and wallet deep links for payments and subscriptions.
- Tokens, NFTs and app namespaces.
