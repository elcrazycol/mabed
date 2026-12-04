package types

import errorsmod "cosmossdk.io/errors"

var (
	ErrClassNotFound       = errorsmod.Register(ModuleName, 1500, "nft collection not found")
	ErrClassExists         = errorsmod.Register(ModuleName, 1501, "nft collection already exists")
	ErrInvalidSubdenom     = errorsmod.Register(ModuleName, 1502, "invalid collection name")
	ErrInvalidMetadata     = errorsmod.Register(ModuleName, 1503, "invalid collection metadata")
	ErrUnauthorized        = errorsmod.Register(ModuleName, 1504, "signer is not allowed to do this")
	ErrNFTNotFound         = errorsmod.Register(ModuleName, 1505, "nft not found")
	ErrNFTExists           = errorsmod.Register(ModuleName, 1506, "nft already exists")
	ErrInvalidNFTID        = errorsmod.Register(ModuleName, 1507, "invalid nft id")
	ErrCreationFeeRequired = errorsmod.Register(ModuleName, 1508, "collection creation requires a non-zero fee")
	ErrInvalidClassID      = errorsmod.Register(ModuleName, 1509, "invalid collection id")
)
