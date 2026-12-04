package types

import sdk "github.com/cosmos/cosmos-sdk/types"

// AppsKeeper enforces app ownership and quotas for collections linked to an app.
type AppsKeeper interface {
	Authorize(ctx sdk.Context, owner sdk.AccAddress, appID string) error
	OnClassCreated(ctx sdk.Context, appID string) error
}
