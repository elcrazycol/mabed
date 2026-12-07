# ADR-012: Guardian recovery moves through signed approval links

- Status: accepted
- Date: 2026-12-07

## Context

A lost device must not mean a lost account. `x/accounts` already supports
guardian-approved key rotation: the address stays stable, the active key
changes after a timelock, and the old key can cancel before it fires (ADR-005).

The missing piece was transport. Guardians hold their own wallets on their own
devices. The recovering device cannot talk to them over a server, and the chain
must not depend on the wallet's backend. The approval therefore has to travel as
a link the owner can paste into a chat, and the recovering device has to collect
those approvals offline before touching the chain.

## Decision

1. **The request is self-contained.** A request encodes the old account, the new
   address and public key, a random `recoveryId`, the guardian list and the
   threshold. It is Base64URL JSON in a web link:
   `https://wallet.example/#/guardian?request=<code>`. No server, no expiry
   bookkeeping on the wallet side.
2. **A guardian approval is a raw secp256k1 signature.** The guardian signs
   `sha256(RecoverySignBytes(account, newPubkey, recoveryId))` with the active
   key of their own account and returns the 64-byte `R||S` signature plus their
   compressed public key in a second link:
   `https://wallet.example/#/recover?approval=<code>`.
   The sign bytes and the verification live in `x/accounts`; the SDK mirrors
   them byte for byte.
3. **The recovering device verifies locally.** It checks the signature against
   the guardian public key, derives the guardian address from that key, and
   requires it to be in the on-chain guardian list before counting the approval.
   Duplicate guardians are rejected.
4. **Initiation is permissionless but approval-gated.** The new device pays the
   fee and sends `MsgInitiateRecovery` with the collected approvals. The chain
   re-verifies every signature against the account's policy, enforces the
   threshold, and records `executeAfter = blockTime + timelock`.
5. **Execution is permissionless after the timelock.** `MsgExecuteRecovery`
   rotates the active key to the approved public key. Any sender can relay it;
   the authorization comes from the recorded guardian approvals, not from the
   sender. This lets the recovering device finish the job with its new key.
6. **The old device can cancel.** While a recovery is pending, the account's
   current key can call `MsgCancelRecovery`. The wallet shows a banner with the
   execution time and a cancel action on the old device.
7. **The wallet signs as the account, not as the key.** After rotation the vault
   stores the account address separately from the mnemonic, and the SDK signer
   reports the account address while signing with the rotated key (ADR-005).
8. **The temporary payer account is swept.** The new device creates a protocol
   account only so its first transaction is admissible. When the recovery
   executes, leftover faucet funds move to the recovered account.

## Consequences

Positive:

- Recovery works across devices with no coordination server and no exchange of
  the seed phrase.
- Approvals can be inspected by both sides before anything is signed.
- The chain, not the wallet, is the source of truth for the threshold and the
  timelock; a tampered link produces invalid signatures or a rejected message.
- A stolen new key alone cannot rotate the account without the guardians.

Negative:

- A link is a message, not an authenticated channel. Guardians must confirm the
  owner out of band; the UI says so and shows the old and new addresses.
- Requests do not expire on-chain. An old, fully signed request remains valid
  until the account's guardians or keys change. `recoveryId` is included in the
  sign bytes so approvals cannot be replayed across requests.
- The timelock is global per policy and cannot be shortened after the fact,
  which is the point.

## Alternatives considered

- **Server-relayed approvals.** Simpler UX, but adds a backend that can observe
  or block recovery and gives the wallet custody-like responsibilities.
- **Guardians submit approvals as transactions.** Costs every guardian a fee and
  leaks the approval to the mempool before the owner is ready.
- **Encrypted recovery file only.** Protects against device loss but not against
  a compromised key, and cannot rotate the identity.

## References

- `chain/x/accounts/types/pubkey.go` — `RecoverySignBytes`, verification.
- `chain/x/accounts/keeper/keeper.go` — initiate, execute, cancel.
- `sdk-ts/src/index.ts` — `signRecoveryApproval`, `verifyRecoveryApproval`,
  `initiateRecovery`, `executeRecovery`, `cancelRecovery`.
- `mabed-wallet/src/core/recovery.ts` — request and approval encoding.
