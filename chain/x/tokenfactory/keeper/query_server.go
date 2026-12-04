package keeper

import (
	"context"

	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/mabed/mabed/x/tokenfactory/types"
)

type queryServer struct {
	Keeper
}

func NewQueryServerImpl(k Keeper) types.QueryServer { return &queryServer{Keeper: k} }

var _ types.QueryServer = (*queryServer)(nil)

func (q queryServer) Denom(goCtx context.Context, req *types.QueryDenomRequest) (*types.QueryDenomResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	info, found := q.GetDenom(ctx, req.Denom)
	if !found {
		return nil, types.ErrDenomNotFound.Wrap(req.Denom)
	}
	return &types.QueryDenomResponse{Denom: info}, nil
}

func (q queryServer) DenomsByCreator(goCtx context.Context, req *types.QueryDenomsByCreatorRequest) (*types.QueryDenomsByCreatorResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	denoms, err := q.Keeper.DenomsByCreator(ctx, req.Creator)
	if err != nil {
		return nil, err
	}
	return &types.QueryDenomsByCreatorResponse{Denoms: denoms}, nil
}

func (q queryServer) Freezes(goCtx context.Context, req *types.QueryFreezesRequest) (*types.QueryFreezesResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	if _, found := q.GetDenom(ctx, req.Denom); !found {
		return nil, types.ErrDenomNotFound.Wrap(req.Denom)
	}
	accounts, err := q.Keeper.FrozenAccounts(ctx, req.Denom)
	if err != nil {
		return nil, err
	}
	return &types.QueryFreezesResponse{Accounts: accounts}, nil
}

func (q queryServer) Params(goCtx context.Context, _ *types.QueryParamsRequest) (*types.QueryParamsResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	return &types.QueryParamsResponse{Params: q.GetParams(ctx)}, nil
}
