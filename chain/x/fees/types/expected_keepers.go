package types

import (
	"context"

	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
)

// BankKeeper is the narrow bank surface needed to read denom decimals.
type BankKeeper interface {
	GetDenomMetaData(ctx context.Context, denom string) (banktypes.Metadata, bool)
}
