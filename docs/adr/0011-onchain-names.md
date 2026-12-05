# ADR-011: Names are a small on-chain registry, not an indexer feature

- Status: accepted
- Date: 2026-12-05

## Context

A wallet needs a human way to address a person. A raw `mbd1...` string is
correct but unreadable, and asking a first-time user to copy one contradicts
the "payment in five minutes" promise. The wallet must resolve `@anna` to an
address, show it in contacts and QR links, and keep the mapping stable when a
device key rotates.

Three shapes were available:

1. **Local contacts only.** No global namespace; the sender must already know
   the address. Simple, but "send to @anna" does not work.
2. **Off-chain signed records.** A wallet signs a claim, an indexer stores it,
   and clients verify the signature. Cheap and fast, but the indexer can censor
   or equivocate, and the name is not part of consensus.
3. **An on-chain registry.** Names live in the chain state. Resolution is
   trustless and works without an indexer. It costs a module, state growth and
   a registration policy.

The product wants a real identity layer, and the protocol already has stable
account addresses that do not change on key rotation. Names are a natural fit
for that object. The indexer is a convenience, not a source of truth.

## Decision

1. Add `x/names`: a minimal on-chain registry in `proto/mabed/names/v1`.
2. A name is stored **without** the leading `@` and rendered as `@name` by
   clients. It is normalised to lowercase on claim, so `@Anna` and `@anna` are
   the same name.
3. v0.1 rules:
   - 3–20 characters;
   - lowercase Latin letters, digits and underscore;
   - starts with a letter, ends with a letter or digit;
   - no consecutive underscores;
   - one name per account;
   - names are **not transferable** and there is no auction in v0.1;
   - a small reserved list (`mabed`, `admin`, `support`, `wallet`, ...) cannot
     be claimed by users.
4. `MsgClaimName` stores `name -> owner` and an owner index, and emits
   `mabed.names.v1.name_claimed`. `MsgReleaseName` removes both and emits
   `name_released`; the name becomes claimable again.
5. `registration_fee_umbd` is a parameter. It is **0 on the devnet** and should
   be non-zero on a public network to make squatting expensive. The transaction
   fee is still required, so a claim is never free state.
6. Queries resolve a name, resolve an address, and read params. The wallet uses
   exact resolution; discovery and search stay off-chain/local.
7. The indexer does not need a names table in v0.1. A future explorer can add
   one from the raw events without changing consensus.

## Consequences

Positive:

- `@name` works without trusting the indexer.
- The address stays stable across key rotation, so the name follows the account.
- The module is small: two messages, three queries, one params object.
- A wallet can resolve a recipient with one chain query and cache the result.

Negative:

- On-chain names consume state. The length limit, one-name rule and fee are the
  guardrails; a public deployment needs a real price and monitoring.
- Latin-only is a deliberate anti-confusable choice. Display names can stay
  Unicode and local; only the unique handle is ASCII.
- No transfer or auction in v0.1. A secondary market needs a separate design
  (and likely a fee split) before it is safe.
- Squatting is possible on a free devnet. That is acceptable for a testnet; a
  production launch needs a fee and possibly a reserved-name review.
- Changing a name requires `release` then `claim` (two transactions). The
  wallet can present this as one flow.

## Alternatives considered

- **Off-chain signed records.** Faster to ship but the resolver is a trusted
  service. Rejected once the product committed to a real identity layer.
- **Names inside `x/accounts`.** Fewer modules, but it mixes signing policy
  with a namespace that will later need auctions, transfers or expiry.
- **ENS-style auction from day one.** Too much surface for a testnet; first
  come, first served plus a fee is enough to learn from real users.

## References

- `proto/mabed/names/v1/names.proto`
- `chain/x/names/`
- `chain/x/names/keeper/keeper_test.go`
- `sdk-ts/src/index.ts` — `claimName`, `releaseName`, `resolveName`, `nameOf`
- `mabed-wallet/` — consumer UI for claiming and resolving names
