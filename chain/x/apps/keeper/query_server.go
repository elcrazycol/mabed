package keeper

import (
	"context"

	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/mabed/mabed/x/apps/types"
)

type queryServer struct {
	Keeper
}

func NewQueryServerImpl(k Keeper) types.QueryServer { return &queryServer{Keeper: k} }

var _ types.QueryServer = (*queryServer)(nil)

func (q queryServer) App(goCtx context.Context, req *types.QueryAppRequest) (*types.QueryAppResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	app, found := q.GetApp(ctx, req.AppId)
	if !found {
		return nil, types.ErrAppNotFound.Wrap(req.AppId)
	}
	return &types.QueryAppResponse{App: app}, nil
}

func (q queryServer) AppsByOwner(goCtx context.Context, req *types.QueryAppsByOwnerRequest) (*types.QueryAppsByOwnerResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	apps, err := q.Keeper.AppsByOwner(ctx, req.Owner)
	if err != nil {
		return nil, err
	}
	return &types.QueryAppsByOwnerResponse{Apps: apps}, nil
}

func (q queryServer) Apps(goCtx context.Context, req *types.QueryAppsRequest) (*types.QueryAppsResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	apps, err := q.Keeper.AllApps(ctx, req.Status)
	if err != nil {
		return nil, err
	}
	return &types.QueryAppsResponse{Apps: apps}, nil
}

func (q queryServer) Params(goCtx context.Context, _ *types.QueryParamsRequest) (*types.QueryParamsResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	return &types.QueryParamsResponse{Params: q.GetParams(ctx)}, nil
}
