package keeper

import (
	"context"

	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/mabed/mabed/x/names/types"
)

type queryServer struct {
	Keeper
}

func NewQueryServerImpl(k Keeper) types.QueryServer { return &queryServer{Keeper: k} }

var _ types.QueryServer = (*queryServer)(nil)

func (q queryServer) Name(goCtx context.Context, req *types.QueryNameRequest) (*types.QueryNameResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	item, found := q.GetName(ctx, req.Name)
	if !found {
		return nil, types.ErrNameNotFound.Wrap(req.Name)
	}
	return &types.QueryNameResponse{Name: item}, nil
}

func (q queryServer) NameByOwner(goCtx context.Context, req *types.QueryNameByOwnerRequest) (*types.QueryNameByOwnerResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	item, found := q.GetNameByOwner(ctx, req.Owner)
	if !found {
		return nil, types.ErrNameNotFound.Wrap(req.Owner.String())
	}
	return &types.QueryNameByOwnerResponse{Name: item}, nil
}

func (q queryServer) Params(goCtx context.Context, _ *types.QueryParamsRequest) (*types.QueryParamsResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	return &types.QueryParamsResponse{Params: q.GetParams(ctx)}, nil
}
