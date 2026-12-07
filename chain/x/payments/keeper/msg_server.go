package keeper

import (
	"context"

	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/mabed/mabed/x/payments/types"
)

type msgServer struct {
	Keeper
}

func NewMsgServerImpl(k Keeper) types.MsgServer { return &msgServer{Keeper: k} }

var _ types.MsgServer = (*msgServer)(nil)

func (s msgServer) Transfer(goCtx context.Context, msg *types.MsgTransfer) (*types.MsgTransferResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	height, err := s.Keeper.Transfer(ctx, msg.Sender, msg.Recipient, msg.Amount, msg.Memo, msg.OrderId)
	if err != nil {
		return nil, err
	}
	return &types.MsgTransferResponse{Height: height}, nil
}

func (s msgServer) CreateIntent(goCtx context.Context, msg *types.MsgCreateIntent) (*types.MsgCreateIntentResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	intent, err := s.Keeper.CreateIntent(
		ctx,
		msg.Payee,
		msg.Payer,
		sdk.Coins(msg.Amount),
		msg.Memo,
		msg.Metadata,
		msg.OrderId,
		msg.AppId,
		msg.TtlSeconds,
		msg.Instant,
	)
	if err != nil {
		return nil, err
	}
	return &types.MsgCreateIntentResponse{IntentId: intent.IntentId}, nil
}

func (s msgServer) PayIntent(goCtx context.Context, msg *types.MsgPayIntent) (*types.MsgPayIntentResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	height, err := s.Keeper.PayIntent(ctx, msg.Payer, msg.IntentId, sdk.Coins(msg.Amount))
	if err != nil {
		return nil, err
	}
	return &types.MsgPayIntentResponse{Height: height}, nil
}

func (s msgServer) SettleIntent(goCtx context.Context, msg *types.MsgSettleIntent) (*types.MsgSettleIntentResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	if err := s.Keeper.SettleIntent(ctx, msg.Payee, msg.IntentId); err != nil {
		return nil, err
	}
	return &types.MsgSettleIntentResponse{}, nil
}

func (s msgServer) RefundIntent(goCtx context.Context, msg *types.MsgRefundIntent) (*types.MsgRefundIntentResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	if err := s.Keeper.RefundIntent(ctx, msg.Payee, msg.IntentId, msg.Reason); err != nil {
		return nil, err
	}
	return &types.MsgRefundIntentResponse{}, nil
}

func (s msgServer) CancelIntent(goCtx context.Context, msg *types.MsgCancelIntent) (*types.MsgCancelIntentResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	if err := s.Keeper.CancelIntent(ctx, msg.Payee, msg.IntentId); err != nil {
		return nil, err
	}
	return &types.MsgCancelIntentResponse{}, nil
}

func (s msgServer) CreateEscrow(goCtx context.Context, msg *types.MsgCreateEscrow) (*types.MsgCreateEscrowResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	escrow, err := s.Keeper.CreateEscrow(
		ctx,
		msg.Payer,
		msg.Payee,
		sdk.Coins(msg.Amount),
		msg.Memo,
		msg.OrderId,
		msg.AppId,
		msg.TtlSeconds,
	)
	if err != nil {
		return nil, err
	}
	return &types.MsgCreateEscrowResponse{EscrowId: escrow.EscrowId}, nil
}

func (s msgServer) ReleaseEscrow(goCtx context.Context, msg *types.MsgReleaseEscrow) (*types.MsgReleaseEscrowResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	if err := s.Keeper.ReleaseEscrow(ctx, msg.Payer, msg.EscrowId); err != nil {
		return nil, err
	}
	return &types.MsgReleaseEscrowResponse{}, nil
}

func (s msgServer) RefundEscrow(goCtx context.Context, msg *types.MsgRefundEscrow) (*types.MsgRefundEscrowResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	if err := s.Keeper.RefundEscrow(ctx, msg.Sender, msg.EscrowId, msg.Reason); err != nil {
		return nil, err
	}
	return &types.MsgRefundEscrowResponse{}, nil
}

func (s msgServer) CreateMandate(goCtx context.Context, msg *types.MsgCreateMandate) (*types.MsgCreateMandateResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	mandate, err := s.Keeper.CreateMandate(
		ctx,
		msg.Owner,
		msg.Payee,
		msg.Denom,
		msg.LimitPerPeriod,
		msg.PeriodSeconds,
		msg.MaxCharges,
		msg.Memo,
		msg.AppId,
		msg.OrderId,
		msg.ExpiresAt,
	)
	if err != nil {
		return nil, err
	}
	return &types.MsgCreateMandateResponse{MandateId: mandate.MandateId}, nil
}

func (s msgServer) ChargeMandate(goCtx context.Context, msg *types.MsgChargeMandate) (*types.MsgChargeMandateResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	height, err := s.Keeper.ChargeMandate(ctx, msg.Payee, msg.MandateId, msg.Amount, msg.OrderId)
	if err != nil {
		return nil, err
	}
	return &types.MsgChargeMandateResponse{Height: height}, nil
}

func (s msgServer) RevokeMandate(goCtx context.Context, msg *types.MsgRevokeMandate) (*types.MsgRevokeMandateResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	if err := s.Keeper.RevokeMandate(ctx, msg.Owner, msg.MandateId); err != nil {
		return nil, err
	}
	return &types.MsgRevokeMandateResponse{}, nil
}
