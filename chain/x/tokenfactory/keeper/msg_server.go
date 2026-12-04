package keeper

import (
	"context"

	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/mabed/mabed/x/tokenfactory/types"
)

type msgServer struct {
	Keeper
}

func NewMsgServerImpl(k Keeper) types.MsgServer { return &msgServer{Keeper: k} }

var _ types.MsgServer = (*msgServer)(nil)

func (s msgServer) CreateDenom(goCtx context.Context, msg *types.MsgCreateDenom) (*types.MsgCreateDenomResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	denom, err := s.Keeper.CreateDenom(ctx, msg.Creator, msg.Subdenom, msg.Name, msg.Symbol, msg.Description, msg.Uri, msg.Decimals, msg.Admin, msg.AppId)
	if err != nil {
		return nil, err
	}
	return &types.MsgCreateDenomResponse{Denom: denom}, nil
}

func (s msgServer) Mint(goCtx context.Context, msg *types.MsgMint) (*types.MsgMintResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	if err := s.Keeper.Mint(ctx, msg.Authority, msg.Denom, msg.Amount, msg.Recipient); err != nil {
		return nil, err
	}
	return &types.MsgMintResponse{}, nil
}

func (s msgServer) Burn(goCtx context.Context, msg *types.MsgBurn) (*types.MsgBurnResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	if err := s.Keeper.Burn(ctx, msg.Authority, msg.Denom, msg.Amount, msg.From); err != nil {
		return nil, err
	}
	return &types.MsgBurnResponse{}, nil
}

func (s msgServer) ChangeAdmin(goCtx context.Context, msg *types.MsgChangeAdmin) (*types.MsgChangeAdminResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	if err := s.Keeper.ChangeAdmin(ctx, msg.Authority, msg.Denom, msg.NewAdmin); err != nil {
		return nil, err
	}
	return &types.MsgChangeAdminResponse{}, nil
}

func (s msgServer) FreezeAccount(goCtx context.Context, msg *types.MsgFreezeAccount) (*types.MsgFreezeAccountResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	if err := s.Keeper.Freeze(ctx, msg.Authority, msg.Denom, msg.Account, msg.Frozen); err != nil {
		return nil, err
	}
	return &types.MsgFreezeAccountResponse{}, nil
}
