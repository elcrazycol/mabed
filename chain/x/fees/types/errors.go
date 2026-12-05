package types

import errorsmod "cosmossdk.io/errors"

var (
	ErrFeeDenomNotAllowed = errorsmod.Register(ModuleName, 1300, "this asset is not allowed to pay fees")
	ErrFeeTooHigh         = errorsmod.Register(ModuleName, 1301, "transaction fee exceeds the network cap")
	ErrFeeTokenMetadata   = errorsmod.Register(ModuleName, 1302, "fee asset has no denom metadata with a display unit")
	ErrInvalidFeeTable    = errorsmod.Register(ModuleName, 1303, "invalid fee table")
	ErrInvalidFee         = errorsmod.Register(ModuleName, 1304, "invalid fee")
	ErrTokenUnknown       = errorsmod.Register(ModuleName, 1305, "token not found")
	ErrNotTokenAdmin      = errorsmod.Register(ModuleName, 1306, "only the token admin can propose a fee token")
	ErrProposalNotFound   = errorsmod.Register(ModuleName, 1307, "fee proposal not found")
	ErrProposalNotPending = errorsmod.Register(ModuleName, 1308, "fee proposal is not pending")
	ErrProposalPending    = errorsmod.Register(ModuleName, 1309, "a fee proposal is already pending")
	ErrOperatorOnly       = errorsmod.Register(ModuleName, 1310, "only the fee operator can review proposals")
)
