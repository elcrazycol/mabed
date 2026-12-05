package types

import (
	"context"

	sdk "github.com/cosmos/cosmos-sdk/types"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
	tokenfactorytypes "github.com/mabed/mabed/x/tokenfactory/types"
)

// BankKeeper is the narrow bank surface needed to read denom decimals.
type BankKeeper interface {
	GetDenomMetaData(ctx context.Context, denom string) (banktypes.Metadata, bool)
}

// TokenKeeper reads token admin and metadata from the token factory.
type TokenKeeper interface {
	GetDenom(ctx sdk.Context, denom string) (tokenfactorytypes.DenomInfo, bool)
}
