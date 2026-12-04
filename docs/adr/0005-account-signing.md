# ADR-005: The account address is stable, the signing key is not

- Status: accepted
- Date: 2026-12-05

## Context

Cosmos derives an address from a public key (`RIPEMD160(SHA256(pubkey))`) and
the standard ante handler enforces that the key which signed a transaction
derives the signer's address. That makes key rotation impossible without
changing the address, which breaks the product: the whole point of `@nickname`
and recovery is that the identity stays put while the device changes.

Passkeys make this worse: P-256 keys are not a valid `x/auth` public key in
v0.55, so a future passkey signer cannot be the address either.

## Decision

1. The account address is derived **once**, from the initial public key, using
   the canonical Cosmos derivation. It never changes.
2. An account has exactly **one active signing key** in v1. `x/accounts` keeps
   the matching `x/auth` account's public key in sync with that active key.
3. The stock `SetPubKeyDecorator` is replaced by a version that skips the
   "pubkey address == signer address" check for addresses owned by
   `x/accounts`. Everything else (sign bytes, account number, sequence,
   signature verification) stays stock. The active key is what the stock
   `SigVerificationDecorator` verifies against.
4. Clients sign with the current key and specify the account separately:
   `--from <key>` signs, `--account <address>` is the identity. The tx's
   account number and sequence are read for the account, not for the key.
5. Multi-key / M-of-N execution is **not** in v1. One active key plus guardians
   covers passkey login, backup keys and recovery; threshold signing is a
   separate upgrade.

## Consequences

Positive:

- Rotation and recovery keep the address, balances, history and nickname.
- The chain reuses audited signature verification, sign modes and gas accounting.
- A wallet can treat the account as an identity and the key as a replaceable
  device, which is the mental model users already have.

Negative:

- Standard Cosmos tooling assumes signer address == key address. Our CLI adds
  `--account`; third-party tools need the same adjustment.
- Indexers and explorers must render the account address and the active key
  separately; an address is no longer a hash of a key.
- Phase 6 (native P-256 passkeys) will replace signature verification for
  protocol accounts anyway, because `x/auth` only knows secp256k1 in v0.55.
  This ADR deliberately keeps that door open.

## Alternatives considered

- **Change the address on rotation.** Simple with stock tooling, but destroys
  the stable identity, the nickname, and every saved contact and invoice.
- **Replace the whole signature verifier now.** Required for passkeys, but a
  much larger surface than v1 needs; deferred to Phase 6 with a focused test
  suite.
- **Keep the initial key forever.** No rotation, no recovery of a compromised
  key; contradicts the product.

## References

- `chain/app/ante.go` — `SetPubKeyDecorator`, `AutoCreateAccountDecorator`.
- `chain/client/txutil/tx.go` — signing on behalf of an account.
- `scripts/recovery-demo.sh` — end-to-end rotation proof.
