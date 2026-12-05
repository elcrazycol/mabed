# ADR-008: Fee allowlist is a two-step proposal

- Status: accepted
- Date: 2026-12-05

## Context

The product promise is "pay gas in the token you already hold". Two naive
options fail:

- **Anyone can list any token.** Spam tokens enter the fee table, prices are
  arbitrary, and the operator loses control of the fee market.
- **Only the operator can list tokens.** Every integration becomes a support
  ticket; good projects wait for a manual database edit.

An on-chain oracle or DEX conversion would remove the manual step but adds a
trust surface and MEV-shaped failure modes we do not need at this scale.

## Decision

1. A **token admin** proposes a fee asset: denom + price in `umbd` per **whole**
   token unit. The token must exist, have bank metadata with a display unit, and
   the proposer must be its admin.
2. The **fee operator** reviews the proposal. Approval writes the price into
   `x/fees` params immediately; the next transaction can pay fees in the token.
3. A second proposal can update the price of an already approved token. It needs
   a fresh review. A pending proposal blocks duplicate proposals.
4. The operator is a parameter. In production it is meant to be a multisig or
   governance; on the devnet it is the dashboard key so the flow is demoable.
5. Fees keep the hard cap (`max_fee_umbd`) and the allowlist check. The price is
   per whole unit; the token's bank metadata supplies decimals, so no oracle is
   needed for the conversion.
6. Proposals are stored on chain with `PENDING / APPROVED / REJECTED`, proposer,
   reviewer and timestamps, and are part of genesis export/import.

## Consequences

Positive:

- Good projects get a transparent, auditable path into the fee table.
- Spam tokens cannot pay fees until the operator approves them.
- Price updates are explicit and reviewable.
- No oracle: decimals come from token metadata, the price from the admin, the
  decision from the operator.

Negative:

- The operator is a trust point and a potential bottleneck. Mitigated by a
  multisig and by the fact that rejection is cheap and reversible.
- Prices are manual and can go stale. The hard cap limits the damage; a stale
  price only makes fees cheaper or rejects them, never drains a user beyond the
  cap.
- A token without proper bank metadata cannot be proposed.

## Alternatives considered

- **Automatic listing by token admin.** Invites spam and price games.
- **Oracle-based pricing.** Extra trust surface and latency for little gain.
- **DEX conversion in the ante handler.** More moving parts and failure modes.

## References

- `chain/x/fees/` — proposals, operator, fee table.
- `dashboard/src/screens/Operator.tsx` — review console.
- `dashboard/src/screens/TokenDetail.tsx` — proposal form and status.
