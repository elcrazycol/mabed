# ADR-007: App namespaces are explicit, assets link to them optionally

- Status: accepted
- Date: 2026-12-05

## Context

A developer may ship several projects from the same wallet. Linking tokens and
NFT collections to "the creator address" is not enough: the dashboard needs to
show one project's assets, quotas need a subject, and an operator needs a way to
stop abuse without touching individual tokens.

## Decision

1. An app is a first-class object: `app/<owner>/<slug>`, with a name,
   description, URI and status. Creation requires a non-zero fee.
2. Tokens and NFT collections carry an **optional** `app_id`. When set, the
   creator must own the app and the app must be `ACTIVE`.
3. The app keeps `denom_count` and `class_count`. Creating an asset through the
   app increments the counter and enforces per-app quotas
   (`max_denoms_per_app`, `max_classes_per_app`).
4. Assets without `app_id` remain valid. This keeps scripts and one-off
   experiments possible, and avoids a migration for existing tokens.
5. An **operator** may freeze an app (`MsgSetAppStatus`). The operator is a
   parameter; on the devnet it is the founder's key, in production it is meant
   to be governance or a multisig. A frozen app cannot create new assets.
6. The link is one-way: the app module knows nothing about tokens or NFTs. The
   token and NFT keepers depend on a small `AppsKeeper` interface
   (`Authorize`, `OnDenomCreated`, `OnClassCreated`).

## Consequences

Positive:

- The dashboard can group assets by app and show quotas.
- Freezing an app is a single, auditable action that stops new issuance without
  touching existing balances.
- No migration for standalone tokens; the link is opt-in.

Negative:

- A token/collection has an `app_id` that is not enforced to stay valid if the
  app is later deleted or frozen. Frozen apps stop *new* assets; existing ones
  keep working, which is the intended semantics but must be documented.
- Counters are increments, not a full index. Rebuilding them requires replaying
  events or a migration.
- The operator is a trusted role. On the devnet it is a single key; production
  must use a multisig or governance.

## Alternatives considered

- **Implicit by creator address.** Cannot distinguish two apps by the same
  owner, and gives quotas nothing to attach to.
- **App as a separate chain / namespace.** Too heavy for v1.
- **Required `app_id` on every asset.** Breaks scripts and simple use cases;
  opted for optional.

## References

- `chain/x/apps/` — app registry, quotas, operator freeze.
- `chain/x/tokenfactory`, `chain/x/nftfactory` — `AppsKeeper` integration.
