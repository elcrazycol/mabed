# ADR-002: Accounts are protocol objects, not public-key hashes

- Status: accepted
- Date: 2026-12-05

## Context

In Bitcoin and Ethereum an account is derived from a public key. The address
*is* the key. This makes key rotation change the address, makes multi-device
access awkward, and pushes recovery into wallets and contracts.

Mabed's first requirement is a human account: sign in with a passkey, no seed
phrase, recover a lost phone, and never see `0x...`.

## Decision

1. An account is a **first-class object** in `x/accounts` with a stable
   `account_id` (20 random bytes). The bech32 address is
   `mbd1...` encoding of `account_id`; it never changes when keys change.
2. An account holds a **set of keys**, each with a role:
   - `owner`: may add/remove keys and start recovery;
   - `signer`: may authorise transfers and other operations;
   - `guardian`: may co-sign recovery, cannot move funds.
3. Signature schemes:
   - `secp256k1` (default, Cosmos-native);
   - `secp256r1` / P-256 for **WebAuthn passkeys**, with the assertion envelope
     verified on chain (challenge, origin, `clientDataJSON`, RP ID hash).
4. **Recovery policy** is explicit state on the account:
   `guardians[]`, `threshold`, `timelock` (default 48h), `cancellable_by` any
   active owner key. Recovery is a two-step operation: initiate, wait, execute.
   This makes operator-assisted recovery a *guardian*, not a backdoor.
5. **Account creation is explicit** (`MsgCreateAccount`), paid by an app quota
   or a credit. There is **no auto-creation on receive** in v1: it is a spam
   vector and hides the cost of state. A wallet creates the account at signup,
   sponsored by the app. In v1 a non-zero fee (paid by the user or a sponsor) is
   required, so account creation cannot be used as free state bloat.
6. Account logic is **versioned** (`logic_version`), so a future change to key
   policy does not require migrating every account at once.
7. **v1 executes with exactly one ACTIVE key.** Additional READONLY keys are
   stored and shown in the UI, but only the active key signs. Guardians are the
   recovery mechanism. Multi-key / M-of-N execution is a later upgrade; see
   ADR-005 for how the address stays stable while the signing key rotates.

## Consequences

Positive:

- Key rotation, multi-device, passkeys and social recovery are natural.
- The address is a stable identity, suitable for `@nicknames`.
- Recovery semantics are auditable and the same for every wallet.

Negative:

- The stock `x/auth` account is not used as-is for user accounts; `x/accounts`
  must integrate with the ante handler, `x/bank` and the explorer.
- Receiving funds requires the account to exist. Onboarding must create it
  first, which is a product flow, not a protocol edge case.
- Passkeys are P-256, so the verifier is a new consensus-critical component.
  De-risked by `spikes/passkey` and a feature flag.
- More state per account. Mitigated by creation fees/quotas.

## Alternatives considered

- **Stock `x/auth` accounts.** Simple, but recovery means a contract or a
  custodial wallet, and multi-key needs multisig accounts.
- **ERC-4337-style smart accounts on an EVM L2.** Right idea, wrong substrate
  for this product (see ADR-001).

## References

- `spikes/passkey/` — P-256 / WebAuthn verification spike.
- `docs/protocol/params.md` — recovery and limit defaults.
