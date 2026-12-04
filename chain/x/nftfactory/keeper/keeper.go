package keeper

import (
	"fmt"

	"cosmossdk.io/core/store"
	"github.com/cosmos/cosmos-sdk/codec"
	storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/gogoproto/proto"

	"github.com/mabed/mabed/x/nftfactory/types"
)

// Keeper owns NFT collections, tokens and their ownership index.
type Keeper struct {
	cdc          codec.BinaryCodec
	storeService store.KVStoreService
	appsKeeper   types.AppsKeeper
	authority    string
}

func NewKeeper(cdc codec.BinaryCodec, storeService store.KVStoreService, appsKeeper types.AppsKeeper, authority string) Keeper {
	return Keeper{cdc: cdc, storeService: storeService, appsKeeper: appsKeeper, authority: authority}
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

func classInfoKey(classID string) []byte {
	return joinKey(types.ClassInfoPrefix, []byte(classID))
}

func nftKey(classID, nftID string) []byte {
	return joinKey(types.NFTPrefix, []byte(classID), []byte{0x00}, []byte(nftID))
}

func classNFTPrefix(classID string) []byte {
	return joinKey(types.NFTPrefix, []byte(classID), []byte{0x00})
}

func ownerKey(owner sdk.AccAddress, classID, nftID string) []byte {
	return joinKey(types.OwnerIndexPrefix, owner, []byte{0x00}, []byte(classID), []byte{0x00}, []byte(nftID))
}

func ownerPrefix(owner sdk.AccAddress, classID string) []byte {
	return joinKey(types.OwnerIndexPrefix, owner, []byte{0x00}, []byte(classID), []byte{0x00})
}

// ---------------------------------------------------------------------------
// collections
// ---------------------------------------------------------------------------

func (k Keeper) GetClassInfo(ctx sdk.Context, classID string) (types.ClassInfo, bool) {
	var info types.ClassInfo
	found, err := k.get(ctx, classInfoKey(classID), &info)
	if err != nil {
		panic(fmt.Sprintf("nftfactory: failed to read collection %s: %v", classID, err))
	}
	return info, found
}

func (k Keeper) SetClassInfo(ctx sdk.Context, info types.ClassInfo) {
	if err := k.set(ctx, classInfoKey(info.ClassId), &info); err != nil {
		panic(fmt.Sprintf("nftfactory: failed to write collection %s: %v", info.ClassId, err))
	}
	indexKey := joinKey(types.CreatorIndexPrefix, info.Creator, []byte{0x00}, []byte(info.ClassId))
	if err := k.storeService.OpenKVStore(ctx).Set(indexKey, []byte{1}); err != nil {
		panic(fmt.Sprintf("nftfactory: failed to index collection %s: %v", info.ClassId, err))
	}
}

func (k Keeper) ClassesByCreator(ctx sdk.Context, creator sdk.AccAddress) ([]types.ClassInfo, error) {
	prefix := joinKey(types.CreatorIndexPrefix, creator, []byte{0x00})
	store := k.storeService.OpenKVStore(ctx)
	it, err := store.Iterator(prefix, storetypes.PrefixEndBytes(prefix))
	if err != nil {
		return nil, err
	}
	defer it.Close()

	var out []types.ClassInfo
	for ; it.Valid(); it.Next() {
		classID := string(it.Key()[len(prefix):])
		info, found := k.GetClassInfo(ctx, classID)
		if found {
			out = append(out, info)
		}
	}
	return out, nil
}

// CreateClass registers a new collection.
func (k Keeper) CreateClass(ctx sdk.Context, creator sdk.AccAddress, subdenom, name, symbol, description, uri, uriHash string, admin sdk.AccAddress, appID string) (string, error) {
	if appID != "" {
		if k.appsKeeper == nil {
			return "", types.ErrInvalidClassID.Wrap("app namespaces are not enabled")
		}
		if err := k.appsKeeper.Authorize(ctx, creator, appID); err != nil {
			return "", err
		}
	}
	params := k.GetParams(ctx)
	if err := types.ValidateSubdenom(subdenom, params); err != nil {
		return "", err
	}
	if err := types.ValidateClassMetadata(name, symbol, description, uri, uriHash, params); err != nil {
		return "", err
	}
	if len(admin) == 0 {
		admin = creator
	}
	classID := types.ClassIDFor(creator, subdenom)
	if len(classID) > types.MaxClassIDLength {
		return "", types.ErrInvalidClassID.Wrap("resulting collection id is too long")
	}
	if _, found := k.GetClassInfo(ctx, classID); found {
		return "", types.ErrClassExists.Wrap(classID)
	}

	info := types.ClassInfo{
		ClassId:     classID,
		Subdenom:    subdenom,
		Creator:     creator,
		Admin:       admin,
		Name:        name,
		Symbol:      symbol,
		Description: description,
		Uri:         uri,
		UriHash:     uriHash,
		CreatedAt:   ctx.BlockTime().Unix(),
		Mintable:    true,
		AppId:       appID,
	}
	k.SetClassInfo(ctx, info)
	if appID != "" {
		if err := k.appsKeeper.OnClassCreated(ctx, appID); err != nil {
			return "", err
		}
	}

	ctx.EventManager().EmitEvent(sdk.NewEvent(
		"mabed.nftfactory.v1.class_created",
		sdk.NewAttribute("class_id", classID),
		sdk.NewAttribute("creator", creator.String()),
		sdk.NewAttribute("admin", admin.String()),
		sdk.NewAttribute("symbol", symbol),
	))
	return classID, nil
}

// ---------------------------------------------------------------------------
// nfts
// ---------------------------------------------------------------------------

func (k Keeper) GetNFT(ctx sdk.Context, classID, nftID string) (types.NFTRecord, bool) {
	var record types.NFTRecord
	found, err := k.get(ctx, nftKey(classID, nftID), &record)
	if err != nil {
		panic(fmt.Sprintf("nftfactory: failed to read nft %s/%s: %v", classID, nftID, err))
	}
	return record, found
}

func (k Keeper) setNFT(ctx sdk.Context, record types.NFTRecord) error {
	return k.set(ctx, nftKey(record.ClassId, record.NftId), &record)
}

func (k Keeper) setOwnerIndex(ctx sdk.Context, record types.NFTRecord) error {
	return k.storeService.OpenKVStore(ctx).Set(ownerKey(record.Owner, record.ClassId, record.NftId), []byte{1})
}

func (k Keeper) deleteOwnerIndex(ctx sdk.Context, record types.NFTRecord) error {
	return k.del(ctx, ownerKey(record.Owner, record.ClassId, record.NftId))
}

func (k Keeper) MintNFT(ctx sdk.Context, authority sdk.AccAddress, classID, nftID, uri, uriHash string, recipient sdk.AccAddress) error {
	info, err := k.authorize(ctx, authority, classID)
	if err != nil {
		return err
	}
	if !info.Mintable {
		return types.ErrUnauthorized.Wrap("collection is not mintable")
	}
	params := k.GetParams(ctx)
	if err := types.ValidateNFTID(nftID, params); err != nil {
		return err
	}
	if len(uri) > int(params.MaxUriLength) {
		return types.ErrInvalidMetadata.Wrap("uri is too long")
	}
	if _, found := k.GetNFT(ctx, classID, nftID); found {
		return types.ErrNFTExists.Wrap(classID + "/" + nftID)
	}

	record := types.NFTRecord{
		ClassId:  classID,
		NftId:    nftID,
		Uri:      uri,
		UriHash:  uriHash,
		Owner:    recipient,
		MintedAt: ctx.BlockTime().Unix(),
	}
	if err := k.setNFT(ctx, record); err != nil {
		return err
	}
	if err := k.setOwnerIndex(ctx, record); err != nil {
		return err
	}

	ctx.EventManager().EmitEvent(sdk.NewEvent(
		"mabed.nftfactory.v1.nft_minted",
		sdk.NewAttribute("class_id", classID),
		sdk.NewAttribute("nft_id", nftID),
		sdk.NewAttribute("recipient", recipient.String()),
	))
	return nil
}

func (k Keeper) BurnNFT(ctx sdk.Context, authority sdk.AccAddress, classID, nftID string) error {
	info, found := k.GetClassInfo(ctx, classID)
	if !found {
		return types.ErrClassNotFound.Wrap(classID)
	}
	record, found := k.GetNFT(ctx, classID, nftID)
	if !found {
		return types.ErrNFTNotFound.Wrap(nftID)
	}
	if !info.Admin.Equals(authority) && !record.Owner.Equals(authority) {
		return types.ErrUnauthorized.Wrap("only the admin or the owner can burn this nft")
	}
	if err := k.del(ctx, nftKey(classID, nftID)); err != nil {
		return err
	}
	if err := k.deleteOwnerIndex(ctx, record); err != nil {
		return err
	}

	ctx.EventManager().EmitEvent(sdk.NewEvent(
		"mabed.nftfactory.v1.nft_burned",
		sdk.NewAttribute("class_id", classID),
		sdk.NewAttribute("nft_id", nftID),
		sdk.NewAttribute("owner", record.Owner.String()),
	))
	return nil
}

func (k Keeper) TransferNFT(ctx sdk.Context, authority sdk.AccAddress, classID, nftID string, recipient sdk.AccAddress) error {
	if _, found := k.GetClassInfo(ctx, classID); !found {
		return types.ErrClassNotFound.Wrap(classID)
	}
	record, found := k.GetNFT(ctx, classID, nftID)
	if !found {
		return types.ErrNFTNotFound.Wrap(nftID)
	}
	if !record.Owner.Equals(authority) {
		return types.ErrUnauthorized.Wrap("only the owner can transfer this nft")
	}
	if err := k.deleteOwnerIndex(ctx, record); err != nil {
		return err
	}
	oldOwner := record.Owner
	record.Owner = recipient
	if err := k.setNFT(ctx, record); err != nil {
		return err
	}
	if err := k.setOwnerIndex(ctx, record); err != nil {
		return err
	}

	ctx.EventManager().EmitEvent(sdk.NewEvent(
		"mabed.nftfactory.v1.nft_transferred",
		sdk.NewAttribute("class_id", classID),
		sdk.NewAttribute("nft_id", nftID),
		sdk.NewAttribute("from", oldOwner.String()),
		sdk.NewAttribute("to", recipient.String()),
	))
	return nil
}

func (k Keeper) authorize(ctx sdk.Context, authority sdk.AccAddress, classID string) (types.ClassInfo, error) {
	info, found := k.GetClassInfo(ctx, classID)
	if !found {
		return types.ClassInfo{}, types.ErrClassNotFound.Wrap(classID)
	}
	if !info.Admin.Equals(authority) {
		return types.ClassInfo{}, types.ErrUnauthorized.Wrapf("%s is not the admin of %s", authority, classID)
	}
	return info, nil
}

func (k Keeper) NFTsByClass(ctx sdk.Context, classID string) ([]types.NFTRecord, error) {
	prefix := classNFTPrefix(classID)
	store := k.storeService.OpenKVStore(ctx)
	it, err := store.Iterator(prefix, storetypes.PrefixEndBytes(prefix))
	if err != nil {
		return nil, err
	}
	defer it.Close()

	var out []types.NFTRecord
	for ; it.Valid(); it.Next() {
		var record types.NFTRecord
		if err := k.cdc.Unmarshal(it.Value(), &record); err != nil {
			return nil, err
		}
		out = append(out, record)
	}
	return out, nil
}

func (k Keeper) NFTsByOwner(ctx sdk.Context, classID string, owner sdk.AccAddress) ([]types.NFTRecord, error) {
	prefix := ownerPrefix(owner, classID)
	store := k.storeService.OpenKVStore(ctx)
	it, err := store.Iterator(prefix, storetypes.PrefixEndBytes(prefix))
	if err != nil {
		return nil, err
	}
	defer it.Close()

	var out []types.NFTRecord
	for ; it.Valid(); it.Next() {
		nftID := string(it.Key()[len(prefix):])
		record, found := k.GetNFT(ctx, classID, nftID)
		if found {
			out = append(out, record)
		}
	}
	return out, nil
}

// ---------------------------------------------------------------------------
// params and genesis
// ---------------------------------------------------------------------------

func (k Keeper) GetParams(ctx sdk.Context) types.Params {
	var p types.Params
	found, err := k.get(ctx, types.ParamsKey, &p)
	if err != nil {
		panic(fmt.Sprintf("nftfactory: failed to read params: %v", err))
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
	for _, info := range gs.Classes {
		k.SetClassInfo(ctx, info)
	}
	for _, record := range gs.Nfts {
		if err := k.setNFT(ctx, record); err != nil {
			return err
		}
		if err := k.setOwnerIndex(ctx, record); err != nil {
			return err
		}
	}
	return nil
}

func (k Keeper) ExportGenesis(ctx sdk.Context) (*types.GenesisState, error) {
	gs := &types.GenesisState{
		Classes: []types.ClassInfo{},
		Nfts:    []types.NFTRecord{},
		Params:  k.GetParams(ctx),
	}
	store := k.storeService.OpenKVStore(ctx)

	classIt, err := store.Iterator(types.ClassInfoPrefix, storetypes.PrefixEndBytes(types.ClassInfoPrefix))
	if err != nil {
		return nil, err
	}
	for ; classIt.Valid(); classIt.Next() {
		var info types.ClassInfo
		if err := k.cdc.Unmarshal(classIt.Value(), &info); err != nil {
			classIt.Close()
			return nil, err
		}
		gs.Classes = append(gs.Classes, info)
	}
	if err := classIt.Close(); err != nil {
		return nil, err
	}

	nftIt, err := store.Iterator(types.NFTPrefix, storetypes.PrefixEndBytes(types.NFTPrefix))
	if err != nil {
		return nil, err
	}
	defer nftIt.Close()
	for ; nftIt.Valid(); nftIt.Next() {
		var record types.NFTRecord
		if err := k.cdc.Unmarshal(nftIt.Value(), &record); err != nil {
			return nil, err
		}
		gs.Nfts = append(gs.Nfts, record)
	}
	return gs, nil
}
