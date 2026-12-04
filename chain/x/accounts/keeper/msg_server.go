package keeper

import (
	"context"

	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/mabed/mabed/x/accounts/types"
)

type msgServer struct {
	Keeper
}

// NewMsgServerImpl returns a types.MsgServer backed by the keeper.
func NewMsgServerImpl(k Keeper) types.MsgServer {
	return &msgServer{Keeper: k}
}

var _ types.MsgServer = (*msgServer)(nil)

func (s msgServer) CreateAccount(goCtx context.Context, msg *types.MsgCreateAccount) (*types.MsgCreateAccountResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	addr, err := s.Keeper.CreateAccount(ctx, msg.Creator, msg.InitialPubkey, msg.Guardians)
	if err != nil {
		return nil, err
	}
	return &types.MsgCreateAccountResponse{Address: addr}, nil
}

func (s msgServer) AddKey(goCtx context.Context, msg *types.MsgAddKey) (*types.MsgAddKeyResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	if err := s.Keeper.AddKey(ctx, msg.Authority, msg.Account, msg.NewPubkey, msg.Role); err != nil {
		return nil, err
	}
	return &types.MsgAddKeyResponse{}, nil
}

func (s msgServer) RemoveKey(goCtx context.Context, msg *types.MsgRemoveKey) (*types.MsgRemoveKeyResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	if err := s.Keeper.RemoveKey(ctx, msg.Authority, msg.Account, msg.Pubkey); err != nil {
		return nil, err
	}
	return &types.MsgRemoveKeyResponse{}, nil
}

func (s msgServer) SetGuardians(goCtx context.Context, msg *types.MsgSetGuardians) (*types.MsgSetGuardiansResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	if err := s.Keeper.SetGuardians(ctx, msg.Authority, msg.Account, msg.Guardians); err != nil {
		return nil, err
	}
	return &types.MsgSetGuardiansResponse{}, nil
}

func (s msgServer) InitiateRecovery(goCtx context.Context, msg *types.MsgInitiateRecovery) (*types.MsgInitiateRecoveryResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	executeAfter, err := s.Keeper.InitiateRecovery(ctx, msg.Sender, msg.Account, msg.NewPubkey, msg.RecoveryId, msg.Approvals)
	if err != nil {
		return nil, err
	}
	return &types.MsgInitiateRecoveryResponse{ExecuteAfter: executeAfter}, nil
}

func (s msgServer) ExecuteRecovery(goCtx context.Context, msg *types.MsgExecuteRecovery) (*types.MsgExecuteRecoveryResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	if err := s.Keeper.ExecuteRecovery(ctx, msg.Account); err != nil {
		return nil, err
	}
	return &types.MsgExecuteRecoveryResponse{}, nil
}

func (s msgServer) CancelRecovery(goCtx context.Context, msg *types.MsgCancelRecovery) (*types.MsgCancelRecoveryResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	if err := s.Keeper.CancelRecovery(ctx, msg.Authority, msg.Account); err != nil {
		return nil, err
	}
	return &types.MsgCancelRecoveryResponse{}, nil
}
