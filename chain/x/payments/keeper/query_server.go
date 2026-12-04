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
