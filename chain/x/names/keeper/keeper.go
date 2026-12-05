package keeper

import (
	"fmt"

	"cosmossdk.io/core/store"
	"github.com/cosmos/cosmos-sdk/codec"
	storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	"github.com/cosmos/gogoproto/proto"

	"github.com/mabed/mabed/x/names/types"
)

// Keeper stores globally unique handles and their reverse owner index.
type Keeper struct {
	cdc          codec.BinaryCodec
	storeService store.KVStoreService
	bankKeeper   types.BankKeeper
}

func NewKeeper(cdc codec.BinaryCodec, storeService store.KVStoreService, bankKeeper types.BankKeeper) Keeper {
	if bankKeeper == nil {
		panic("names: bank keeper is required")
	}
	return Keeper{cdc: cdc, storeService: storeService, bankKeeper: bankKeeper}
}

func joinKey(parts ...[]byte) []byte {
	size := 0
	for _, part := range parts {
		size += len(part)
	}
	out := make([]byte, 0, size)
	for _, part := range parts {
		out = append(out, part...)
	}
	return out
}

func nameKey(name string) []byte { return joinKey(types.NamePrefix, []byte(name)) }
func ownerKey(owner sdk.AccAddress) []byte {
	return joinKey(types.OwnerPrefix, owner)
}

func (k Keeper) get(ctx sdk.Context, key []byte, dst proto.Message) (bool, error) {
	store := k.storeService.OpenKVStore(ctx)
	bz, err := store.Get(key)
	if err != nil {
		return false, err
	}
	if bz == nil {
		return false, nil
	}
	return true, k.cdc.Unmarshal(bz, dst)
}

func (k Keeper) set(ctx sdk.Context, key []byte, msg proto.Message) error {
	store := k.storeService.OpenKVStore(ctx)
	bz, err := k.cdc.Marshal(msg)
	if err != nil {
		return err
	}
	return store.Set(key, bz)
}

func (k Keeper) delete(ctx sdk.Context, key []byte) error {
	return k.storeService.OpenKVStore(ctx).Delete(key)
}

func (k Keeper) GetName(ctx sdk.Context, name string) (types.Name, bool) {
	normalized, err := types.Normalize(name)
	if err != nil {
		return types.Name{}, false
	}
	var out types.Name
	found, err := k.get(ctx, nameKey(normalized), &out)
	if err != nil {
		panic(fmt.Sprintf("names: failed to read name %s: %v", normalized, err))
	}
	return out, found
}

func (k Keeper) GetNameByOwner(ctx sdk.Context, owner sdk.AccAddress) (types.Name, bool) {
	var out types.Name
	found, err := k.get(ctx, ownerKey(owner), &out)
	if err != nil {
		panic(fmt.Sprintf("names: failed to read owner %s: %v", owner, err))
	}
	return out, found
}

func (k Keeper) setName(ctx sdk.Context, item types.Name) error {
	if err := k.set(ctx, nameKey(item.Name), &item); err != nil {
		return err
	}
	return k.set(ctx, ownerKey(item.Owner), &item)
}

func (k Keeper) deleteName(ctx sdk.Context, item types.Name) error {
	if err := k.delete(ctx, nameKey(item.Name)); err != nil {
		return err
	}
	return k.delete(ctx, ownerKey(item.Owner))
}

// ClaimName assigns a normalised, globally unique handle to an account. In v0.1
// an account has exactly one name; changing it requires an explicit release.
func (k Keeper) ClaimName(ctx sdk.Context, owner sdk.AccAddress, rawName string) (types.Name, error) {
	params := k.GetParams(ctx)
	name, err := types.Normalize(rawName)
	if err != nil {
		return types.Name{}, err
	}
	if err := types.ValidateClaimable(name, params); err != nil {
		return types.Name{}, err
	}
	if _, found := k.GetName(ctx, name); found {
		return types.Name{}, types.ErrNameTaken.Wrap(name)
	}
	if existing, found := k.GetNameByOwner(ctx, owner); found {
		return types.Name{}, types.ErrNameAlreadyOwned.Wrapf("owner already has @%s", existing.Name)
	}

	fee, err := params.RegistrationFee()
	if err != nil {
		return types.Name{}, err
	}
	if fee.IsPositive() {
		coins := sdk.NewCoins(sdk.NewCoin(types.BaseDenom, fee))
		if err := k.bankKeeper.SendCoinsFromAccountToModule(ctx, owner, authtypes.FeeCollectorName, coins); err != nil {
			return types.Name{}, err
		}
	}

	item := types.Name{Name: name, Owner: owner, ClaimedAt: ctx.BlockTime().Unix()}
	if err := k.setName(ctx, item); err != nil {
		return types.Name{}, err
	}
	ctx.EventManager().EmitEvent(sdk.NewEvent(
		"mabed.names.v1.name_claimed",
		sdk.NewAttribute("name", name),
		sdk.NewAttribute("owner", owner.String()),
		sdk.NewAttribute("fee", fee.String()+types.BaseDenom),
	))
	return item, nil
}

// ReleaseName removes the caller's handle. The name becomes claimable again.
func (k Keeper) ReleaseName(ctx sdk.Context, owner sdk.AccAddress, rawName string) error {
	name, err := types.Normalize(rawName)
	if err != nil {
		return err
	}
	item, found := k.GetName(ctx, name)
	if !found {
		return types.ErrNameNotFound.Wrap(name)
	}
	if !item.Owner.Equals(owner) {
		return types.ErrUnauthorized.Wrapf("%s does not own @%s", owner, name)
	}
	if err := k.deleteName(ctx, item); err != nil {
		return err
	}
	ctx.EventManager().EmitEvent(sdk.NewEvent(
		"mabed.names.v1.name_released",
		sdk.NewAttribute("name", name),
		sdk.NewAttribute("owner", owner.String()),
	))
	return nil
}

func (k Keeper) GetParams(ctx sdk.Context) types.Params {
	var p types.Params
	found, err := k.get(ctx, types.ParamsKey, &p)
	if err != nil {
		panic(fmt.Sprintf("names: failed to read params: %v", err))
	}
	if !found {
		return types.DefaultParams()
	}
	return p
}

func (k Keeper) SetParams(ctx sdk.Context, p types.Params) error {
	if err := p.Validate(); err != nil {
		return err
	}
	return k.set(ctx, types.ParamsKey, &p)
}

func (k Keeper) InitGenesis(ctx sdk.Context, gs types.GenesisState) error {
	if err := gs.Validate(); err != nil {
		return err
	}
	if err := k.SetParams(ctx, gs.Params); err != nil {
		return err
	}
	for _, item := range gs.Names {
		normalized, err := types.Normalize(item.Name)
		if err != nil {
			return err
		}
		item.Name = normalized
		if err := k.setName(ctx, item); err != nil {
			return err
		}
	}
	return nil
}

func (k Keeper) ExportGenesis(ctx sdk.Context) (*types.GenesisState, error) {
	out := &types.GenesisState{Names: []types.Name{}, Params: k.GetParams(ctx)}
	store := k.storeService.OpenKVStore(ctx)
	it, err := store.Iterator(types.NamePrefix, storetypes.PrefixEndBytes(types.NamePrefix))
	if err != nil {
		return nil, err
	}
	defer it.Close()
	for ; it.Valid(); it.Next() {
		var item types.Name
		if err := k.cdc.Unmarshal(it.Value(), &item); err != nil {
			return nil, err
		}
		out.Names = append(out.Names, item)
	}
	return out, nil
}
