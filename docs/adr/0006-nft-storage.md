# ADR-006: NFT storage lives in x/nftfactory, not in x/nft

- Status: accepted
- Date: 2026-12-05

## Context

The product needs a simple NFT model: collections, tokens, owners, metadata URI,
mint/transfer/burn, and queries. The obvious choice is the stock Cosmos NFT
module (`cosmossdk.io/x/nft`).

That module's latest release, v0.2.0, is built against the old `cosmossdk.io/store`
v1 API. SDK v0.55 uses `github.com/cosmos/cosmos-sdk/store/v2`. The keeper calls
`runtime.KVStoreAdapter` and passes the result to `cosmossdk.io/store/prefix`,
which does not type-check against the v2 store. The module cannot be imported
into this app without forking it.

## Decision

1. `x/nftfactory` owns NFT storage directly: `ClassInfo`, `NFTRecord`, and an
   owner index, all in `mabed_nftfactory`.
2. The public model stays small: a collection has an admin, a token has an
   owner, a URI and a URI hash. No `Any`-based `Data`, no royalties, no
   marketplace.
3. Queries are part of the module: collection, collections by creator, NFT,
   NFTs by collection, NFTs by owner.
4. Genesis exports and imports both the registry and the tokens, so a chain
   export is complete.
5. We revisit the stock module only if it ships a store/v2-compatible release
   and we need interop with Cosmos NFT tooling.

## Consequences

Positive:

- No dependency on a module that is incompatible with our SDK line.
- A small, readable model that matches the product: tickets, badges, achievements.
- Full control over query shapes and the SDK surface.

Negative:

- We do not get the stock module's pagination, simulation or IBC-ready types
  for free. Our queries are simple and return full lists; pagination can be
  added when a collection grows large.
- Third-party Cosmos NFT indexers will not recognise our store without an
  adapter. Our own indexer (Phase 4) will.
- The name `x/nftfactory` now covers both issuance and storage, not just
  issuance.

## Alternatives considered

- **Fork `cosmossdk.io/x/nft` and port it to store/v2.** A large, consensus-
  critical fork for a model we do not need.
- **Downgrade the chain to SDK v0.53.** Gives up the v0.55 account and ante
  work and does not solve the long-term direction.
- **Store NFTs as bank tokens with metadata.** Loses ownership transfer,
  per-token URIs and the collection model.

## References

- `chain/x/nftfactory/` — module implementation.
- `docs/PLAN.md` — phase 2.
