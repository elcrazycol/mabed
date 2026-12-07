package keeper

import (
	"encoding/binary"
	"fmt"

	storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/mabed/mabed/x/payments/types"
)

func intentKey(id string) []byte { return indexedKey(types.IntentPrefix, id) }

func intentPayeeKey(payee sdk.AccAddress, id string) []byte {
	return joinKey(types.IntentPayeeIndex, payee, []byte{0x00}, []byte(id))
}

func intentPayerKey(payer sdk.AccAddress, id string) []byte {
	return joinKey(types.IntentPayerIndex, payer, []byte{0x00}, []byte(id))
}

func expiryKey(prefix []byte, ts int64, id string) []byte {
	var buf [8]byte
	binary.BigEndian.PutUint64(buf[:], uint64(ts))
	return joinKey(prefix, buf[:], []byte(id))
}

// expiryUpper returns the exclusive upper bound for all entries with ts <= now.
func expiryUpper(prefix []byte, now int64) []byte {
	var buf [8]byte
	binary.BigEndian.PutUint64(buf[:], uint64(now))
	return storetypes.PrefixEndBytes(joinKey(prefix, buf[:]))
}

func expiryIDs(ctx sdk.Context, k Keeper, prefix []byte, now int64) ([]string, error) {
	store := k.storeService.OpenKVStore(ctx)
	it, err := store.Iterator(prefix, expiryUpper(prefix, now))
	if err != nil {
		return nil, err
	}
	defer it.Close()

	var ids []string
	for ; it.Valid(); it.Next() {
		key := it.Key()
		if len(key) < len(prefix)+8 {
			continue
		}
		ids = append(ids, string(key[len(prefix)+8:]))
	}
	return ids, nil
}

func (k Keeper) removeIntentIndexes(ctx sdk.Context, intent *types.PaymentIntent) {
	_ = k.delete(ctx, intentPayeeKey(intent.Payee, intent.IntentId))
	if !intent.Payer.Empty() {
		_ = k.delete(ctx, intentPayerKey(intent.Payer, intent.IntentId))
	}
	if intent.Status == types.INTENT_STATUS_OPEN && intent.ExpiresAt > 0 {
		_ = k.delete(ctx, expiryKey(types.IntentExpiryIndex, intent.ExpiresAt, intent.IntentId))
	}
}

func (k Keeper) putIntent(ctx sdk.Context, intent *types.PaymentIntent) error {
	var old types.PaymentIntent
	if found, err := k.get(ctx, intentKey(intent.IntentId), &old); err != nil {
		return err
	} else if found {
		k.removeIntentIndexes(ctx, &old)
	}
	if err := k.set(ctx, intentKey(intent.IntentId), intent); err != nil {
		return err
	}
	if err := k.setIndex(ctx, intentPayeeKey(intent.Payee, intent.IntentId)); err != nil {
		return err
	}
	if !intent.Payer.Empty() {
		if err := k.setIndex(ctx, intentPayerKey(intent.Payer, intent.IntentId)); err != nil {
			return err
		}
	}
	if intent.Status == types.INTENT_STATUS_OPEN && intent.ExpiresAt > 0 {
		return k.setIndex(ctx, expiryKey(types.IntentExpiryIndex, intent.ExpiresAt, intent.IntentId))
	}
	return nil
}

// setIntent is the genesis variant: it writes without reading old indexes.
func (k Keeper) setIntent(ctx sdk.Context, intent *types.PaymentIntent) error {
	return k.putIntent(ctx, intent)
}

func (k Keeper) GetIntent(ctx sdk.Context, id string) (types.PaymentIntent, bool) {
	var intent types.PaymentIntent
	found, err := k.get(ctx, intentKey(id), &intent)
	if err != nil {
		panic(fmt.Sprintf("payments: failed to read intent %s: %v", id, err))
	}
	return intent, found
}

func (k Keeper) AllIntents(ctx sdk.Context) ([]types.PaymentIntent, error) {
	ids, err := k.indexIDs(ctx, types.IntentPrefix)
	if err != nil {
		return nil, err
	}
	out := make([]types.PaymentIntent, 0, len(ids))
	for _, id := range ids {
		if intent, found := k.GetIntent(ctx, id); found {
			out = append(out, intent)
		}
	}
	return out, nil
}

func (k Keeper) intentsByIndex(ctx sdk.Context, prefix []byte, status types.IntentStatus) ([]types.PaymentIntent, error) {
	ids, err := k.indexIDs(ctx, prefix)
	if err != nil {
		return nil, err
	}
	out := make([]types.PaymentIntent, 0, len(ids))
	for _, id := range ids {
		intent, found := k.GetIntent(ctx, id)
		if !found {
			continue
		}
		if status != types.INTENT_STATUS_UNSPECIFIED && intent.Status != status {
			continue
		}
		out = append(out, intent)
	}
	return out, nil
}

func (k Keeper) IntentsByPayee(ctx sdk.Context, payee sdk.AccAddress, status types.IntentStatus) ([]types.PaymentIntent, error) {
	return k.intentsByIndex(ctx, joinKey(types.IntentPayeeIndex, payee, []byte{0x00}), status)
}

func (k Keeper) IntentsByPayer(ctx sdk.Context, payer sdk.AccAddress, status types.IntentStatus) ([]types.PaymentIntent, error) {
	return k.intentsByIndex(ctx, joinKey(types.IntentPayerIndex, payer, []byte{0x00}), status)
}

// ---------------------------------------------------------------------------
// state machine
// ---------------------------------------------------------------------------

func intentEvent(name string, attrs ...sdk.Attribute) sdk.Event {
	return sdk.NewEvent(name, attrs...)
}

func (k Keeper) CreateIntent(
	ctx sdk.Context,
	payee, payer sdk.AccAddress,
	amount sdk.Coins,
	memo, metadata, orderID, appID string,
	ttlSeconds uint64,
	instant bool,
) (types.PaymentIntent, error) {
	params := k.GetParams(ctx)
	if err := (&types.MsgCreateIntent{
		Payee:      payee,
		Payer:      payer,
		Amount:     amount,
		Memo:       memo,
		Metadata:   metadata,
		OrderId:    orderID,
		AppId:      appID,
		TtlSeconds: ttlSeconds,
		Instant:    instant,
	}).ValidateBasic(); err != nil {
		return types.PaymentIntent{}, err
	}
	if err := validateParams(params, memo, metadata, ttlSeconds); err != nil {
		return types.PaymentIntent{}, err
	}
	if !payer.Empty() && payer.Equals(payee) {
		return types.PaymentIntent{}, types.ErrInvalidAmount.Wrap("payer and payee must differ")
	}

	id := types.IntentID(payee, orderID)
	if existing, found := k.GetIntent(ctx, id); found {
		return existing, nil
	}

	now := ctx.BlockTime().Unix()
	intent := types.PaymentIntent{
		IntentId:  id,
		Payee:     payee,
		Payer:     payer,
		Amount:    amount,
		Memo:      memo,
		Metadata:  metadata,
		OrderId:   orderID,
		AppId:     appID,
		Instant:   instant,
		Status:    types.INTENT_STATUS_OPEN,
		CreatedAt: now,
		ExpiresAt: now + int64(ttlSeconds),
	}
	if err := k.putIntent(ctx, &intent); err != nil {
		return types.PaymentIntent{}, err
	}
	ctx.EventManager().EmitEvent(intentEvent(
		"mabed.payments.v1.intent_created",
		sdk.NewAttribute("intent_id", intent.IntentId),
		sdk.NewAttribute("payee", payee.String()),
		sdk.NewAttribute("payer", payer.String()),
		sdk.NewAttribute("amount", amount.String()),
		sdk.NewAttribute("order_id", orderID),
		sdk.NewAttribute("app_id", appID),
		sdk.NewAttribute("memo", memo),
		sdk.NewAttribute("metadata", metadata),
		sdk.NewAttribute("expires_at", fmt.Sprintf("%d", intent.ExpiresAt)),
		sdk.NewAttribute("instant", fmt.Sprintf("%t", intent.Instant)),
	))
	return intent, nil
}

func (k Keeper) PayIntent(ctx sdk.Context, payer sdk.AccAddress, intentID string, amount sdk.Coins) (uint64, error) {
	intent, found := k.GetIntent(ctx, intentID)
	if !found {
		return 0, types.ErrIntentNotFound.Wrap(intentID)
	}
	if intent.Status != types.INTENT_STATUS_OPEN {
		return 0, types.ErrIntentNotOpen.Wrapf("intent is %s", intent.Status.String())
	}
	if !intent.Payer.Empty() && !intent.Payer.Equals(payer) {
		return 0, types.ErrPayerMismatch.Wrap(intent.Payer.String())
	}
	now := ctx.BlockTime().Unix()
	if now >= intent.ExpiresAt {
		k.expireIntent(ctx, &intent, now)
		return 0, types.ErrIntentExpired.Wrap(intentID)
	}
	coins := sdk.Coins(amount)
	if !coins.IsValid() || coins.IsZero() {
		return 0, types.ErrInvalidAmount.Wrap("amount must be positive and valid")
	}
	if !coins.Equal(intent.Amount) {
		return 0, types.ErrAmountMismatch.Wrapf("expected %s", intent.Amount.String())
	}

	if intent.Instant {
		// Route through the payments module and release in the same transaction.
		// The final balances are direct, while the indexer keeps the internal
		// module hops out of user-facing transfer history.
		if err := k.bankKeeper.SendCoins(ctx, payer, k.moduleAddress, coins); err != nil {
			return 0, err
		}
		if err := k.bankKeeper.SendCoins(ctx, k.moduleAddress, intent.Payee, coins); err != nil {
			return 0, err
		}
		intent.Status = types.INTENT_STATUS_SETTLED
		intent.Payer = payer
		intent.PaidAt = now
		intent.SettledAt = now
		if err := k.putIntent(ctx, &intent); err != nil {
			return 0, err
		}
		height := uint64(ctx.BlockHeight())
		ctx.EventManager().EmitEvent(intentEvent(
			"mabed.payments.v1.intent_paid",
			sdk.NewAttribute("intent_id", intent.IntentId),
			sdk.NewAttribute("payer", payer.String()),
			sdk.NewAttribute("payee", intent.Payee.String()),
			sdk.NewAttribute("amount", coins.String()),
			sdk.NewAttribute("order_id", intent.OrderId),
			sdk.NewAttribute("app_id", intent.AppId),
			sdk.NewAttribute("memo", intent.Memo),
			sdk.NewAttribute("metadata", intent.Metadata),
			sdk.NewAttribute("height", fmt.Sprintf("%d", height)),
			sdk.NewAttribute("instant", "true"),
		))
		ctx.EventManager().EmitEvent(intentEvent(
			"mabed.payments.v1.intent_settled",
			sdk.NewAttribute("intent_id", intent.IntentId),
			sdk.NewAttribute("payee", intent.Payee.String()),
			sdk.NewAttribute("payer", payer.String()),
			sdk.NewAttribute("amount", coins.String()),
			sdk.NewAttribute("order_id", intent.OrderId),
			sdk.NewAttribute("app_id", intent.AppId),
			sdk.NewAttribute("instant", "true"),
		))
		return height, nil
	}

	if err := k.bankKeeper.SendCoins(ctx, payer, k.moduleAddress, coins); err != nil {
		return 0, err
	}

	intent.Status = types.INTENT_STATUS_PAID
	intent.Payer = payer
	intent.PaidAt = now
	if err := k.putIntent(ctx, &intent); err != nil {
		return 0, err
	}
	height := uint64(ctx.BlockHeight())
	ctx.EventManager().EmitEvent(intentEvent(
		"mabed.payments.v1.intent_paid",
		sdk.NewAttribute("intent_id", intent.IntentId),
		sdk.NewAttribute("payer", payer.String()),
		sdk.NewAttribute("payee", intent.Payee.String()),
		sdk.NewAttribute("amount", coins.String()),
		sdk.NewAttribute("order_id", intent.OrderId),
		sdk.NewAttribute("app_id", intent.AppId),
		sdk.NewAttribute("memo", intent.Memo),
		sdk.NewAttribute("metadata", intent.Metadata),
		sdk.NewAttribute("height", fmt.Sprintf("%d", height)),
	))
	return height, nil
}

func (k Keeper) SettleIntent(ctx sdk.Context, payee sdk.AccAddress, intentID string) error {
	intent, found := k.GetIntent(ctx, intentID)
	if !found {
		return types.ErrIntentNotFound.Wrap(intentID)
	}
	if !intent.Payee.Equals(payee) {
		return types.ErrUnauthorized.Wrap("only the payee can settle this intent")
	}
	if intent.Status != types.INTENT_STATUS_PAID {
		return types.ErrIntentNotOpen.Wrapf("intent is %s", intent.Status.String())
	}
	if err := k.bankKeeper.SendCoins(ctx, k.moduleAddress, intent.Payee, intent.Amount); err != nil {
		return err
	}
	now := ctx.BlockTime().Unix()
	intent.Status = types.INTENT_STATUS_SETTLED
	intent.SettledAt = now
	if err := k.putIntent(ctx, &intent); err != nil {
		return err
	}
	ctx.EventManager().EmitEvent(intentEvent(
		"mabed.payments.v1.intent_settled",
		sdk.NewAttribute("intent_id", intent.IntentId),
		sdk.NewAttribute("payee", intent.Payee.String()),
		sdk.NewAttribute("payer", intent.Payer.String()),
		sdk.NewAttribute("amount", intent.Amount.String()),
		sdk.NewAttribute("order_id", intent.OrderId),
		sdk.NewAttribute("app_id", intent.AppId),
	))
	return nil
}

func (k Keeper) RefundIntent(ctx sdk.Context, payee sdk.AccAddress, intentID, reason string) error {
	intent, found := k.GetIntent(ctx, intentID)
	if !found {
		return types.ErrIntentNotFound.Wrap(intentID)
	}
	if !intent.Payee.Equals(payee) {
		return types.ErrUnauthorized.Wrap("only the payee can refund this intent")
	}
	if intent.Status != types.INTENT_STATUS_PAID {
		return types.ErrIntentNotOpen.Wrapf("intent is %s", intent.Status.String())
	}
	if err := k.bankKeeper.SendCoins(ctx, k.moduleAddress, intent.Payer, intent.Amount); err != nil {
		return err
	}
	now := ctx.BlockTime().Unix()
	intent.Status = types.INTENT_STATUS_REFUNDED
	intent.RefundedAt = now
	if err := k.putIntent(ctx, &intent); err != nil {
		return err
	}
	ctx.EventManager().EmitEvent(intentEvent(
		"mabed.payments.v1.intent_refunded",
		sdk.NewAttribute("intent_id", intent.IntentId),
		sdk.NewAttribute("payee", intent.Payee.String()),
		sdk.NewAttribute("payer", intent.Payer.String()),
		sdk.NewAttribute("amount", intent.Amount.String()),
		sdk.NewAttribute("order_id", intent.OrderId),
		sdk.NewAttribute("app_id", intent.AppId),
		sdk.NewAttribute("reason", reason),
	))
	return nil
}

func (k Keeper) CancelIntent(ctx sdk.Context, payee sdk.AccAddress, intentID string) error {
	intent, found := k.GetIntent(ctx, intentID)
	if !found {
		return types.ErrIntentNotFound.Wrap(intentID)
	}
	if !intent.Payee.Equals(payee) {
		return types.ErrUnauthorized.Wrap("only the payee can cancel this intent")
	}
	if intent.Status != types.INTENT_STATUS_OPEN {
		return types.ErrIntentNotOpen.Wrapf("intent is %s", intent.Status.String())
	}
	intent.Status = types.INTENT_STATUS_CANCELLED
	if err := k.putIntent(ctx, &intent); err != nil {
		return err
	}
	ctx.EventManager().EmitEvent(intentEvent(
		"mabed.payments.v1.intent_cancelled",
		sdk.NewAttribute("intent_id", intent.IntentId),
		sdk.NewAttribute("payee", intent.Payee.String()),
		sdk.NewAttribute("order_id", intent.OrderId),
	))
	return nil
}

func (k Keeper) expireIntent(ctx sdk.Context, intent *types.PaymentIntent, now int64) {
	if intent.Status != types.INTENT_STATUS_OPEN {
		return
	}
	intent.Status = types.INTENT_STATUS_EXPIRED
	if err := k.putIntent(ctx, intent); err != nil {
		panic(fmt.Sprintf("payments: expire intent %s: %v", intent.IntentId, err))
	}
	ctx.EventManager().EmitEvent(intentEvent(
		"mabed.payments.v1.intent_expired",
		sdk.NewAttribute("intent_id", intent.IntentId),
		sdk.NewAttribute("payee", intent.Payee.String()),
		sdk.NewAttribute("order_id", intent.OrderId),
		sdk.NewAttribute("expired_at", fmt.Sprintf("%d", now)),
	))
}

func (k Keeper) ExpireDueIntents(ctx sdk.Context, now int64) error {
	ids, err := expiryIDs(ctx, k, types.IntentExpiryIndex, now)
	if err != nil {
		return err
	}
	for _, id := range ids {
		intent, found := k.GetIntent(ctx, id)
		if !found || intent.Status != types.INTENT_STATUS_OPEN {
			continue
		}
		k.expireIntent(ctx, &intent, now)
	}
	return nil
}

func validateParams(params types.Params, memo, metadata string, ttlSeconds uint64) error {
	if uint32(len(memo)) > params.MaxMemoBytes {
		return types.ErrMemoTooLong.Wrapf("at most %d bytes", params.MaxMemoBytes)
	}
	if uint32(len(metadata)) > params.MaxMetadataBytes {
		return types.ErrInvalidMetadata.Wrapf("at most %d bytes", params.MaxMetadataBytes)
	}
	if ttlSeconds < params.MinTtlSeconds || ttlSeconds > params.MaxTtlSeconds {
		return types.ErrInvalidTTL.Wrapf("between %d and %d seconds", params.MinTtlSeconds, params.MaxTtlSeconds)
	}
	return nil
}
