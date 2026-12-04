# ADR-001: Cosmos SDK + CometBFT, no general VM in v1

- Status: accepted
- Date: 2026-12-05

## Context

Mabed is a chain for payments and app currencies, not a general-purpose
smart-contract platform. The six product requirements (protocol-level accounts,
fees in any asset, indexing in the node, a simple state model, an honest small
BFT set, native payment operations) all describe a **state machine with a fixed,
typed set of operations**, not an open VM.

Building consensus from scratch would take years and would not differentiate the
product. The differentiator is account UX and developer experience.

## Decision

1. Consensus comes from **CometBFT** via the **Cosmos SDK v0.55.x** line. We pin
   the SDK version and wrap every module we depend on behind our own interface.
2. **No general VM in v1.** All product behaviour is implemented as native
   modules with typed messages and typed errors.
3. The binary is `mabed`, the app is a fork of `simapp` from the v0.55.1 tag,
   with bech32 prefix `mbd` and bond denom `umbd`.
4. Everything is Go, protobuf-first. The TypeScript SDK and REST API are
   generated from the same proto definitions, so the API and the client cannot
   drift.
5. General programmability (WASM) is a **v0.3+** decision, not part of v0.1.

## Consequences

Positive:

- Finality in ~1–2 seconds, cheap nodes, a battle-tested consensus.
- Native operations are ordinary Go modules: fast to build, easy to test, no
  gas metering of user code, no reentrancy class of bugs.
- `x/feegrant`, `x/authz`, `x/nft`, `x/bank` send restrictions are reused
  instead of reinvented.
- The whole chain state stays small and auditable by a small team.

Negative:

- Every new product scenario is a **chain upgrade**, not a deployed contract.
  Mitigation: parameterise operations, batch releases monthly, use `x/upgrade`.
- Go and Cosmos SDK knowledge is required; hiring is harder than Solidity.
- No EVM ecosystem. Accepted: the target developer writes TypeScript, not
  Solidity.
- `cosmossdk.io/x/accounts` exists as a separate RC module, but we do not depend
  on it in v1; we implement `x/accounts` ourselves for control (see ADR-002).

## Alternatives considered

- **EVM L2 (OP Stack) with precompiles.** Faster access to tooling, but
  protocol-level accounts, fee abstraction and native escrow/subscriptions all
  become patches on top of an account model designed for something else.
- **Cosmos SDK + CosmWasm in v1.** General programmability too early; it moves
  the hard problems (state growth, fees, upgrades) into user contracts.
- **Custom L1 from scratch.** Years of work with no product differentiation.

## References

- `chain/app/app.go` — forked application wiring.
- `docs/adr/0002-accounts.md`, `docs/adr/0003-fees.md`, `docs/adr/0004-validator-set.md`.
