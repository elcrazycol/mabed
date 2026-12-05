package types

import errorsmod "cosmossdk.io/errors"

var (
	ErrAppNotFound         = errorsmod.Register(ModuleName, 1600, "app not found")
	ErrAppExists           = errorsmod.Register(ModuleName, 1601, "app already exists")
	ErrInvalidSlug         = errorsmod.Register(ModuleName, 1602, "invalid app slug")
	ErrInvalidMetadata     = errorsmod.Register(ModuleName, 1603, "invalid app metadata")
	ErrUnauthorized        = errorsmod.Register(ModuleName, 1604, "signer is not authorised for this app")
	ErrAppFrozen           = errorsmod.Register(ModuleName, 1605, "app is frozen")
	ErrQuotaExceeded       = errorsmod.Register(ModuleName, 1606, "app quota exceeded")
	ErrTooManyApps         = errorsmod.Register(ModuleName, 1607, "owner has too many apps")
	ErrInvalidAppID        = errorsmod.Register(ModuleName, 1608, "invalid app id")
	ErrInvalidStatus       = errorsmod.Register(ModuleName, 1609, "invalid app status")
	ErrCreationFeeRequired = errorsmod.Register(ModuleName, 1610, "app creation requires a non-zero fee")
)
