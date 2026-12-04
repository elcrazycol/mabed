package keeper

import (
	"context"

	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/mabed/mabed/x/nftfactory/types"
)

type queryServer struct {
	Keeper
}

func NewQueryServerImpl(k Keeper) types.QueryServer { return &queryServer{Keeper: k} }

var _ types.QueryServer = (*queryServer)(nil)

func (q queryServer) ClassInfo(goCtx context.Context, req *types.QueryClassInfoRequest) (*types.QueryClassInfoResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	info, found := q.GetClassInfo(ctx, req.ClassId)
	if !found {
		return nil, types.ErrClassNotFound.Wrap(req.ClassId)
	}
	return &types.QueryClassInfoResponse{Class: info}, nil
}

func (q queryServer) ClassesByCreator(goCtx context.Context, req *types.QueryClassesByCreatorRequest) (*types.QueryClassesByCreatorResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	classes, err := q.Keeper.ClassesByCreator(ctx, req.Creator)
	if err != nil {
		return nil, err
	}
	return &types.QueryClassesByCreatorResponse{Classes: classes}, nil
}

func (q queryServer) NFT(goCtx context.Context, req *types.QueryNFTRequest) (*types.QueryNFTResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	record, found := q.GetNFT(ctx, req.ClassId, req.NftId)
	if !found {
		return nil, types.ErrNFTNotFound.Wrap(req.NftId)
	}
	return &types.QueryNFTResponse{Nft: record}, nil
}

func (q queryServer) NFTsByClass(goCtx context.Context, req *types.QueryNFTsByClassRequest) (*types.QueryNFTsByClassResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	if _, found := q.GetClassInfo(ctx, req.ClassId); !found {
		return nil, types.ErrClassNotFound.Wrap(req.ClassId)
	}
	records, err := q.Keeper.NFTsByClass(ctx, req.ClassId)
	if err != nil {
		return nil, err
	}
	return &types.QueryNFTsByClassResponse{Nfts: records}, nil
}

func (q queryServer) NFTsByOwner(goCtx context.Context, req *types.QueryNFTsByOwnerRequest) (*types.QueryNFTsByOwnerResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	if _, found := q.GetClassInfo(ctx, req.ClassId); !found {
		return nil, types.ErrClassNotFound.Wrap(req.ClassId)
	}
	records, err := q.Keeper.NFTsByOwner(ctx, req.ClassId, req.Owner)
	if err != nil {
		return nil, err
	}
	return &types.QueryNFTsByOwnerResponse{Nfts: records}, nil
}

func (q queryServer) Params(goCtx context.Context, _ *types.QueryParamsRequest) (*types.QueryParamsResponse, error) {
	ctx := sdk.UnwrapSDKContext(goCtx)
	return &types.QueryParamsResponse{Params: q.GetParams(ctx)}, nil
}
