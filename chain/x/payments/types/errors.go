package types

import errorsmod "cosmossdk.io/errors"

var (
	ErrOrderIDReused  = errorsmod.Register(ModuleName, 1200, "order id was already used by this sender")
	ErrMemoTooLong    = errorsmod.Register(ModuleName, 1201, "payment memo is too long")
	ErrInvalidAmount  = errorsmod.Register(ModuleName, 1202, "invalid payment amount")
	ErrInvalidOrderID = errorsmod.Register(ModuleName, 1203, "invalid order id")
	ErrInvalidMemo    = errorsmod.Register(ModuleName, 1204, "invalid memo")
	ErrOrderNotFound  = errorsmod.Register(ModuleName, 1205, "no payment found for this order id")
)
