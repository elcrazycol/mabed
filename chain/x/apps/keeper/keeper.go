package keeper

import (
	"fmt"
	"sort"

	"cosmossdk.io/core/store"
	"github.com/cosmos/cosmos-sdk/codec"
	storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/gogoproto/proto"

	"github.com/mabed/mabed/x/apps/types"
)

// Keeper stores app namespaces and enforces their quotas.
type Keeper struct {
	cdc          codec.BinaryCodec
	storeService store.KVStoreService
	authority    string
}

func NewKeeper(cdc codec.BinaryCodec, storeService store.KVStoreService, authority string) Keeper {
	return Keeper{cdc: cdc, storeService: storeService, authority: authority}
}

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

func (k Keeper) GetApp(ctx sdk.Context, appID string) (types.App, bool) {
	var app types.App
	found, err := k.get(ctx, joinKey(types.AppPrefix, []byte(appID)), &app)
	if err != nil {
		panic(fmt.Sprintf("apps: failed to read app %s: %v", appID, err))
	}
	return app, found
}

func (k Keeper) SetApp(ctx sdk.Context, app types.App) {
	if err := k.set(ctx, joinKey(types.AppPrefix, []byte(app.AppId)), &app); err != nil {
		panic(fmt.Sprintf("apps: failed to write app %s: %v", app.AppId, err))
	}
	indexKey := joinKey(types.OwnerIndexPrefix, app.Owner, []byte{0x00}, []byte(app.AppId))
	if err := k.storeService.OpenKVStore(ctx).Set(indexKey, []byte{1}); err != nil {
		panic(fmt.Sprintf("apps: failed to index app %s: %v", app.AppId, err))
	}
}

func (k Keeper) AppsByOwner(ctx sdk.Context, owner sdk.AccAddress) ([]types.App, error) {
	prefix := joinKey(types.OwnerIndexPrefix, owner, []byte{0x00})
	store := k.storeService.OpenKVStore(ctx)
	it, err := store.Iterator(prefix, storetypes.PrefixEndBytes(prefix))
	if err != nil {
		return nil, err
	}
	defer it.Close()

	var out []types.App
	for ; it.Valid(); it.Next() {
		appID := string(it.Key()[len(prefix):])
		if app, found := k.GetApp(ctx, appID); found {
			out = append(out, app)
		}
	}
	return out, nil
}

func (k Keeper) AllApps(ctx sdk.Context, status types.AppStatus) ([]types.App, error) {
	store := k.storeService.OpenKVStore(ctx)
	it, err := store.Iterator(types.AppPrefix, storetypes.PrefixEndBytes(types.AppPrefix))
	if err != nil {
		return nil, err
	}
	defer it.Close()

	var out []types.App
	for ; it.Valid(); it.Next() {
		var app types.App
		if err := k.cdc.Unmarshal(it.Value(), &app); err != nil {
			return nil, err
		}
		if status != types.APP_STATUS_UNSPECIFIED && app.Status != status {
			continue
		}
		out = append(out, app)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].AppId < out[j].AppId })
	return out, nil
}

func (k Keeper) CreateApp(ctx sdk.Context, owner sdk.AccAddress, slug, name, description, uri string) (string, error) {
	params := k.GetParams(ctx)
	if err := types.ValidateSlug(slug, params); err != nil {
		return "", err
	}
	if err := types.ValidateMetadata(name, description, uri, params); err != nil {
		return "", err
	}
	appID := types.AppIDFor(owner, slug)
	if len(appID) > types.MaxAppIDLength {
		return "", types.ErrInvalidAppID.Wrap("resulting app id is too long")
	}
	if _, found := k.GetApp(ctx, appID); found {
		return "", types.ErrAppExists.Wrap(appID)
	}
	apps, err := k.AppsByOwner(ctx, owner)
	if err != nil {
		return "", err
	}
	if len(apps) >= int(params.MaxAppsPerOwner) {
		return "", types.ErrTooManyApps.Wrapf("at most %d apps per owner", params.MaxAppsPerOwner)
	}

	app := types.App{
		AppId:       appID,
		Slug:        slug,
		Owner:       owner,
		Name:        name,
		Description: description,
		Uri:         uri,
		CreatedAt:   ctx.BlockTime().Unix(),
		Status:      types.APP_STATUS_ACTIVE,
	}
	k.SetApp(ctx, app)

	ctx.EventManager().EmitEvent(sdk.NewEvent(
		"mabed.apps.v1.app_created",
		sdk.NewAttribute("app_id", appID),
		sdk.NewAttribute("owner", owner.String()),
		sdk.NewAttribute("slug", slug),
	))
	return appID, nil
}

func (k Keeper) UpdateApp(ctx sdk.Context, owner sdk.AccAddress, appID, name, description, uri string) error {
	app, found := k.GetApp(ctx, appID)
	if !found {
		return types.ErrAppNotFound.Wrap(appID)
	}
	if !app.Owner.Equals(owner) {
		return types.ErrUnauthorized.Wrapf("%s does not own %s", owner, appID)
	}
	if err := types.ValidateMetadata(name, description, uri, k.GetParams(ctx)); err != nil {
		return err
	}
	app.Name = name
	app.Description = description
	app.Uri = uri
	k.SetApp(ctx, app)

	ctx.EventManager().EmitEvent(sdk.NewEvent(
		"mabed.apps.v1.app_updated",
		sdk.NewAttribute("app_id", appID),
	))
	return nil
}

func (k Keeper) operator(ctx sdk.Context) sdk.AccAddress {
	params := k.GetParams(ctx)
	if params.Operator != "" {
		addr, err := sdk.AccAddressFromBech32(params.Operator)
		if err == nil {
			return addr
		}
	}
	addr, _ := sdk.AccAddressFromBech32(k.authority)
	return addr
}

func (k Keeper) SetAppStatus(ctx sdk.Context, authority sdk.AccAddress, appID string, status types.AppStatus) error {
	if !authority.Equals(k.operator(ctx)) {
		return types.ErrUnauthorized.Wrapf("%s is not the app operator", authority)
	}
	app, found := k.GetApp(ctx, appID)
	if !found {
		return types.ErrAppNotFound.Wrap(appID)
	}
	app.Status = status
	k.SetApp(ctx, app)

	ctx.EventManager().EmitEvent(sdk.NewEvent(
		"mabed.apps.v1.app_status",
		sdk.NewAttribute("app_id", appID),
		sdk.NewAttribute("status", status.String()),
	))
	return nil
}

// Authorize checks that owner may create assets under appID.
func (k Keeper) Authorize(ctx sdk.Context, owner sdk.AccAddress, appID string) error {
	app, found := k.GetApp(ctx, appID)
	if !found {
		return types.ErrAppNotFound.Wrap(appID)
	}
	if !app.Owner.Equals(owner) {
		return types.ErrUnauthorized.Wrapf("%s does not own %s", owner, appID)
	}
	if app.Status != types.APP_STATUS_ACTIVE {
		return types.ErrAppFrozen.Wrap(appID)
	}
	return nil
}

// OnDenomCreated increments the token counter and enforces the quota.
func (k Keeper) OnDenomCreated(ctx sdk.Context, appID string) error {
	app, found := k.GetApp(ctx, appID)
	if !found {
		return types.ErrAppNotFound.Wrap(appID)
	}
	if app.DenomCount >= k.GetParams(ctx).MaxDenomsPerApp {
		return types.ErrQuotaExceeded.Wrapf("at most %d tokens per app", k.GetParams(ctx).MaxDenomsPerApp)
	}
	app.DenomCount++
	k.SetApp(ctx, app)
	return nil
}

// OnClassCreated increments the collection counter and enforces the quota.
func (k Keeper) OnClassCreated(ctx sdk.Context, appID string) error {
	app, found := k.GetApp(ctx, appID)
	if !found {
		return types.ErrAppNotFound.Wrap(appID)
	}
	if app.ClassCount >= k.GetParams(ctx).MaxClassesPerApp {
		return types.ErrQuotaExceeded.Wrapf("at most %d collections per app", k.GetParams(ctx).MaxClassesPerApp)
	}
	app.ClassCount++
	k.SetApp(ctx, app)
	return nil
}

func (k Keeper) GetParams(ctx sdk.Context) types.Params {
	var p types.Params
	found, err := k.get(ctx, types.ParamsKey, &p)
	if err != nil {
		panic(fmt.Sprintf("apps: failed to read params: %v", err))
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
	for _, app := range gs.Apps {
		k.SetApp(ctx, app)
	}
	return nil
}

func (k Keeper) ExportGenesis(ctx sdk.Context) (*types.GenesisState, error) {
	gs := &types.GenesisState{Apps: []types.App{}, Params: k.GetParams(ctx)}
	store := k.storeService.OpenKVStore(ctx)
	it, err := store.Iterator(types.AppPrefix, storetypes.PrefixEndBytes(types.AppPrefix))
	if err != nil {
		return nil, err
	}
	defer it.Close()
	for ; it.Valid(); it.Next() {
		var app types.App
		if err := k.cdc.Unmarshal(it.Value(), &app); err != nil {
			return nil, err
		}
		gs.Apps = append(gs.Apps, app)
	}
	return gs, nil
}
