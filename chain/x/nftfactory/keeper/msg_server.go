package keeper

import (
	"context"

	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/mabed/mabed/x/nftfactory/types"
)

type msgServer struct {
	Keeper
}

func NewMsgServerImpl(k Keeper) types.MsgServer { return &msgServer{Keeper: k} }

var _ types.MsgServer = (*msgServer)(nil)

func (s msgServer) CreateClass(goCtx context.Context, msg *types.MsgCreateClass) (*types.MsgCreateClassResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	classID, err := s.Keeper.CreateClass(ctx, msg.Creator, msg.Subdenom, msg.Name, msg.Symbol, msg.Description, msg.Uri, msg.UriHash, msg.Admin, msg.AppId)
	if err != nil {
		return nil, err
	}
	return &types.MsgCreateClassResponse{ClassId: classID}, nil
}

func (s msgServer) MintNFT(goCtx context.Context, msg *types.MsgMintNFT) (*types.MsgMintNFTResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	if err := s.Keeper.MintNFT(ctx, msg.Authority, msg.ClassId, msg.NftId, msg.Uri, msg.UriHash, msg.Recipient); err != nil {
		return nil, err
	}
	return &types.MsgMintNFTResponse{}, nil
}

func (s msgServer) BurnNFT(goCtx context.Context, msg *types.MsgBurnNFT) (*types.MsgBurnNFTResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	if err := s.Keeper.BurnNFT(ctx, msg.Authority, msg.ClassId, msg.NftId); err != nil {
		return nil, err
	}
	return &types.MsgBurnNFTResponse{}, nil
}

func (s msgServer) TransferNFT(goCtx context.Context, msg *types.MsgTransferNFT) (*types.MsgTransferNFTResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	if err := s.Keeper.TransferNFT(ctx, msg.Authority, msg.ClassId, msg.NftId, msg.Recipient); err != nil {
		return nil, err
	}
	return &types.MsgTransferNFTResponse{}, nil
}
