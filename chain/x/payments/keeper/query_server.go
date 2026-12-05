package keeper

import (
	"context"

	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/mabed/mabed/x/payments/types"
)

type queryServer struct {
	Keeper
}

func NewQueryServerImpl(k Keeper) types.QueryServer { return &queryServer{Keeper: k} }

var _ types.QueryServer = (*queryServer)(nil)

func (q queryServer) Transfer(goCtx context.Context, req *types.QueryTransferRequest) (*types.QueryTransferResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	idx, found := q.GetOrder(ctx, req.Sender, req.OrderId)
	if !found {
		return nil, types.ErrOrderNotFound.Wrap(req.OrderId)
	}
	return &types.QueryTransferResponse{Transfer: idx}, nil
}

func (q queryServer) Params(goCtx context.Context, _ *types.QueryParamsRequest) (*types.QueryParamsResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	return &types.QueryParamsResponse{Params: q.GetParams(ctx)}, nil
}

func (q queryServer) Intent(goCtx context.Context, req *types.QueryIntentRequest) (*types.QueryIntentResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	intent, found := q.GetIntent(ctx, req.IntentId)
	if !found {
		return nil, types.ErrIntentNotFound.Wrap(req.IntentId)
	}
	return &types.QueryIntentResponse{Intent: intent}, nil
}

func (q queryServer) IntentByOrder(goCtx context.Context, req *types.QueryIntentByOrderRequest) (*types.QueryIntentResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	intent, found := q.GetIntent(ctx, types.IntentID(req.Payee, req.OrderId))
	if !found {
		return nil, types.ErrIntentNotFound.Wrap(req.OrderId)
	}
	return &types.QueryIntentResponse{Intent: intent}, nil
}

func (q queryServer) IntentsByPayee(goCtx context.Context, req *types.QueryIntentsByPayeeRequest) (*types.QueryIntentsByPayeeResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	intents, err := q.Keeper.IntentsByPayee(ctx, req.Payee, req.Status)
	if err != nil {
		return nil, err
	}
	return &types.QueryIntentsByPayeeResponse{Intents: intents}, nil
}

func (q queryServer) IntentsByPayer(goCtx context.Context, req *types.QueryIntentsByPayerRequest) (*types.QueryIntentsByPayerResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	intents, err := q.Keeper.IntentsByPayer(ctx, req.Payer, req.Status)
	if err != nil {
		return nil, err
	}
	return &types.QueryIntentsByPayerResponse{Intents: intents}, nil
}

func (q queryServer) Escrow(goCtx context.Context, req *types.QueryEscrowRequest) (*types.QueryEscrowResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	escrow, found := q.GetEscrow(ctx, req.EscrowId)
	if !found {
		return nil, types.ErrEscrowNotFound.Wrap(req.EscrowId)
	}
	return &types.QueryEscrowResponse{Escrow: escrow}, nil
}

func (q queryServer) EscrowsByPayer(goCtx context.Context, req *types.QueryEscrowsByPayerRequest) (*types.QueryEscrowsByPayerResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	escrows, err := q.Keeper.EscrowsByPayer(ctx, req.Payer, req.Status)
	if err != nil {
		return nil, err
	}
	return &types.QueryEscrowsByPayerResponse{Escrows: escrows}, nil
}

func (q queryServer) EscrowsByPayee(goCtx context.Context, req *types.QueryEscrowsByPayeeRequest) (*types.QueryEscrowsByPayeeResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	escrows, err := q.Keeper.EscrowsByPayee(ctx, req.Payee, req.Status)
	if err != nil {
		return nil, err
	}
	return &types.QueryEscrowsByPayeeResponse{Escrows: escrows}, nil
}

func (q queryServer) Mandate(goCtx context.Context, req *types.QueryMandateRequest) (*types.QueryMandateResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	mandate, found := q.GetMandate(ctx, req.MandateId)
	if !found {
		return nil, types.ErrMandateNotFound.Wrap(req.MandateId)
	}
	return &types.QueryMandateResponse{Mandate: mandate}, nil
}

func (q queryServer) MandatesByOwner(goCtx context.Context, req *types.QueryMandatesByOwnerRequest) (*types.QueryMandatesByOwnerResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	mandates, err := q.Keeper.MandatesByOwner(ctx, req.Owner, req.Status)
	if err != nil {
		return nil, err
	}
	return &types.QueryMandatesByOwnerResponse{Mandates: mandates}, nil
}

func (q queryServer) MandatesByPayee(goCtx context.Context, req *types.QueryMandatesByPayeeRequest) (*types.QueryMandatesByPayeeResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	mandates, err := q.Keeper.MandatesByPayee(ctx, req.Payee, req.Status)
	if err != nil {
		return nil, err
	}
	return &types.QueryMandatesByPayeeResponse{Mandates: mandates}, nil
}

func (q queryServer) MandateCharges(goCtx context.Context, req *types.QueryMandateChargesRequest) (*types.QueryMandateChargesResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	charges, err := q.Keeper.MandateCharges(ctx, req.MandateId)
	if err != nil {
		return nil, err
	}
	return &types.QueryMandateChargesResponse{Charges: charges}, nil
}
