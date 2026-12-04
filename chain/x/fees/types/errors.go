package types

import errorsmod "cosmossdk.io/errors"

var (
	ErrFeeDenomNotAllowed = errorsmod.Register(ModuleName, 1300, "this asset is not allowed to pay fees")
	ErrFeeTooHigh         = errorsmod.Register(ModuleName, 1301, "transaction fee exceeds the network cap")
	ErrFeeTokenMetadata   = errorsmod.Register(ModuleName, 1302, "fee asset has no denom metadata with a display unit")
	ErrInvalidFeeTable    = errorsmod.Register(ModuleName, 1303, "invalid fee table")
	ErrInvalidFee         = errorsmod.Register(ModuleName, 1304, "invalid fee")
)
