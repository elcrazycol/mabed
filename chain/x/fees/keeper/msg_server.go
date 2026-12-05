package keeper

import (
	"context"

	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/mabed/mabed/x/fees/types"
)

type msgServer struct {
	Keeper
}

func NewMsgServerImpl(k Keeper) types.MsgServer { return &msgServer{Keeper: k} }

var _ types.MsgServer = (*msgServer)(nil)

func (s msgServer) ProposeFeeToken(goCtx context.Context, msg *types.MsgProposeFeeToken) (*types.MsgProposeFeeTokenResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	if err := s.Keeper.ProposeFeeToken(ctx, msg.Proposer, msg.Denom, msg.PriceUmbd); err != nil {
		return nil, err
	}
	return &types.MsgProposeFeeTokenResponse{}, nil
}

func (s msgServer) ReviewFeeToken(goCtx context.Context, msg *types.MsgReviewFeeToken) (*types.MsgReviewFeeTokenResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	if err := s.Keeper.ReviewFeeToken(ctx, msg.Authority, msg.Denom, msg.Approve); err != nil {
		return nil, err
	}
	return &types.MsgReviewFeeTokenResponse{}, nil
}
