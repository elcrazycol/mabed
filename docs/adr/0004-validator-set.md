# ADR-004: A small, permissioned validator set, stated honestly

- Status: accepted
- Date: 2026-12-05

## Context

"Decentralization" at launch is either a lie or a year of work. A payments
product needs fast finality, predictable operation and cheap nodes far more than
it needs an open validator set.

## Decision

1. **3–5 validators**, operated by the founder and trusted partners, using the
   standard `x/staking` module over the `umbd` bond denom.
2. `umbd` has a **fixed genesis supply**, is not listed anywhere, and is not a
   product token. It exists to price stake and fees internally. Users never
   hold it.
3. Block time **1 second**, CometBFT, single-slot finality. This also removes
   reorgs, which makes the built-in indexer dramatically simpler.
4. Upgrades go through `x/upgrade` + `cosmovisor`, authorised by a **2-of-3
   multisig**. No ad-hoc binary restarts on mainnet.
5. Slashing (liveness and double-sign) stays enabled as a **backstop**, but it is
   not sold as economic security: the validators are known entities with
   contracts, not anonymous stakers.
6. The documentation says plainly: **federated, not trustless.** The trust
   assumption is the validator set, and it is written down.

## Consequences

Positive:

- Simple operations, cheap VPS, no token economy to design.
- Instant finality; the indexer can trust committed blocks.
- The validator set can grow without changing the product.

Negative:

- A colluding majority can rewrite history. This is disclosed, not hidden.
- "Open source + federated" will not satisfy a decentralization maximalist.
  Accepted: the product is meant for app developers, not crypto ideologues.
- Moving to a permissionless set later requires a real staking economy, which is
  a separate decision (earmarked for v0.3+).

## Alternatives considered

- **PoS with a transferable token at launch.** Invites speculation, regulation
  and a price chart, and does not make the chain safer at 5 validators.
- **Custom PoA module now.** Cleaner long-term, but unnecessary work before the
  product is validated; `x/staking` already supports a controlled set.

## References

- `docs/protocol/params.md` — block time, validator count, upgrade policy.
