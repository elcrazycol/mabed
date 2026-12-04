package keeper

import (
	"context"

	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/mabed/mabed/x/accounts/types"
)

type queryServer struct {
	Keeper
}

// NewQueryServerImpl returns a types.QueryServer backed by the keeper.
func NewQueryServerImpl(k Keeper) types.QueryServer {
	return &queryServer{Keeper: k}
}

var _ types.QueryServer = (*queryServer)(nil)

func (q queryServer) Account(goCtx context.Context, req *types.QueryAccountRequest) (*types.QueryAccountResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	acc, found := q.GetAccount(ctx, req.Address)
	if !found {
		return nil, types.ErrAccountNotFound.Wrap(req.Address.String())
	}
	return &types.QueryAccountResponse{Account: acc}, nil
}

func (q queryServer) AccountByKey(goCtx context.Context, req *types.QueryAccountByKeyRequest) (*types.QueryAccountByKeyResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	if _, err := types.ParseSecp256k1PubKey(req.Pubkey); err != nil {
		return nil, err
	}
	acc, found := q.GetAccountByPubKey(ctx, req.Pubkey)
	if !found {
		return nil, types.ErrKeyNotFound
	}
	return &types.QueryAccountByKeyResponse{Account: acc}, nil
}

func (q queryServer) PendingRecovery(goCtx context.Context, req *types.QueryPendingRecoveryRequest) (*types.QueryPendingRecoveryResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	rec, found := q.GetPendingRecovery(ctx, req.Address)
	if !found {
		return nil, types.ErrRecoveryNotFound
	}
	return &types.QueryPendingRecoveryResponse{Request: rec}, nil
}

func (q queryServer) Params(goCtx context.Context, _ *types.QueryParamsRequest) (*types.QueryParamsResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	return &types.QueryParamsResponse{Params: q.GetParams(ctx)}, nil
}
