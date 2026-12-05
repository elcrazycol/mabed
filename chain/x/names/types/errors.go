package types

import errorsmod "cosmossdk.io/errors"

var (
	ErrInvalidName      = errorsmod.Register(ModuleName, 1700, "invalid name")
	ErrNameTaken        = errorsmod.Register(ModuleName, 1701, "name is already taken")
	ErrNameNotFound     = errorsmod.Register(ModuleName, 1702, "name not found")
	ErrNameAlreadyOwned = errorsmod.Register(ModuleName, 1703, "account already owns a name")
	ErrNameReserved     = errorsmod.Register(ModuleName, 1704, "name is reserved")
	ErrUnauthorized     = errorsmod.Register(ModuleName, 1705, "signer does not own this name")
	ErrClaimFeeRequired = errorsmod.Register(ModuleName, 1706, "name claim requires a non-zero transaction fee")
	ErrInvalidFee       = errorsmod.Register(ModuleName, 1707, "invalid registration fee")
	ErrInvalidParams    = errorsmod.Register(ModuleName, 1708, "invalid names params")
)
