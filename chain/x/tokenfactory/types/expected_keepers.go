package types

import (
	"context"

	sdk "github.com/cosmos/cosmos-sdk/types"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
)

// AppsKeeper enforces app ownership and quotas for tokens linked to an app.
type AppsKeeper interface {
	Authorize(ctx sdk.Context, owner sdk.AccAddress, appID string) error
	OnDenomCreated(ctx sdk.Context, appID string) error
}

// BankKeeper is the narrow bank surface used by the token factory.
type BankKeeper interface {
	MintCoins(ctx context.Context, moduleName string, amt sdk.Coins) error
	BurnCoins(ctx context.Context, moduleName string, amt sdk.Coins) error
	SendCoinsFromModuleToAccount(ctx context.Context, senderModule string, recipient sdk.AccAddress, amt sdk.Coins) error
	SendCoinsFromAccountToModule(ctx context.Context, sender sdk.AccAddress, recipientModule string, amt sdk.Coins) error
	SetDenomMetaData(ctx context.Context, meta banktypes.Metadata)
	GetDenomMetaData(ctx context.Context, denom string) (banktypes.Metadata, bool)
}
