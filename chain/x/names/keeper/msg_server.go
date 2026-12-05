package keeper

import (
	"context"

	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/mabed/mabed/x/names/types"
)

type msgServer struct {
	Keeper
}

func NewMsgServerImpl(k Keeper) types.MsgServer { return &msgServer{Keeper: k} }

var _ types.MsgServer = (*msgServer)(nil)

func (s msgServer) ClaimName(goCtx context.Context, msg *types.MsgClaimName) (*types.MsgClaimNameResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	item, err := s.Keeper.ClaimName(ctx, msg.Owner, msg.Name)
	if err != nil {
		return nil, err
	}
	return &types.MsgClaimNameResponse{Name: item}, nil
}

func (s msgServer) ReleaseName(goCtx context.Context, msg *types.MsgReleaseName) (*types.MsgReleaseNameResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	if err := s.Keeper.ReleaseName(ctx, msg.Owner, msg.Name); err != nil {
		return nil, err
	}
	return &types.MsgReleaseNameResponse{}, nil
}
