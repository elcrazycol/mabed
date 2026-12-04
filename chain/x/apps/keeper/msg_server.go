package keeper

import (
	"context"

	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/mabed/mabed/x/apps/types"
)

type msgServer struct {
	Keeper
}

func NewMsgServerImpl(k Keeper) types.MsgServer { return &msgServer{Keeper: k} }

var _ types.MsgServer = (*msgServer)(nil)

func (s msgServer) CreateApp(goCtx context.Context, msg *types.MsgCreateApp) (*types.MsgCreateAppResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	appID, err := s.Keeper.CreateApp(ctx, msg.Owner, msg.Slug, msg.Name, msg.Description, msg.Uri)
	if err != nil {
		return nil, err
	}
	return &types.MsgCreateAppResponse{AppId: appID}, nil
}

func (s msgServer) UpdateApp(goCtx context.Context, msg *types.MsgUpdateApp) (*types.MsgUpdateAppResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	if err := s.Keeper.UpdateApp(ctx, msg.Owner, msg.AppId, msg.Name, msg.Description, msg.Uri); err != nil {
		return nil, err
	}
	return &types.MsgUpdateAppResponse{}, nil
}

func (s msgServer) SetAppStatus(goCtx context.Context, msg *types.MsgSetAppStatus) (*types.MsgSetAppStatusResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	if err := s.Keeper.SetAppStatus(ctx, msg.Authority, msg.AppId, msg.Status); err != nil {
		return nil, err
	}
	return &types.MsgSetAppStatusResponse{}, nil
}
