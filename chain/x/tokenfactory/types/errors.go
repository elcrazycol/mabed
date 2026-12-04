package types

import errorsmod "cosmossdk.io/errors"

var (
	ErrDenomNotFound       = errorsmod.Register(ModuleName, 1400, "token not found")
	ErrDenomExists         = errorsmod.Register(ModuleName, 1401, "token already exists")
	ErrInvalidSubdenom     = errorsmod.Register(ModuleName, 1402, "invalid token name")
	ErrInvalidMetadata     = errorsmod.Register(ModuleName, 1403, "invalid token metadata")
	ErrUnauthorized        = errorsmod.Register(ModuleName, 1404, "signer is not the token admin")
	ErrInvalidAmount       = errorsmod.Register(ModuleName, 1405, "invalid amount")
	ErrAccountFrozen       = errorsmod.Register(ModuleName, 1406, "account is frozen for this token")
	ErrInvalidDenom        = errorsmod.Register(ModuleName, 1407, "invalid token denom")
	ErrCreationFeeRequired = errorsmod.Register(ModuleName, 1408, "token creation requires a non-zero fee")
)
