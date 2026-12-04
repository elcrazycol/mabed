package cli

import (
	"context"

	"github.com/spf13/cobra"

	"github.com/cosmos/cosmos-sdk/client"
	"github.com/cosmos/cosmos-sdk/client/flags"
	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/mabed/mabed/x/nftfactory/types"
)

func GetQueryCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:                        types.ModuleName,
		Short:                      "NFT factory queries",
		DisableFlagParsing:         false,
		SuggestionsMinimumDistance: 2,
		RunE:                       client.ValidateCmd,
	}
	cmd.AddCommand(
		CmdQueryClassInfo(),
		CmdQueryClassesByCreator(),
		CmdQueryNFT(),
		CmdQueryNFTsByClass(),
		CmdQueryNFTsByOwner(),
		CmdQueryParams(),
	)
	return cmd
}

func CmdQueryClassInfo() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "class [class-id]",
		Short: "Query an NFT collection",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			clientCtx, err := client.GetClientQueryContext(cmd)
			if err != nil {
				return err
			}
			res, err := types.NewQueryClient(clientCtx).ClassInfo(context.Background(), &types.QueryClassInfoRequest{ClassId: args[0]})
			if err != nil {
				return err
			}
			return clientCtx.PrintProto(res)
		},
	}
	flags.AddQueryFlagsToCmd(cmd)
	return cmd
}

func CmdQueryClassesByCreator() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "classes-by-creator [creator]",
		Short: "List collections created by an address",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			clientCtx, err := client.GetClientQueryContext(cmd)
			if err != nil {
				return err
			}
			creator, err := sdk.AccAddressFromBech32(args[0])
			if err != nil {
				return err
			}
			res, err := types.NewQueryClient(clientCtx).ClassesByCreator(context.Background(), &types.QueryClassesByCreatorRequest{Creator: creator})
			if err != nil {
				return err
			}
			return clientCtx.PrintProto(res)
		},
	}
	flags.AddQueryFlagsToCmd(cmd)
	return cmd
}

func CmdQueryNFT() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "nft [class-id] [nft-id]",
		Short: "Query an NFT and its owner",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			clientCtx, err := client.GetClientQueryContext(cmd)
			if err != nil {
				return err
			}
			res, err := types.NewQueryClient(clientCtx).NFT(context.Background(), &types.QueryNFTRequest{ClassId: args[0], NftId: args[1]})
			if err != nil {
				return err
			}
			return clientCtx.PrintProto(res)
		},
	}
	flags.AddQueryFlagsToCmd(cmd)
	return cmd
}

func CmdQueryNFTsByClass() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "nfts [class-id]",
		Short: "List all NFTs in a collection",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			clientCtx, err := client.GetClientQueryContext(cmd)
			if err != nil {
				return err
			}
			res, err := types.NewQueryClient(clientCtx).NFTsByClass(context.Background(), &types.QueryNFTsByClassRequest{ClassId: args[0]})
			if err != nil {
				return err
			}
			return clientCtx.PrintProto(res)
		},
	}
	flags.AddQueryFlagsToCmd(cmd)
	return cmd
}

func CmdQueryNFTsByOwner() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "owned [class-id] [owner]",
		Short: "List NFTs of a collection owned by an address",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			clientCtx, err := client.GetClientQueryContext(cmd)
			if err != nil {
				return err
			}
			owner, err := sdk.AccAddressFromBech32(args[1])
			if err != nil {
				return err
			}
			res, err := types.NewQueryClient(clientCtx).NFTsByOwner(context.Background(), &types.QueryNFTsByOwnerRequest{ClassId: args[0], Owner: owner})
			if err != nil {
				return err
			}
			return clientCtx.PrintProto(res)
		},
	}
	flags.AddQueryFlagsToCmd(cmd)
	return cmd
}

func CmdQueryParams() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "params",
		Short: "Query NFT factory params",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			clientCtx, err := client.GetClientQueryContext(cmd)
			if err != nil {
				return err
			}
			res, err := types.NewQueryClient(clientCtx).Params(context.Background(), &types.QueryParamsRequest{})
			if err != nil {
				return err
			}
			return clientCtx.PrintProto(res)
		},
	}
	flags.AddQueryFlagsToCmd(cmd)
	return cmd
}
