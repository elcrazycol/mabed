package keeper

import (
	"context"
	"fmt"
	"strings"

	"cosmossdk.io/core/store"
	"github.com/cosmos/cosmos-sdk/codec"
	storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
	"github.com/cosmos/gogoproto/proto"

	"github.com/mabed/mabed/x/tokenfactory/types"
)

// Keeper owns the token registry, issuance and per-token freezes.
type Keeper struct {
	cdc          codec.BinaryCodec
	storeService store.KVStoreService
	bankKeeper   types.BankKeeper
	appsKeeper   types.AppsKeeper
	authority    string
}

func NewKeeper(cdc codec.BinaryCodec, storeService store.KVStoreService, bankKeeper types.BankKeeper, appsKeeper types.AppsKeeper, authority string) Keeper {
	if bankKeeper == nil {
		panic("tokenfactory: bank keeper is required")
	}
	return Keeper{cdc: cdc, storeService: storeService, bankKeeper: bankKeeper, appsKeeper: appsKeeper, authority: authority}
}

// ---------------------------------------------------------------------------
// store helpers
// ---------------------------------------------------------------------------

func joinKey(parts ...[]byte) []byte {
	size := 0
	for _, p := range parts {
		size += len(p)
	}
	out := make([]byte, 0, size)
	for _, p := range parts {
		out = append(out, p...)
	}
	return out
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

func (k Keeper) del(ctx sdk.Context, key []byte) error {
	return k.storeService.OpenKVStore(ctx).Delete(key)
}

// ---------------------------------------------------------------------------
// registry
// ---------------------------------------------------------------------------

func (k Keeper) GetDenom(ctx sdk.Context, denom string) (types.DenomInfo, bool) {
	var info types.DenomInfo
	found, err := k.get(ctx, joinKey(types.DenomInfoPrefix, []byte(denom)), &info)
	if err != nil {
		panic(fmt.Sprintf("tokenfactory: failed to read denom %s: %v", denom, err))
	}
	return info, found
}

func (k Keeper) mustGetDenom(ctx sdk.Context, denom string) types.DenomInfo {
	info, found := k.GetDenom(ctx, denom)
	if !found {
		panic(fmt.Sprintf("tokenfactory: denom %s not found", denom))
	}
	return info
}

func (k Keeper) SetDenom(ctx sdk.Context, info types.DenomInfo) {
	if err := k.set(ctx, joinKey(types.DenomInfoPrefix, []byte(info.Denom)), &info); err != nil {
		panic(fmt.Sprintf("tokenfactory: failed to write denom %s: %v", info.Denom, err))
	}
	indexKey := joinKey(types.CreatorIndexPrefix, info.Creator, []byte("/"), []byte(info.Denom))
	store := k.storeService.OpenKVStore(ctx)
	if err := store.Set(indexKey, []byte{1}); err != nil {
		panic(fmt.Sprintf("tokenfactory: failed to index denom %s: %v", info.Denom, err))
	}
}

func (k Keeper) DenomsByCreator(ctx sdk.Context, creator sdk.AccAddress) ([]types.DenomInfo, error) {
	prefix := joinKey(types.CreatorIndexPrefix, creator, []byte("/"))
	store := k.storeService.OpenKVStore(ctx)
	it, err := store.Iterator(prefix, storetypes.PrefixEndBytes(prefix))
	if err != nil {
		return nil, err
	}
	defer it.Close()

	var out []types.DenomInfo
	for ; it.Valid(); it.Next() {
		denom := strings.TrimPrefix(string(it.Key()), string(prefix))
		info, found := k.GetDenom(ctx, denom)
		if found {
			out = append(out, info)
		}
	}
	return out, nil
}

// CreateDenom registers a new app token, sets bank metadata so wallets and the
// fee policy can understand its decimals, and returns the full denom.
func (k Keeper) CreateDenom(ctx sdk.Context, creator sdk.AccAddress, subdenom, name, symbol, description, uri string, decimals uint32, admin sdk.AccAddress, appID string) (string, error) {
	if appID != "" {
		if k.appsKeeper == nil {
			return "", types.ErrInvalidDenom.Wrap("app namespaces are not enabled")
		}
		if err := k.appsKeeper.Authorize(ctx, creator, appID); err != nil {
			return "", err
		}
	}
	params := k.GetParams(ctx)
	if err := types.ValidateSubdenom(subdenom, params); err != nil {
		return "", err
	}
	if err := types.ValidateMetadata(name, symbol, description, uri, decimals, params); err != nil {
		return "", err
	}
	if len(admin) == 0 {
		admin = creator
	}
	denom := types.DenomFor(creator, subdenom)
	if len(denom) > types.MaxDenomLength {
		return "", types.ErrInvalidDenom.Wrap("resulting denom is too long")
	}
	if _, found := k.GetDenom(ctx, denom); found {
		return "", types.ErrDenomExists.Wrap(denom)
	}

	units := []*banktypes.DenomUnit{{Denom: denom, Exponent: 0}}
	display := denom
	if decimals > 0 {
		display = subdenom
		units = append(units, &banktypes.DenomUnit{Denom: display, Exponent: decimals})
	}
	k.bankKeeper.SetDenomMetaData(ctx, banktypes.Metadata{
		Description: description,
		DenomUnits:  units,
		Base:        denom,
		Display:     display,
		Name:        name,
		Symbol:      symbol,
		URI:         uri,
	})

	info := types.DenomInfo{
		Denom:       denom,
		Subdenom:    subdenom,
		Admin:       admin,
		Creator:     creator,
		Name:        name,
		Symbol:      symbol,
		Decimals:    decimals,
		Description: description,
		Uri:         uri,
		CreatedAt:   ctx.BlockTime().Unix(),
		Mintable:    true,
		Burnable:    true,
		AppId:       appID,
	}
	k.SetDenom(ctx, info)
	if appID != "" {
		if err := k.appsKeeper.OnDenomCreated(ctx, appID); err != nil {
			return "", err
		}
	}

	ctx.EventManager().EmitEvent(sdk.NewEvent(
		"mabed.tokenfactory.v1.denom_created",
		sdk.NewAttribute("denom", denom),
		sdk.NewAttribute("creator", creator.String()),
		sdk.NewAttribute("admin", admin.String()),
		sdk.NewAttribute("symbol", symbol),
		sdk.NewAttribute("decimals", fmt.Sprintf("%d", decimals)),
	))
	return denom, nil
}

// Mint issues new tokens. Only the token admin may mint.
func (k Keeper) Mint(ctx sdk.Context, authority sdk.AccAddress, denom string, amount sdk.Coin, recipient sdk.AccAddress) error {
	info, err := k.authorize(ctx, authority, denom)
	if err != nil {
		return err
	}
	if !info.Mintable {
		return types.ErrUnauthorized.Wrap("token is not mintable")
	}
	if amount.Denom != denom || !amount.IsValid() || !amount.IsPositive() {
		return types.ErrInvalidAmount.Wrap("amount must be positive and in the token denom")
	}
	coins := sdk.NewCoins(amount)
	if err := k.bankKeeper.MintCoins(ctx, types.ModuleName, coins); err != nil {
		return err
	}
	if err := k.bankKeeper.SendCoinsFromModuleToAccount(ctx, types.ModuleName, recipient, coins); err != nil {
		return err
	}

	ctx.EventManager().EmitEvent(sdk.NewEvent(
		"mabed.tokenfactory.v1.mint",
		sdk.NewAttribute("denom", denom),
		sdk.NewAttribute("amount", amount.String()),
		sdk.NewAttribute("recipient", recipient.String()),
		sdk.NewAttribute("admin", authority.String()),
	))
	return nil
}

// Burn destroys tokens. Only the token admin may burn.
func (k Keeper) Burn(ctx sdk.Context, authority sdk.AccAddress, denom string, amount sdk.Coin, from sdk.AccAddress) error {
	info, err := k.authorize(ctx, authority, denom)
	if err != nil {
		return err
	}
	if !info.Burnable {
		return types.ErrUnauthorized.Wrap("token is not burnable")
	}
	if amount.Denom != denom || !amount.IsValid() || !amount.IsPositive() {
		return types.ErrInvalidAmount.Wrap("amount must be positive and in the token denom")
	}
	coins := sdk.NewCoins(amount)
	if err := k.bankKeeper.SendCoinsFromAccountToModule(ctx, from, types.ModuleName, coins); err != nil {
		return err
	}
	if err := k.bankKeeper.BurnCoins(ctx, types.ModuleName, coins); err != nil {
		return err
	}

	ctx.EventManager().EmitEvent(sdk.NewEvent(
		"mabed.tokenfactory.v1.burn",
		sdk.NewAttribute("denom", denom),
		sdk.NewAttribute("amount", amount.String()),
		sdk.NewAttribute("from", from.String()),
		sdk.NewAttribute("admin", authority.String()),
	))
	return nil
}

func (k Keeper) ChangeAdmin(ctx sdk.Context, authority sdk.AccAddress, denom string, newAdmin sdk.AccAddress) error {
	info, err := k.authorize(ctx, authority, denom)
	if err != nil {
		return err
	}
	if newAdmin.Empty() {
		return types.ErrUnauthorized.Wrap("new admin is required")
	}
	info.Admin = newAdmin
	k.SetDenom(ctx, info)

	ctx.EventManager().EmitEvent(sdk.NewEvent(
		"mabed.tokenfactory.v1.admin_changed",
		sdk.NewAttribute("denom", denom),
		sdk.NewAttribute("admin", newAdmin.String()),
	))
	return nil
}

func (k Keeper) authorize(ctx sdk.Context, authority sdk.AccAddress, denom string) (types.DenomInfo, error) {
	info, found := k.GetDenom(ctx, denom)
	if !found {
		return types.DenomInfo{}, types.ErrDenomNotFound.Wrap(denom)
	}
	if !info.Admin.Equals(authority) {
		return types.DenomInfo{}, types.ErrUnauthorized.Wrapf("%s is not the admin of %s", authority, denom)
	}
	return info, nil
}

// ---------------------------------------------------------------------------
// freezes
// ---------------------------------------------------------------------------

func freezeKey(denom string, account sdk.AccAddress) []byte {
	// 0x00 cannot appear in a denom, and the account suffix is fixed at 20
	// bytes, so the key is unambiguous without length prefixes.
	return joinKey(types.FreezePrefix, []byte(denom), []byte{0x00}, account)
}

func freezePrefix(denom string) []byte {
	return joinKey(types.FreezePrefix, []byte(denom), []byte{0x00})
}

func (k Keeper) IsFrozen(ctx sdk.Context, denom string, account sdk.AccAddress) bool {
	store := k.storeService.OpenKVStore(ctx)
	found, err := store.Has(freezeKey(denom, account))
	if err != nil {
		panic(fmt.Sprintf("tokenfactory: failed to read freeze: %v", err))
	}
	return found
}

func (k Keeper) Freeze(ctx sdk.Context, authority sdk.AccAddress, denom string, account sdk.AccAddress, frozen bool) error {
	if _, err := k.authorize(ctx, authority, denom); err != nil {
		return err
	}
	store := k.storeService.OpenKVStore(ctx)
	key := freezeKey(denom, account)
	if frozen {
		if err := store.Set(key, []byte{1}); err != nil {
			return err
		}
	} else {
		if err := store.Delete(key); err != nil {
			return err
		}
	}

	ctx.EventManager().EmitEvent(sdk.NewEvent(
		"mabed.tokenfactory.v1.freeze",
		sdk.NewAttribute("denom", denom),
		sdk.NewAttribute("account", account.String()),
		sdk.NewAttribute("frozen", fmt.Sprintf("%t", frozen)),
	))
	return nil
}

func (k Keeper) FrozenAccounts(ctx sdk.Context, denom string) ([][]byte, error) {
	prefix := freezePrefix(denom)
	store := k.storeService.OpenKVStore(ctx)
	it, err := store.Iterator(prefix, storetypes.PrefixEndBytes(prefix))
	if err != nil {
		return nil, err
	}
	defer it.Close()

	var out [][]byte
	for ; it.Valid(); it.Next() {
		account := append([]byte{}, it.Key()[len(prefix):]...)
		out = append(out, account)
	}
	return out, nil
}

// SendRestriction blocks transfers of factory tokens to or from a frozen
// account. It is appended to the bank keeper's restriction chain.
func (k Keeper) SendRestriction(ctx context.Context, from, to sdk.AccAddress, amt sdk.Coins) (sdk.AccAddress, error) {
	sdkCtx := sdk.UnwrapSDKContext(ctx)
	for _, coin := range amt {
		if !strings.HasPrefix(coin.Denom, types.DenomPrefix) {
			continue
		}
		if len(from) > 0 && k.IsFrozen(sdkCtx, coin.Denom, from) {
			return to, types.ErrAccountFrozen.Wrapf("sender %s is frozen for %s", from, coin.Denom)
		}
		if len(to) > 0 && k.IsFrozen(sdkCtx, coin.Denom, to) {
			return to, types.ErrAccountFrozen.Wrapf("recipient %s is frozen for %s", to, coin.Denom)
		}
	}
	return to, nil
}

// ---------------------------------------------------------------------------
// params and genesis
// ---------------------------------------------------------------------------

func (k Keeper) GetParams(ctx sdk.Context) types.Params {
	var p types.Params
	found, err := k.get(ctx, types.ParamsKey, &p)
	if err != nil {
		panic(fmt.Sprintf("tokenfactory: failed to read params: %v", err))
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
	for _, info := range gs.Denoms {
		k.SetDenom(ctx, info)
	}
	for _, freeze := range gs.Freezes {
		store := k.storeService.OpenKVStore(ctx)
		if err := store.Set(freezeKey(freeze.Denom, freeze.Account), []byte{1}); err != nil {
			return err
		}
	}
	return nil
}

func (k Keeper) ExportGenesis(ctx sdk.Context) (*types.GenesisState, error) {
	gs := &types.GenesisState{
		Params:  k.GetParams(ctx),
		Denoms:  []types.DenomInfo{},
		Freezes: []types.FreezeEntry{},
	}

	store := k.storeService.OpenKVStore(ctx)
	it, err := store.Iterator(types.DenomInfoPrefix, storetypes.PrefixEndBytes(types.DenomInfoPrefix))
	if err != nil {
		return nil, err
	}
	for ; it.Valid(); it.Next() {
		var info types.DenomInfo
		if err := k.cdc.Unmarshal(it.Value(), &info); err != nil {
			it.Close()
			return nil, err
		}
		gs.Denoms = append(gs.Denoms, info)
	}
	if err := it.Close(); err != nil {
		return nil, err
	}

	freezeIt, err := store.Iterator(types.FreezePrefix, storetypes.PrefixEndBytes(types.FreezePrefix))
	if err != nil {
		return nil, err
	}
	defer freezeIt.Close()
	for ; freezeIt.Valid(); freezeIt.Next() {
		key := freezeIt.Key()
		// prefix | denom | 0x00 | account(20)
		sep := len(key) - 21
		if sep < len(types.FreezePrefix) || key[sep] != 0x00 {
			continue
		}
		gs.Freezes = append(gs.Freezes, types.FreezeEntry{
			Denom:   string(key[len(types.FreezePrefix):sep]),
			Account: sdk.AccAddress(append([]byte{}, key[sep+1:]...)),
		})
	}
	return gs, nil
}
