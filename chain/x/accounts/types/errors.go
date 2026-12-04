package types

import (
	errorsmod "cosmossdk.io/errors"
)

// Human-readable, stable error codes. Wallets and SDKs may map these codes to
// localised messages; the text here is the fallback.
var (
	ErrAccountNotFound     = errorsmod.Register(ModuleName, 1100, "account not found")
	ErrAccountExists       = errorsmod.Register(ModuleName, 1101, "account already exists")
	ErrInvalidPubKey       = errorsmod.Register(ModuleName, 1102, "invalid secp256k1 public key")
	ErrAddressMismatch     = errorsmod.Register(ModuleName, 1103, "account address does not match the public key")
	ErrKeyNotFound         = errorsmod.Register(ModuleName, 1104, "key is not attached to the account")
	ErrKeyExists           = errorsmod.Register(ModuleName, 1105, "key is already attached to the account")
	ErrTooManyKeys         = errorsmod.Register(ModuleName, 1106, "account has too many keys")
	ErrActiveKeyRequired   = errorsmod.Register(ModuleName, 1107, "account must have exactly one active key")
	ErrCannotRemoveActive  = errorsmod.Register(ModuleName, 1108, "cannot remove the active key; rotate it instead")
	ErrInvalidRole         = errorsmod.Register(ModuleName, 1109, "invalid key role")
	ErrGuardiansInvalid    = errorsmod.Register(ModuleName, 1110, "invalid guardians policy")
	ErrGuardianUnknown     = errorsmod.Register(ModuleName, 1111, "approval is from a key that is not a guardian")
	ErrDuplicateApproval   = errorsmod.Register(ModuleName, 1112, "duplicate guardian approval")
	ErrInvalidSignature    = errorsmod.Register(ModuleName, 1113, "invalid guardian signature")
	ErrThresholdNotMet     = errorsmod.Register(ModuleName, 1114, "not enough guardian approvals")
	ErrRecoveryExists      = errorsmod.Register(ModuleName, 1115, "a recovery is already pending")
	ErrRecoveryNotFound    = errorsmod.Register(ModuleName, 1116, "no recovery is pending")
	ErrRecoveryNotReady    = errorsmod.Register(ModuleName, 1117, "recovery timelock has not expired")
	ErrInvalidRecoveryID   = errorsmod.Register(ModuleName, 1118, "invalid recovery id")
	ErrAccountNotActive    = errorsmod.Register(ModuleName, 1119, "account is not active")
	ErrAuthAccountMissing  = errorsmod.Register(ModuleName, 1120, "auth account is missing")
	ErrUnauthorized        = errorsmod.Register(ModuleName, 1121, "signer is not authorised for this operation")
	ErrInvalidTimelock     = errorsmod.Register(ModuleName, 1122, "timelock is outside the allowed range")
	ErrSameKey             = errorsmod.Register(ModuleName, 1123, "new key is identical to the current active key")
	ErrCreationFeeRequired = errorsmod.Register(ModuleName, 1124, "account creation requires a non-zero fee or a sponsor")
)
