package keeper

import (
	"context"

	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/mabed/mabed/x/fees/types"
)

type queryServer struct {
	Keeper
}

func NewQueryServerImpl(k Keeper) types.QueryServer { return &queryServer{Keeper: k} }

var _ types.QueryServer = (*queryServer)(nil)

func (q queryServer) Params(goCtx context.Context, _ *types.QueryParamsRequest) (*types.QueryParamsResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	return &types.QueryParamsResponse{Params: q.GetParams(ctx)}, nil
}

func (q queryServer) FeeProposal(goCtx context.Context, req *types.QueryFeeProposalRequest) (*types.QueryFeeProposalResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	proposal, found := q.GetProposal(ctx, req.Denom)
	if !found {
		return nil, types.ErrProposalNotFound.Wrap(req.Denom)
	}
	return &types.QueryFeeProposalResponse{Proposal: proposal}, nil
}

func (q queryServer) FeeProposals(goCtx context.Context, req *types.QueryFeeProposalsRequest) (*types.QueryFeeProposalsResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	proposals, err := q.ListProposals(ctx, req.Status)
	if err != nil {
		return nil, err
	}
	return &types.QueryFeeProposalsResponse{Proposals: proposals}, nil
}
