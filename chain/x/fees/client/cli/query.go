package cli

import (
	"context"

	"github.com/spf13/cobra"

	"github.com/cosmos/cosmos-sdk/client"
	"github.com/cosmos/cosmos-sdk/client/flags"

	"github.com/mabed/mabed/x/fees/types"
)

func GetQueryCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:                        types.ModuleName,
		Short:                      "Fee policy queries",
		DisableFlagParsing:         false,
		SuggestionsMinimumDistance: 2,
		RunE:                       client.ValidateCmd,
	}
	cmd.AddCommand(CmdQueryParams(), CmdQueryProposal(), CmdQueryProposals())
	return cmd
}

func CmdQueryParams() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "params",
		Short: "Query the fee asset allowlist and cap",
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

func CmdQueryProposal() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "proposal [denom]",
		Short: "Query a fee-token proposal",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			clientCtx, err := client.GetClientQueryContext(cmd)
			if err != nil {
				return err
			}
			res, err := types.NewQueryClient(clientCtx).FeeProposal(context.Background(), &types.QueryFeeProposalRequest{Denom: args[0]})
			if err != nil {
				return err
			}
			return clientCtx.PrintProto(res)
		},
	}
	flags.AddQueryFlagsToCmd(cmd)
	return cmd
}

func CmdQueryProposals() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "proposals [all|pending|approved|rejected]",
		Short: "List fee-token proposals",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			clientCtx, err := client.GetClientQueryContext(cmd)
			if err != nil {
				return err
			}
			status := types.FEE_PROPOSAL_STATUS_UNSPECIFIED
			if len(args) == 1 {
				switch args[0] {
				case "all":
				case "pending":
					status = types.FEE_PROPOSAL_STATUS_PENDING
				case "approved":
					status = types.FEE_PROPOSAL_STATUS_APPROVED
				case "rejected":
					status = types.FEE_PROPOSAL_STATUS_REJECTED
				default:
					return types.ErrInvalidFeeTable.Wrap("use all, pending, approved or rejected")
				}
			}
			res, err := types.NewQueryClient(clientCtx).FeeProposals(context.Background(), &types.QueryFeeProposalsRequest{Status: status})
			if err != nil {
				return err
			}
			return clientCtx.PrintProto(res)
		},
	}
	flags.AddQueryFlagsToCmd(cmd)
	return cmd
}
