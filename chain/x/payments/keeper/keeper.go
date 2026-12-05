package keeper

import (
	"fmt"

	"cosmossdk.io/core/store"
	"github.com/cosmos/cosmos-sdk/codec"
	storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	"github.com/cosmos/gogoproto/proto"

	"github.com/mabed/mabed/x/payments/types"
)

// Keeper moves funds, remembers processed order ids and owns the intent,
// escrow and mandate state machines.
type Keeper struct {
	cdc          codec.BinaryCodec
	storeService store.KVStoreService
	bankKeeper   types.BankKeeper
	authority    string
	// moduleAddress holds funds while an intent or an escrow is open.
	moduleAddress sdk.AccAddress
}

func NewKeeper(cdc codec.BinaryCodec, storeService store.KVStoreService, bankKeeper types.BankKeeper, authority string) Keeper {
	if bankKeeper == nil {
		panic("payments: bank keeper is required")
	}
	return Keeper{
		cdc:           cdc,
		storeService:  storeService,
		bankKeeper:    bankKeeper,
		authority:     authority,
		moduleAddress: authtypes.NewModuleAddress(types.ModuleName),
	}
}

// ModuleAddress is the account that holds funds for open intents and escrows.
func (k Keeper) ModuleAddress() sdk.AccAddress { return k.moduleAddress }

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

// indexedKey is prefix | id, used for singleton records.
func indexedKey(prefix []byte, id string) []byte {
	return joinKey(prefix, []byte(id))
}

func storeKey(prefix, sub []byte) []byte {
	out := make([]byte, 0, len(prefix)+len(sub))
	out = append(out, prefix...)
	return append(out, sub...)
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

func (k Keeper) setIndex(ctx sdk.Context, key []byte) error {
	return k.storeService.OpenKVStore(ctx).Set(key, []byte{1})
}

func (k Keeper) indexIDs(ctx sdk.Context, prefix []byte) ([]string, error) {
	store := k.storeService.OpenKVStore(ctx)
	it, err := store.Iterator(prefix, storetypes.PrefixEndBytes(prefix))
	if err != nil {
		return nil, err
	}
	defer it.Close()

	var ids []string
	for ; it.Valid(); it.Next() {
		ids = append(ids, string(it.Key()[len(prefix):]))
	}
	return ids, nil
}

// orderKey is unambiguous because sender addresses are always 20 bytes.
func orderKey(sender sdk.AccAddress, orderID string) []byte {
	key := make([]byte, 0, len(types.OrderPrefix)+len(sender)+len(orderID))
	key = append(key, types.OrderPrefix...)
	key = append(key, sender...)
	return append(key, orderID...)
}

func (k Keeper) GetOrder(ctx sdk.Context, sender sdk.AccAddress, orderID string) (types.TransferIndex, bool) {
	var idx types.TransferIndex
	found, err := k.get(ctx, orderKey(sender, orderID), &idx)
	if err != nil {
		panic(fmt.Sprintf("payments: failed to read order index: %v", err))
	}
	return idx, found
}

func (k Keeper) HasOrder(ctx sdk.Context, sender sdk.AccAddress, orderID string) bool {
	_, found := k.GetOrder(ctx, sender, orderID)
	return found
}

// Transfer sends coins and records the order id. The order id is the
// idempotency key: a retry with the same id fails instead of double-charging.
func (k Keeper) Transfer(ctx sdk.Context, sender, recipient sdk.AccAddress, amount sdk.Coins, memo, orderID string) (uint64, error) {
	params := k.GetParams(ctx)
	msg := &types.MsgTransfer{
		Sender:    sender,
		Recipient: recipient,
		Amount:    amount,
		Memo:      memo,
		OrderId:   orderID,
	}
	if err := msg.Validate(params); err != nil {
		return 0, err
	}
	if orderID != "" && k.HasOrder(ctx, sender, orderID) {
		return 0, types.ErrOrderIDReused.Wrap(orderID)
	}
	if err := k.bankKeeper.SendCoins(ctx, sender, recipient, amount); err != nil {
		return 0, err
	}

	height := uint64(ctx.BlockHeight())
	if orderID != "" {
		idx := types.TransferIndex{Sender: sender, OrderId: orderID, Height: height}
		if err := k.set(ctx, orderKey(sender, orderID), &idx); err != nil {
			return 0, err
		}
	}

	ctx.EventManager().EmitEvent(sdk.NewEvent(
		"mabed.payments.v1.transfer",
		sdk.NewAttribute("sender", sender.String()),
		sdk.NewAttribute("recipient", recipient.String()),
		sdk.NewAttribute("amount", amount.String()),
		sdk.NewAttribute("memo", memo),
		sdk.NewAttribute("order_id", orderID),
		sdk.NewAttribute("height", fmt.Sprintf("%d", height)),
	))
	return height, nil
}

func (k Keeper) GetParams(ctx sdk.Context) types.Params {
	var p types.Params
	found, err := k.get(ctx, types.ParamsKey, &p)
	if err != nil {
		panic(fmt.Sprintf("payments: failed to read params: %v", err))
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
	for _, intent := range gs.Intents {
		intent := intent
		if err := k.setIntent(ctx, &intent); err != nil {
			return err
		}
	}
	for _, escrow := range gs.Escrows {
		escrow := escrow
		if err := k.setEscrow(ctx, &escrow); err != nil {
			return err
		}
	}
	for _, mandate := range gs.Mandates {
		mandate := mandate
		if err := k.setMandate(ctx, &mandate); err != nil {
			return err
		}
	}
	for _, charge := range gs.MandateCharges {
		charge := charge
		if err := k.set(ctx, chargeKey(charge.MandateId, charge.OrderId), &charge); err != nil {
			return err
		}
	}
	return nil
}

func (k Keeper) ExportGenesis(ctx sdk.Context) *types.GenesisState {
	intents, err := k.AllIntents(ctx)
	if err != nil {
		panic(fmt.Sprintf("payments: export intents: %v", err))
	}
	escrows, err := k.AllEscrows(ctx)
	if err != nil {
		panic(fmt.Sprintf("payments: export escrows: %v", err))
	}
	mandates, err := k.AllMandates(ctx)
	if err != nil {
		panic(fmt.Sprintf("payments: export mandates: %v", err))
	}
	charges, err := k.AllCharges(ctx)
	if err != nil {
		panic(fmt.Sprintf("payments: export charges: %v", err))
	}
	return &types.GenesisState{
		Params:         k.GetParams(ctx),
		Intents:        intents,
		Escrows:        escrows,
		Mandates:       mandates,
		MandateCharges: charges,
	}
}
