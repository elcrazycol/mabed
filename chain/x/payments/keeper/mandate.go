package keeper

import (
	"fmt"

	"cosmossdk.io/math"
	storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/mabed/mabed/x/payments/types"
)

func mandateKey(id string) []byte { return indexedKey(types.MandatePrefix, id) }

func mandateOwnerKey(owner sdk.AccAddress, id string) []byte {
	return joinKey(types.MandateOwnerIndex, owner, []byte{0x00}, []byte(id))
}

func mandatePayeeKey(payee sdk.AccAddress, id string) []byte {
	return joinKey(types.MandatePayeeIndex, payee, []byte{0x00}, []byte(id))
}

func chargeKey(mandateID, orderID string) []byte {
	return joinKey(types.ChargePrefix, []byte(mandateID), []byte{0x00}, []byte(orderID))
}

func (k Keeper) removeMandateIndexes(ctx sdk.Context, mandate *types.Mandate) {
	_ = k.delete(ctx, mandateOwnerKey(mandate.Owner, mandate.MandateId))
	_ = k.delete(ctx, mandatePayeeKey(mandate.Payee, mandate.MandateId))
	if mandate.Status == types.MANDATE_STATUS_ACTIVE && mandate.ExpiresAt > 0 {
		_ = k.delete(ctx, expiryKey(types.MandateExpiryIndex, mandate.ExpiresAt, mandate.MandateId))
	}
}

func (k Keeper) putMandate(ctx sdk.Context, mandate *types.Mandate) error {
	var old types.Mandate
	if found, err := k.get(ctx, mandateKey(mandate.MandateId), &old); err != nil {
		return err
	} else if found {
		k.removeMandateIndexes(ctx, &old)
	}
	if err := k.set(ctx, mandateKey(mandate.MandateId), mandate); err != nil {
		return err
	}
	if err := k.setIndex(ctx, mandateOwnerKey(mandate.Owner, mandate.MandateId)); err != nil {
		return err
	}
	if err := k.setIndex(ctx, mandatePayeeKey(mandate.Payee, mandate.MandateId)); err != nil {
		return err
	}
	if mandate.Status == types.MANDATE_STATUS_ACTIVE && mandate.ExpiresAt > 0 {
		return k.setIndex(ctx, expiryKey(types.MandateExpiryIndex, mandate.ExpiresAt, mandate.MandateId))
	}
	return nil
}

func (k Keeper) setMandate(ctx sdk.Context, mandate *types.Mandate) error {
	return k.putMandate(ctx, mandate)
}

func (k Keeper) GetMandate(ctx sdk.Context, id string) (types.Mandate, bool) {
	var mandate types.Mandate
	found, err := k.get(ctx, mandateKey(id), &mandate)
	if err != nil {
		panic(fmt.Sprintf("payments: failed to read mandate %s: %v", id, err))
	}
	return mandate, found
}

func (k Keeper) AllMandates(ctx sdk.Context) ([]types.Mandate, error) {
	ids, err := k.indexIDs(ctx, types.MandatePrefix)
	if err != nil {
		return nil, err
	}
	out := make([]types.Mandate, 0, len(ids))
	for _, id := range ids {
		if mandate, found := k.GetMandate(ctx, id); found {
			out = append(out, mandate)
		}
	}
	return out, nil
}

func (k Keeper) mandatesByIndex(ctx sdk.Context, prefix []byte, status types.MandateStatus) ([]types.Mandate, error) {
	ids, err := k.indexIDs(ctx, prefix)
	if err != nil {
		return nil, err
	}
	out := make([]types.Mandate, 0, len(ids))
	for _, id := range ids {
		mandate, found := k.GetMandate(ctx, id)
		if !found {
			continue
		}
		if status != types.MANDATE_STATUS_UNSPECIFIED && mandate.Status != status {
			continue
		}
		out = append(out, mandate)
	}
	return out, nil
}

func (k Keeper) MandatesByOwner(ctx sdk.Context, owner sdk.AccAddress, status types.MandateStatus) ([]types.Mandate, error) {
	return k.mandatesByIndex(ctx, joinKey(types.MandateOwnerIndex, owner, []byte{0x00}), status)
}

// ActiveMandatesByOwner is used for the per-account quota.
func (k Keeper) ActiveMandatesByOwner(ctx sdk.Context, owner sdk.AccAddress) ([]types.Mandate, error) {
	return k.MandatesByOwner(ctx, owner, types.MANDATE_STATUS_ACTIVE)
}

func (k Keeper) MandatesByPayee(ctx sdk.Context, payee sdk.AccAddress, status types.MandateStatus) ([]types.Mandate, error) {
	return k.mandatesByIndex(ctx, joinKey(types.MandatePayeeIndex, payee, []byte{0x00}), status)
}

func (k Keeper) GetCharge(ctx sdk.Context, mandateID, orderID string) (types.MandateCharge, bool) {
	var charge types.MandateCharge
	found, err := k.get(ctx, chargeKey(mandateID, orderID), &charge)
	if err != nil {
		panic(fmt.Sprintf("payments: failed to read charge %s/%s: %v", mandateID, orderID, err))
	}
	return charge, found
}

func (k Keeper) MandateCharges(ctx sdk.Context, mandateID string) ([]types.MandateCharge, error) {
	prefix := joinKey(types.ChargePrefix, []byte(mandateID), []byte{0x00})
	keys, err := k.indexIDs(ctx, prefix)
	if err != nil {
		return nil, err
	}
	out := make([]types.MandateCharge, 0, len(keys))
	for _, orderID := range keys {
		if charge, found := k.GetCharge(ctx, mandateID, orderID); found {
			out = append(out, charge)
		}
	}
	return out, nil
}

func (k Keeper) AllCharges(ctx sdk.Context) ([]types.MandateCharge, error) {
	store := k.storeService.OpenKVStore(ctx)
	it, err := store.Iterator(types.ChargePrefix, storetypes.PrefixEndBytes(types.ChargePrefix))
	if err != nil {
		return nil, err
	}
	defer it.Close()

	var out []types.MandateCharge
	for ; it.Valid(); it.Next() {
		var charge types.MandateCharge
		if err := k.cdc.Unmarshal(it.Value(), &charge); err != nil {
			return nil, err
		}
		out = append(out, charge)
	}
	return out, nil
}

// ---------------------------------------------------------------------------
// state machine
// ---------------------------------------------------------------------------

func mandateEvent(name string, mandate *types.Mandate, extra ...sdk.Attribute) sdk.Event {
	attrs := []sdk.Attribute{
		sdk.NewAttribute("mandate_id", mandate.MandateId),
		sdk.NewAttribute("owner", mandate.Owner.String()),
		sdk.NewAttribute("payee", mandate.Payee.String()),
		sdk.NewAttribute("denom", mandate.Denom),
		sdk.NewAttribute("order_id", mandate.OrderId),
		sdk.NewAttribute("app_id", mandate.AppId),
		sdk.NewAttribute("memo", mandate.Memo),
	}
	return sdk.NewEvent(name, append(attrs, extra...)...)
}

func (k Keeper) CreateMandate(
	ctx sdk.Context,
	owner, payee sdk.AccAddress,
	denom, limitPerPeriod string,
	periodSeconds uint64,
	maxCharges uint32,
	memo, appID, orderID string,
	expiresAt int64,
) (types.Mandate, error) {
	params := k.GetParams(ctx)
	if err := (&types.MsgCreateMandate{
		Owner:          owner,
		Payee:          payee,
		Denom:          denom,
		LimitPerPeriod: limitPerPeriod,
		PeriodSeconds:  periodSeconds,
		MaxCharges:     maxCharges,
		Memo:           memo,
		AppId:          appID,
		OrderId:        orderID,
		ExpiresAt:      expiresAt,
	}).ValidateBasic(); err != nil {
		return types.Mandate{}, err
	}
	if periodSeconds < params.MinMandatePeriodSeconds || periodSeconds > params.MaxMandatePeriodSeconds {
		return types.Mandate{}, types.ErrInvalidPeriod.Wrapf(
			"between %d and %d seconds", params.MinMandatePeriodSeconds, params.MaxMandatePeriodSeconds)
	}
	if maxCharges > params.MaxMandateCharges {
		return types.Mandate{}, types.ErrMandateLimit.Wrapf("at most %d charges", params.MaxMandateCharges)
	}
	if uint32(len(memo)) > params.MaxMemoBytes {
		return types.Mandate{}, types.ErrMemoTooLong.Wrapf("at most %d bytes", params.MaxMemoBytes)
	}

	id := types.MandateID(owner, orderID)
	if existing, found := k.GetMandate(ctx, id); found {
		return existing, nil
	}
	active, err := k.ActiveMandatesByOwner(ctx, owner)
	if err != nil {
		return types.Mandate{}, err
	}
	if uint32(len(active)) >= params.MaxMandatesPerOwner {
		return types.Mandate{}, types.ErrMandateLimit.Wrapf(
			"at most %d active mandates per account", params.MaxMandatesPerOwner)
	}

	now := ctx.BlockTime().Unix()
	if expiresAt != 0 && expiresAt <= now {
		return types.Mandate{}, types.ErrInvalidTTL.Wrap("expires_at must be in the future")
	}
	mandate := types.Mandate{
		MandateId:      id,
		Owner:          owner,
		Payee:          payee,
		Denom:          denom,
		LimitPerPeriod: limitPerPeriod,
		PeriodSeconds:  periodSeconds,
		MaxCharges:     maxCharges,
		Memo:           memo,
		AppId:          appID,
		OrderId:        orderID,
		Status:         types.MANDATE_STATUS_ACTIVE,
		CreatedAt:      now,
		ExpiresAt:      expiresAt,
		PeriodStart:    now,
		SpentInPeriod:  "0",
		TotalSpent:     "0",
		ChargeCount:    0,
	}
	if err := k.putMandate(ctx, &mandate); err != nil {
		return types.Mandate{}, err
	}
	ctx.EventManager().EmitEvent(mandateEvent("mabed.payments.v1.mandate_created", &mandate,
		sdk.NewAttribute("limit_per_period", limitPerPeriod),
		sdk.NewAttribute("period_seconds", fmt.Sprintf("%d", periodSeconds)),
		sdk.NewAttribute("max_charges", fmt.Sprintf("%d", maxCharges)),
		sdk.NewAttribute("expires_at", fmt.Sprintf("%d", expiresAt)),
	))
	return mandate, nil
}

func (k Keeper) ChargeMandate(ctx sdk.Context, payee sdk.AccAddress, mandateID, amount, orderID string) (uint64, error) {
	mandate, found := k.GetMandate(ctx, mandateID)
	if !found {
		return 0, types.ErrMandateNotFound.Wrap(mandateID)
	}
	if !mandate.Payee.Equals(payee) {
		return 0, types.ErrUnauthorized.Wrap("only the payee can charge this mandate")
	}
	if mandate.Status != types.MANDATE_STATUS_ACTIVE {
		return 0, types.ErrMandateClosed.Wrapf("mandate is %s", mandate.Status.String())
	}
	now := ctx.BlockTime().Unix()
	if mandate.ExpiresAt != 0 && now >= mandate.ExpiresAt {
		mandate.Status = types.MANDATE_STATUS_EXPIRED
		if err := k.putMandate(ctx, &mandate); err != nil {
			return 0, err
		}
		return 0, types.ErrMandateClosed.Wrap("mandate has expired")
	}
	if _, found := k.GetCharge(ctx, mandateID, orderID); found {
		return 0, types.ErrChargeIDReused.Wrap(orderID)
	}

	value, err := types.ParsePositiveAmount(amount)
	if err != nil {
		return 0, err
	}
	limit, err := types.ParsePositiveAmount(mandate.LimitPerPeriod)
	if err != nil {
		return 0, err
	}

	// Roll the billing period once the previous one is over.
	spent, _ := types.ParseNonNegativeAmount(mandate.SpentInPeriod)
	periodEnd := mandate.PeriodStart + int64(mandate.PeriodSeconds)
	if now >= periodEnd {
		mandate.PeriodStart = now
		spent = math.ZeroInt()
		mandate.SpentInPeriod = "0"
	}

	if mandate.MaxCharges > 0 && mandate.ChargeCount >= mandate.MaxCharges {
		return 0, types.ErrMandateLimit.Wrap("charge count limit reached")
	}
	if spent.Add(value).GT(limit) {
		return 0, types.ErrMandateLimit.Wrapf("limit per period is %s", mandate.LimitPerPeriod)
	}

	coins := sdk.NewCoins(sdk.NewCoin(mandate.Denom, value))
	if err := k.bankKeeper.SendCoins(ctx, mandate.Owner, mandate.Payee, coins); err != nil {
		return 0, err
	}

	spent = spent.Add(value)
	total, _ := types.ParseNonNegativeAmount(mandate.TotalSpent)
	mandate.SpentInPeriod = spent.String()
	mandate.TotalSpent = total.Add(value).String()
	mandate.ChargeCount++
	if err := k.putMandate(ctx, &mandate); err != nil {
		return 0, err
	}

	height := uint64(ctx.BlockHeight())
	charge := types.MandateCharge{
		MandateId: mandateID,
		OrderId:   orderID,
		Payee:     payee,
		Amount:    coins[0],
		ChargedAt: now,
		Height:    height,
	}
	if err := k.set(ctx, chargeKey(mandateID, orderID), &charge); err != nil {
		return 0, err
	}
	ctx.EventManager().EmitEvent(mandateEvent("mabed.payments.v1.mandate_charged", &mandate,
		sdk.NewAttribute("amount", coins.String()),
		sdk.NewAttribute("charge_order_id", orderID),
		sdk.NewAttribute("charge_count", fmt.Sprintf("%d", mandate.ChargeCount)),
		sdk.NewAttribute("spent_in_period", mandate.SpentInPeriod),
		sdk.NewAttribute("total_spent", mandate.TotalSpent),
		sdk.NewAttribute("height", fmt.Sprintf("%d", height)),
	))
	return height, nil
}

func (k Keeper) RevokeMandate(ctx sdk.Context, owner sdk.AccAddress, mandateID string) error {
	mandate, found := k.GetMandate(ctx, mandateID)
	if !found {
		return types.ErrMandateNotFound.Wrap(mandateID)
	}
	if !mandate.Owner.Equals(owner) {
		return types.ErrUnauthorized.Wrap("only the owner can revoke this mandate")
	}
	if mandate.Status != types.MANDATE_STATUS_ACTIVE {
		return types.ErrMandateClosed.Wrapf("mandate is %s", mandate.Status.String())
	}
	mandate.Status = types.MANDATE_STATUS_REVOKED
	mandate.RevokedAt = ctx.BlockTime().Unix()
	if err := k.putMandate(ctx, &mandate); err != nil {
		return err
	}
	ctx.EventManager().EmitEvent(mandateEvent("mabed.payments.v1.mandate_revoked", &mandate,
		sdk.NewAttribute("revoked_at", fmt.Sprintf("%d", mandate.RevokedAt)),
	))
	return nil
}

func (k Keeper) ExpireDueMandates(ctx sdk.Context, now int64) error {
	ids, err := expiryIDs(ctx, k, types.MandateExpiryIndex, now)
	if err != nil {
		return err
	}
	for _, id := range ids {
		mandate, found := k.GetMandate(ctx, id)
		if !found || mandate.Status != types.MANDATE_STATUS_ACTIVE {
			continue
		}
		mandate.Status = types.MANDATE_STATUS_EXPIRED
		if err := k.putMandate(ctx, &mandate); err != nil {
			return err
		}
		ctx.EventManager().EmitEvent(mandateEvent("mabed.payments.v1.mandate_expired", &mandate,
			sdk.NewAttribute("expired_at", fmt.Sprintf("%d", now)),
		))
	}
	return nil
}
