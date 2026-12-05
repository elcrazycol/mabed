package keeper

import (
	"fmt"
	"sort"

	"cosmossdk.io/core/store"
	"cosmossdk.io/math"
	"github.com/cosmos/cosmos-sdk/codec"
	storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/gogoproto/proto"

	"github.com/mabed/mabed/x/fees/types"
)

// Keeper stores the fee policy: which assets may pay fees, at what price, and
// the hard cap per transaction. Token admins propose assets; the operator
// reviews them.
type Keeper struct {
	cdc          codec.BinaryCodec
	storeService store.KVStoreService
	bankKeeper   types.BankKeeper
	tokenKeeper  types.TokenKeeper
	authority    string
}

func NewKeeper(cdc codec.BinaryCodec, storeService store.KVStoreService, bankKeeper types.BankKeeper, tokenKeeper types.TokenKeeper, authority string) Keeper {
	if bankKeeper == nil {
		panic("fees: bank keeper is required")
	}
	return Keeper{
		cdc:          cdc,
		storeService: storeService,
		bankKeeper:   bankKeeper,
		tokenKeeper:  tokenKeeper,
		authority:    authority,
	}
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

func proposalKey(denom string) []byte {
	key := make([]byte, 0, len(types.ProposalPrefix)+len(denom))
	key = append(key, types.ProposalPrefix...)
	return append(key, []byte(denom)...)
}

func (k Keeper) GetProposal(ctx sdk.Context, denom string) (types.FeeProposal, bool) {
	var proposal types.FeeProposal
	found, err := k.get(ctx, proposalKey(denom), &proposal)
	if err != nil {
		panic(fmt.Sprintf("fees: failed to read proposal %s: %v", denom, err))
	}
	return proposal, found
}

func (k Keeper) SetProposal(ctx sdk.Context, proposal types.FeeProposal) error {
	return k.set(ctx, proposalKey(proposal.Denom), &proposal)
}

func (k Keeper) ListProposals(ctx sdk.Context, status types.FeeProposalStatus) ([]types.FeeProposal, error) {
	store := k.storeService.OpenKVStore(ctx)
	it, err := store.Iterator(types.ProposalPrefix, storetypes.PrefixEndBytes(types.ProposalPrefix))
	if err != nil {
		return nil, err
	}
	defer it.Close()

	var out []types.FeeProposal
	for ; it.Valid(); it.Next() {
		var proposal types.FeeProposal
		if err := k.cdc.Unmarshal(it.Value(), &proposal); err != nil {
			return nil, err
		}
		if status != types.FEE_PROPOSAL_STATUS_UNSPECIFIED && proposal.Status != status {
			continue
		}
		out = append(out, proposal)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Denom < out[j].Denom })
	return out, nil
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

// ---------------------------------------------------------------------------
// proposals
// ---------------------------------------------------------------------------

// ProposeFeeToken lets a token admin ask the operator to accept the token for
// fees at a given price. A second proposal can update the price of an already
// approved token; it needs a fresh review.
func (k Keeper) ProposeFeeToken(ctx sdk.Context, proposer sdk.AccAddress, denom, price string) error {
	if denom == types.BaseDenom {
		return types.ErrInvalidFeeTable.Wrap("umbd is always allowed")
	}
	info, found := k.tokenKeeper.GetDenom(ctx, denom)
	if !found {
		return types.ErrTokenUnknown.Wrap(denom)
	}
	if !info.Admin.Equals(proposer) {
		return types.ErrNotTokenAdmin.Wrapf("%s is not the admin of %s", proposer, denom)
	}
	priceDec, err := math.LegacyNewDecFromStr(price)
	if err != nil || !priceDec.IsPositive() {
		return types.ErrInvalidFeeTable.Wrap("price_umbd must be a positive decimal")
	}
	if _, ok := k.denomDecimals(ctx, denom); !ok {
		return types.ErrFeeTokenMetadata.Wrap(denom)
	}
	existing, found := k.GetProposal(ctx, denom)
	if found && existing.Status == types.FEE_PROPOSAL_STATUS_PENDING {
		return types.ErrProposalPending.Wrap(denom)
	}

	proposal := types.FeeProposal{
		Denom:     denom,
		Proposer:  proposer,
		PriceUmbd: price,
		Status:    types.FEE_PROPOSAL_STATUS_PENDING,
		CreatedAt: ctx.BlockTime().Unix(),
	}
	if err := k.SetProposal(ctx, proposal); err != nil {
		return err
	}

	ctx.EventManager().EmitEvent(sdk.NewEvent(
		"mabed.fees.v1.fee_token_proposed",
		sdk.NewAttribute("denom", denom),
		sdk.NewAttribute("proposer", proposer.String()),
		sdk.NewAttribute("price_umbd", price),
	))
	return nil
}

// ReviewFeeToken is the operator's decision. Approval updates the fee table
// immediately; rejection only records the decision.
func (k Keeper) ReviewFeeToken(ctx sdk.Context, authority sdk.AccAddress, denom string, approve bool) error {
	if !authority.Equals(k.operator(ctx)) {
		return types.ErrOperatorOnly.Wrapf("%s is not the fee operator", authority)
	}
	proposal, found := k.GetProposal(ctx, denom)
	if !found {
		return types.ErrProposalNotFound.Wrap(denom)
	}
	if proposal.Status != types.FEE_PROPOSAL_STATUS_PENDING {
		return types.ErrProposalNotPending.Wrapf("%s is %s", denom, proposal.Status)
	}

	if approve {
		params := k.GetParams(ctx)
		updated := false
		for i := range params.FeeTokens {
			if params.FeeTokens[i].Denom == denom {
				params.FeeTokens[i].PriceUmbd = proposal.PriceUmbd
				updated = true
				break
			}
		}
		if !updated {
			params.FeeTokens = append(params.FeeTokens, types.FeeToken{Denom: denom, PriceUmbd: proposal.PriceUmbd})
		}
		if err := k.SetParams(ctx, params); err != nil {
			return err
		}
	}

	proposal.ReviewedAt = ctx.BlockTime().Unix()
	proposal.Reviewer = authority
	if approve {
		proposal.Status = types.FEE_PROPOSAL_STATUS_APPROVED
	} else {
		proposal.Status = types.FEE_PROPOSAL_STATUS_REJECTED
	}
	if err := k.SetProposal(ctx, proposal); err != nil {
		return err
	}

	ctx.EventManager().EmitEvent(sdk.NewEvent(
		"mabed.fees.v1.fee_token_reviewed",
		sdk.NewAttribute("denom", denom),
		sdk.NewAttribute("approve", fmt.Sprintf("%t", approve)),
		sdk.NewAttribute("reviewer", authority.String()),
	))
	return nil
}

func (k Keeper) operator(ctx sdk.Context) sdk.AccAddress {
	params := k.GetParams(ctx)
	if params.Operator != "" {
		if addr, err := sdk.AccAddressFromBech32(params.Operator); err == nil {
			return addr
		}
	}
	addr, _ := sdk.AccAddressFromBech32(k.authority)
	return addr
}

// ---------------------------------------------------------------------------
// genesis
// ---------------------------------------------------------------------------

func (k Keeper) InitGenesis(ctx sdk.Context, gs types.GenesisState) error {
	if err := gs.Validate(); err != nil {
		return err
	}
	if err := k.SetParams(ctx, gs.Params); err != nil {
		return err
	}
	for _, proposal := range gs.Proposals {
		if err := k.SetProposal(ctx, proposal); err != nil {
			return err
		}
	}
	return nil
}

func (k Keeper) ExportGenesis(ctx sdk.Context) (*types.GenesisState, error) {
	proposals, err := k.ListProposals(ctx, types.FEE_PROPOSAL_STATUS_UNSPECIFIED)
	if err != nil {
		return nil, err
	}
	return &types.GenesisState{Params: k.GetParams(ctx), Proposals: proposals}, nil
}
