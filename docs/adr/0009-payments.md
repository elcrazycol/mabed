# ADR-009: Payments are protocol state machines, not a VM

- Status: accepted
- Date: 2026-12-05

## Context

A payment inside an app is rarely a single transfer. Real flows need three
shapes:

- a **bill** the merchant creates and the customer pays later (`order_id`,
  metadata, idempotency);
- a **hold** that is captured or returned, with a deadline;
- a **subscription** the merchant can charge without asking the customer each
  time.

Doing this in a smart contract would pull in a VM, gas metering and a much
larger security surface. Doing it in the client only leaves double charges,
race conditions and no refund window. Doing each one as a separate module adds
three sets of boilerplate, genesis handlers and CLI plumbing for one domain.

## Decision

1. Extend `x/payments` instead of adding `x/escrow` and `x/mandate`. The module
   already owns transfers and order-id idempotency; intents, escrows and
   mandates are more states of the same domain.
2. Intents can be **instant** or **held**. Instant intents move funds through
   the payments module and release them to the payee in the same transaction;
   they are the consumer default and never show as a user-facing transfer.
   Held intents and funded escrows keep the money in the **payments module
   account** until settlement or refund, so a merchant cannot spend a payment
   before confirming it and a failed delivery can always be returned.
3. IDs are **deterministic**: `sha256(payee || order_id)` for an intent,
   `sha256(payer || order_id)` for an escrow, `sha256(owner || order_id)` for a
   mandate, truncated to 16 bytes and prefixed (`pi_`, `es_`, `mn_`). Repeating
   a create with the same order id returns the existing object instead of
   duplicating it or double-charging.
4. **Intent**: instant intents go `OPEN → SETTLED` when paid; held intents go
   `OPEN → PAID → SETTLED | REFUNDED`, plus `EXPIRED` and `CANCELLED`.
   Paying requires the exact amount; held intents are settled or refunded by
   the payee; an unpaid intent expires at `expires_at`.
5. **Escrow**: `FUNDED → RELEASED | REFUNDED | EXPIRED`. The payer releases.
   The payee may refund at any time; the payer may refund after expiry. At
   `expires_at` the block handler returns the money automatically.
6. **Mandate**: the owner pre-authorizes the payee to pull up to
   `limit_per_period` per billing period, for at most `max_charges` charges and
   until `expires_at` (optional). The payee charges with an idempotent
   `order_id`; the keeper sends directly from owner to payee. Periods roll on
   the first charge after `period_start + period_seconds`. The owner can revoke
   at any time. There is no background scheduler: a subscription is pull-based
   and only exists when the merchant asks for money.
7. **Expiry is indexed**, not a full scan: `prefix | unix_seconds | id` keys are
   walked up to the current block time in `BeginBlock`. Unpaid intents become
   `EXPIRED`; funded escrows are refunded; mandates become `EXPIRED`.
8. Quotas and limits are parameters: TTL bounds, metadata size, mandate period
   bounds, maximum charges and maximum active mandates per account.
9. Every state change emits a `mabed.payments.v1.*` event with the ids, amount,
   `order_id`, `app_id` and metadata needed by the future indexer and webhooks.

## Consequences

Positive:

- One module, one genesis, one set of errors; the state machines are readable
  and testable.
- A retried request cannot double-charge. Instant invoices need no second
  confirmation step; held intents can still be refunded before settlement.
- Merchants get a real checkout primitive without a contract or an oracle.
- No VM, no scheduler, no off-chain signer: the chain enforces the limits.

Negative:

- Custody remains for held intents, funded escrows and mandates; instant
  invoices avoid it. This is a legal and operational responsibility, called out
  in the plan's risk table.
- A mandate is pull-based. Merchants must trigger charges; true push
  subscriptions would need an epoch/scheduler and are deliberately out of
  scope for v0.1.
- Expiry runs in `BeginBlock`; with very large state it becomes a per-block
  cost, mitigated by indexed expiry keys and small TTLs.
- There is no third-party arbiter in escrow yet. Either side can resolve the
  hold; disputes are a product-level concern for later.

## Alternatives considered

- **Separate `x/escrow` and `x/mandate` modules.** Cleaner names, three times
  the boilerplate and cross-module order-id handling for one domain.
- **Smart contracts.** A VM for four fixed flows is the opposite of the
  product thesis.
- **Client-side holds.** No refund window and no protection against a merchant
  disappearing with the money.
- **Push subscriptions with a scheduler.** Requires a background job, an epoch
  model and a retry policy; the pull model covers the same user story with less
  surface.

## References

- `chain/x/payments/` — intents, escrows, mandates, expiry.
- `proto/mabed/payments/v1/payments.proto` — messages, state and queries.
- `sdk-ts/examples/payments.ts` — end-to-end intent, escrow and mandate flow.
- `dashboard/src/screens/Payments.tsx` — merchant console.
