package keeper

import (
	"fmt"

	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/mabed/mabed/x/payments/types"
)

func escrowKey(id string) []byte { return indexedKey(types.EscrowPrefix, id) }

func escrowPayerKey(payer sdk.AccAddress, id string) []byte {
	return joinKey(types.EscrowPayerIndex, payer, []byte{0x00}, []byte(id))
}

func escrowPayeeKey(payee sdk.AccAddress, id string) []byte {
	return joinKey(types.EscrowPayeeIndex, payee, []byte{0x00}, []byte(id))
}

func (k Keeper) removeEscrowIndexes(ctx sdk.Context, escrow *types.Escrow) {
	_ = k.delete(ctx, escrowPayerKey(escrow.Payer, escrow.EscrowId))
	_ = k.delete(ctx, escrowPayeeKey(escrow.Payee, escrow.EscrowId))
	if escrow.Status == types.ESCROW_STATUS_FUNDED && escrow.ExpiresAt > 0 {
		_ = k.delete(ctx, expiryKey(types.EscrowExpiryIndex, escrow.ExpiresAt, escrow.EscrowId))
	}
}

func (k Keeper) putEscrow(ctx sdk.Context, escrow *types.Escrow) error {
	var old types.Escrow
	if found, err := k.get(ctx, escrowKey(escrow.EscrowId), &old); err != nil {
		return err
	} else if found {
		k.removeEscrowIndexes(ctx, &old)
	}
	if err := k.set(ctx, escrowKey(escrow.EscrowId), escrow); err != nil {
		return err
	}
	if err := k.setIndex(ctx, escrowPayerKey(escrow.Payer, escrow.EscrowId)); err != nil {
		return err
	}
	if err := k.setIndex(ctx, escrowPayeeKey(escrow.Payee, escrow.EscrowId)); err != nil {
		return err
	}
	if escrow.Status == types.ESCROW_STATUS_FUNDED && escrow.ExpiresAt > 0 {
		return k.setIndex(ctx, expiryKey(types.EscrowExpiryIndex, escrow.ExpiresAt, escrow.EscrowId))
	}
	return nil
}

func (k Keeper) setEscrow(ctx sdk.Context, escrow *types.Escrow) error {
	return k.putEscrow(ctx, escrow)
}

func (k Keeper) GetEscrow(ctx sdk.Context, id string) (types.Escrow, bool) {
	var escrow types.Escrow
	found, err := k.get(ctx, escrowKey(id), &escrow)
	if err != nil {
		panic(fmt.Sprintf("payments: failed to read escrow %s: %v", id, err))
	}
	return escrow, found
}

func (k Keeper) AllEscrows(ctx sdk.Context) ([]types.Escrow, error) {
	ids, err := k.indexIDs(ctx, types.EscrowPrefix)
	if err != nil {
		return nil, err
	}
	out := make([]types.Escrow, 0, len(ids))
	for _, id := range ids {
		if escrow, found := k.GetEscrow(ctx, id); found {
			out = append(out, escrow)
		}
	}
	return out, nil
}

func (k Keeper) escrowsByIndex(ctx sdk.Context, prefix []byte, status types.EscrowStatus) ([]types.Escrow, error) {
	ids, err := k.indexIDs(ctx, prefix)
	if err != nil {
		return nil, err
	}
	out := make([]types.Escrow, 0, len(ids))
	for _, id := range ids {
		escrow, found := k.GetEscrow(ctx, id)
		if !found {
			continue
		}
		if status != types.ESCROW_STATUS_UNSPECIFIED && escrow.Status != status {
			continue
		}
		out = append(out, escrow)
	}
	return out, nil
}

func (k Keeper) EscrowsByPayer(ctx sdk.Context, payer sdk.AccAddress, status types.EscrowStatus) ([]types.Escrow, error) {
	return k.escrowsByIndex(ctx, joinKey(types.EscrowPayerIndex, payer, []byte{0x00}), status)
}

func (k Keeper) EscrowsByPayee(ctx sdk.Context, payee sdk.AccAddress, status types.EscrowStatus) ([]types.Escrow, error) {
	return k.escrowsByIndex(ctx, joinKey(types.EscrowPayeeIndex, payee, []byte{0x00}), status)
}

// ---------------------------------------------------------------------------
// state machine
// ---------------------------------------------------------------------------

func escrowEvent(name string, escrow *types.Escrow, extra ...sdk.Attribute) sdk.Event {
	attrs := []sdk.Attribute{
		sdk.NewAttribute("escrow_id", escrow.EscrowId),
		sdk.NewAttribute("payer", escrow.Payer.String()),
		sdk.NewAttribute("payee", escrow.Payee.String()),
		sdk.NewAttribute("amount", escrow.Amount.String()),
		sdk.NewAttribute("order_id", escrow.OrderId),
		sdk.NewAttribute("app_id", escrow.AppId),
		sdk.NewAttribute("memo", escrow.Memo),
	}
	return sdk.NewEvent(name, append(attrs, extra...)...)
}

func (k Keeper) CreateEscrow(
	ctx sdk.Context,
	payer, payee sdk.AccAddress,
	amount sdk.Coins,
	memo, orderID, appID string,
	ttlSeconds uint64,
) (types.Escrow, error) {
	params := k.GetParams(ctx)
	if err := (&types.MsgCreateEscrow{
		Payer:      payer,
		Payee:      payee,
		Amount:     amount,
		Memo:       memo,
		OrderId:    orderID,
		AppId:      appID,
		TtlSeconds: ttlSeconds,
	}).ValidateBasic(); err != nil {
		return types.Escrow{}, err
	}
	if err := validateParams(params, memo, "", ttlSeconds); err != nil {
		return types.Escrow{}, err
	}

	id := types.EscrowID(payer, orderID)
	if existing, found := k.GetEscrow(ctx, id); found {
		return existing, nil
	}

	if err := k.bankKeeper.SendCoins(ctx, payer, k.moduleAddress, amount); err != nil {
		return types.Escrow{}, err
	}
	now := ctx.BlockTime().Unix()
	escrow := types.Escrow{
		EscrowId:  id,
		Payer:     payer,
		Payee:     payee,
		Amount:    amount,
		Memo:      memo,
		OrderId:   orderID,
		AppId:     appID,
		Status:    types.ESCROW_STATUS_FUNDED,
		CreatedAt: now,
		ExpiresAt: now + int64(ttlSeconds),
	}
	if err := k.putEscrow(ctx, &escrow); err != nil {
		return types.Escrow{}, err
	}
	ctx.EventManager().EmitEvent(escrowEvent("mabed.payments.v1.escrow_funded", &escrow,
		sdk.NewAttribute("expires_at", fmt.Sprintf("%d", escrow.ExpiresAt)),
	))
	return escrow, nil
}

func (k Keeper) ReleaseEscrow(ctx sdk.Context, payer sdk.AccAddress, escrowID string) error {
	escrow, found := k.GetEscrow(ctx, escrowID)
	if !found {
		return types.ErrEscrowNotFound.Wrap(escrowID)
	}
	if !escrow.Payer.Equals(payer) {
		return types.ErrUnauthorized.Wrap("only the payer can release this escrow")
	}
	if escrow.Status != types.ESCROW_STATUS_FUNDED {
		return types.ErrEscrowClosed.Wrapf("escrow is %s", escrow.Status.String())
	}
	now := ctx.BlockTime().Unix()
	if now >= escrow.ExpiresAt {
		k.expireEscrow(ctx, &escrow, now)
		return types.ErrEscrowClosed.Wrap("escrow has expired and was refunded")
	}
	if err := k.bankKeeper.SendCoins(ctx, k.moduleAddress, escrow.Payee, escrow.Amount); err != nil {
		return err
	}
	escrow.Status = types.ESCROW_STATUS_RELEASED
	escrow.ClosedAt = now
	if err := k.putEscrow(ctx, &escrow); err != nil {
		return err
	}
	ctx.EventManager().EmitEvent(escrowEvent("mabed.payments.v1.escrow_released", &escrow,
		sdk.NewAttribute("closed_at", fmt.Sprintf("%d", now)),
	))
	return nil
}

func (k Keeper) RefundEscrow(ctx sdk.Context, sender sdk.AccAddress, escrowID, reason string) error {
	escrow, found := k.GetEscrow(ctx, escrowID)
	if !found {
		return types.ErrEscrowNotFound.Wrap(escrowID)
	}
	if escrow.Status != types.ESCROW_STATUS_FUNDED {
		return types.ErrEscrowClosed.Wrapf("escrow is %s", escrow.Status.String())
	}
	now := ctx.BlockTime().Unix()
	byPayee := escrow.Payee.Equals(sender)
	byPayerAfterExpiry := escrow.Payer.Equals(sender) && now >= escrow.ExpiresAt
	if !byPayee && !byPayerAfterExpiry {
		return types.ErrInvalidEscrowSend.Wrap("refund is only open to the payee or to the payer after expiry")
	}
	k.refundEscrow(ctx, &escrow, now, reason)
	return nil
}

func (k Keeper) refundEscrow(ctx sdk.Context, escrow *types.Escrow, now int64, reason string) {
	if err := k.bankKeeper.SendCoins(ctx, k.moduleAddress, escrow.Payer, escrow.Amount); err != nil {
		panic(fmt.Sprintf("payments: refund escrow %s: %v", escrow.EscrowId, err))
	}
	escrow.Status = types.ESCROW_STATUS_REFUNDED
	escrow.ClosedAt = now
	if err := k.putEscrow(ctx, escrow); err != nil {
		panic(fmt.Sprintf("payments: update escrow %s: %v", escrow.EscrowId, err))
	}
	ctx.EventManager().EmitEvent(escrowEvent("mabed.payments.v1.escrow_refunded", escrow,
		sdk.NewAttribute("closed_at", fmt.Sprintf("%d", now)),
		sdk.NewAttribute("reason", reason),
	))
}

func (k Keeper) expireEscrow(ctx sdk.Context, escrow *types.Escrow, now int64) {
	if escrow.Status != types.ESCROW_STATUS_FUNDED {
		return
	}
	if err := k.bankKeeper.SendCoins(ctx, k.moduleAddress, escrow.Payer, escrow.Amount); err != nil {
		panic(fmt.Sprintf("payments: expire escrow %s: %v", escrow.EscrowId, err))
	}
	escrow.Status = types.ESCROW_STATUS_EXPIRED
	escrow.ClosedAt = now
	if err := k.putEscrow(ctx, escrow); err != nil {
		panic(fmt.Sprintf("payments: update escrow %s: %v", escrow.EscrowId, err))
	}
	ctx.EventManager().EmitEvent(escrowEvent("mabed.payments.v1.escrow_expired", escrow,
		sdk.NewAttribute("closed_at", fmt.Sprintf("%d", now)),
	))
}

func (k Keeper) ExpireDueEscrows(ctx sdk.Context, now int64) error {
	ids, err := expiryIDs(ctx, k, types.EscrowExpiryIndex, now)
	if err != nil {
		return err
	}
	for _, id := range ids {
		escrow, found := k.GetEscrow(ctx, id)
		if !found || escrow.Status != types.ESCROW_STATUS_FUNDED {
			continue
		}
		k.expireEscrow(ctx, &escrow, now)
	}
	return nil
}
