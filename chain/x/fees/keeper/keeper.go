package keeper

import (
	"fmt"

	"cosmossdk.io/core/store"
	"cosmossdk.io/math"
	"github.com/cosmos/cosmos-sdk/codec"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/gogoproto/proto"

	"github.com/mabed/mabed/x/fees/types"
)

// Keeper stores the fee policy: which assets may pay fees, at what price, and
// the hard cap per transaction.
type Keeper struct {
	cdc          codec.BinaryCodec
	storeService store.KVStoreService
	bankKeeper   types.BankKeeper
	authority    string
}

func NewKeeper(cdc codec.BinaryCodec, storeService store.KVStoreService, bankKeeper types.BankKeeper, authority string) Keeper {
	if bankKeeper == nil {
		panic("fees: bank keeper is required")
	}
	return Keeper{cdc: cdc, storeService: storeService, bankKeeper: bankKeeper, authority: authority}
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

func (k Keeper) GetParams(ctx sdk.Context) types.Params {
	var p types.Params
	found, err := k.get(ctx, types.ParamsKey, &p)
	if err != nil {
		panic(fmt.Sprintf("fees: failed to read params: %v", err))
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

// CheckFee enforces the allowlist and the hard cap. It runs in the ante chain
// before the standard fee deduction, so a fee in an unknown asset is rejected
// with a human-readable error instead of a generic bank failure.
func (k Keeper) CheckFee(ctx sdk.Context, fee sdk.Coins) error {
	return ValidateFee(k.GetParams(ctx), fee, func(denom string) (uint32, bool) {
		return k.denomDecimals(ctx, denom)
	})
}

// ValidateFee is the pure part of the fee policy. decimals returns the display
// exponent for a denom, e.g. 6 for a token whose base unit is 1e-6.
func ValidateFee(params types.Params, fee sdk.Coins, decimals func(string) (uint32, bool)) error {
	if fee.IsZero() {
		// Zero fees are allowed for sponsored transactions; the sponsor's
		// budget is enforced by x/feegrant, not here.
		return nil
	}
	maxFee, err := math.LegacyNewDecFromStr(params.MaxFeeUmbd)
	if err != nil {
		return types.ErrInvalidFeeTable.Wrap(err.Error())
	}

	total := math.LegacyZeroDec()
	for _, coin := range fee {
		value, err := feeValue(params, coin, decimals)
		if err != nil {
			return err
		}
		total = total.Add(value)
	}
	if total.GT(maxFee) {
		return types.ErrFeeTooHigh.Wrapf("fee is %s umbd, cap is %s umbd", total, maxFee)
	}
	return nil
}

func feeValue(params types.Params, coin sdk.Coin, decimals func(string) (uint32, bool)) (math.LegacyDec, error) {
	price, allowed := params.PriceFor(coin.Denom)
	if !allowed {
		return math.LegacyZeroDec(), types.ErrFeeDenomNotAllowed.Wrapf("%s: allowed assets are umbd and explicitly listed tokens", coin.Denom)
	}
	if coin.Denom == types.BaseDenom {
		return math.LegacyNewDecFromInt(coin.Amount), nil
	}

	exp, ok := decimals(coin.Denom)
	if !ok {
		return math.LegacyZeroDec(), types.ErrFeeTokenMetadata.Wrap(coin.Denom)
	}
	whole := math.LegacyNewDecFromInt(coin.Amount).Quo(math.LegacyNewDec(10).Power(uint64(exp)))
	return whole.Mul(price), nil
}

func (k Keeper) denomDecimals(ctx sdk.Context, denom string) (uint32, bool) {
	meta, found := k.bankKeeper.GetDenomMetaData(ctx, denom)
	if !found {
		return 0, false
	}
	for _, unit := range meta.DenomUnits {
		if unit.Denom == meta.Display {
			return unit.Exponent, true
		}
	}
	return 0, false
}

func (k Keeper) InitGenesis(ctx sdk.Context, gs types.GenesisState) error {
	if err := gs.Validate(); err != nil {
		return err
	}
	return k.SetParams(ctx, gs.Params)
}

func (k Keeper) ExportGenesis(ctx sdk.Context) *types.GenesisState {
	return &types.GenesisState{Params: k.GetParams(ctx)}
}
