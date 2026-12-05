package keeper

import sdk "github.com/cosmos/cosmos-sdk/types"

// ExpireDue closes intents, escrows and mandates whose time has come. It runs
// at the start of every block so state does not accumulate forever.
func (k Keeper) ExpireDue(ctx sdk.Context) error {
	now := ctx.BlockTime().Unix()
	if err := k.ExpireDueIntents(ctx, now); err != nil {
		return err
	}
	if err := k.ExpireDueEscrows(ctx, now); err != nil {
		return err
	}
	return k.ExpireDueMandates(ctx, now)
}
