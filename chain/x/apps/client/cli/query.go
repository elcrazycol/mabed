package cli

import (
	"context"

	"github.com/spf13/cobra"

	"github.com/cosmos/cosmos-sdk/client"
	"github.com/cosmos/cosmos-sdk/client/flags"
	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/mabed/mabed/x/apps/types"
)

func GetQueryCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:                        types.ModuleName,
		Short:                      "App namespace queries",
		DisableFlagParsing:         false,
		SuggestionsMinimumDistance: 2,
		RunE:                       client.ValidateCmd,
	}
	cmd.AddCommand(CmdQueryApp(), CmdQueryAppsByOwner(), CmdQueryApps(), CmdQueryParams())
	return cmd
}

func CmdQueryApp() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "app [app-id]",
		Short: "Query an app namespace",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			clientCtx, err := client.GetClientQueryContext(cmd)
			if err != nil {
				return err
			}
			res, err := types.NewQueryClient(clientCtx).App(context.Background(), &types.QueryAppRequest{AppId: args[0]})
			if err != nil {
				return err
			}
			return clientCtx.PrintProto(res)
		},
	}
	flags.AddQueryFlagsToCmd(cmd)
	return cmd
}

func CmdQueryAppsByOwner() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "apps-by-owner [owner]",
		Short: "List apps owned by an address",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			clientCtx, err := client.GetClientQueryContext(cmd)
			if err != nil {
				return err
			}
			owner, err := sdk.AccAddressFromBech32(args[0])
			if err != nil {
				return err
			}
			res, err := types.NewQueryClient(clientCtx).AppsByOwner(context.Background(), &types.QueryAppsByOwnerRequest{Owner: owner})
			if err != nil {
				return err
			}
			return clientCtx.PrintProto(res)
		},
	}
	flags.AddQueryFlagsToCmd(cmd)
	return cmd
}

func CmdQueryApps() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list [active|frozen]",
		Short: "List all app namespaces",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			clientCtx, err := client.GetClientQueryContext(cmd)
			if err != nil {
				return err
			}
			status := types.APP_STATUS_UNSPECIFIED
			if len(args) == 1 {
				switch args[0] {
				case "active":
					status = types.APP_STATUS_ACTIVE
				case "frozen":
					status = types.APP_STATUS_FROZEN
				default:
					return types.ErrInvalidStatus.Wrap("use active or frozen")
				}
			}
			res, err := types.NewQueryClient(clientCtx).Apps(context.Background(), &types.QueryAppsRequest{Status: status})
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
		Short: "Query app namespace params",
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
