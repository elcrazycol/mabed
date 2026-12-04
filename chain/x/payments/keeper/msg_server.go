package keeper

import (
	"context"

	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/mabed/mabed/x/payments/types"
)

type msgServer struct {
	Keeper
}

func NewMsgServerImpl(k Keeper) types.MsgServer { return &msgServer{Keeper: k} }

var _ types.MsgServer = (*msgServer)(nil)

func (s msgServer) Transfer(goCtx context.Context, msg *types.MsgTransfer) (*types.MsgTransferResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	height, err := s.Keeper.Transfer(ctx, msg.Sender, msg.Recipient, msg.Amount, msg.Memo, msg.OrderId)
	if err != nil {
		return nil, err
	}
	return &types.MsgTransferResponse{Height: height}, nil
}
