package cli

import (
	"github.com/spf13/cobra"

	"github.com/cosmos/cosmos-sdk/client"
	"github.com/cosmos/cosmos-sdk/client/flags"
	"github.com/cosmos/cosmos-sdk/client/tx"

	"github.com/mabed/mabed/x/fees/types"
)

func GetTxCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:                        types.ModuleName,
		Short:                      "Fee policy transactions",
		DisableFlagParsing:         false,
		SuggestionsMinimumDistance: 2,
		RunE:                       client.ValidateCmd,
	}
	cmd.AddCommand(CmdProposeFeeToken(), CmdReviewFeeToken())
	return cmd
}

func CmdProposeFeeToken() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "propose-fee-token [denom] [price_umbd]",
		Short: "Propose a token as a fee asset (token admin only)",
		Long: "Proposes a price in umbd per whole token unit. The fee operator reviews " +
			"the proposal; approval adds the token to the fee allowlist.",
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			clientCtx, err := client.GetClientTxContext(cmd)
			if err != nil {
				return err
			}
			msg := &types.MsgProposeFeeToken{
				Proposer:  clientCtx.GetFromAddress(),
				Denom:     args[0],
				PriceUmbd: args[1],
			}
			return tx.GenerateOrBroadcastTxCLI(clientCtx, cmd.Flags(), msg)
		},
	}
	flags.AddTxFlagsToCmd(cmd)
	return cmd
}

func CmdReviewFeeToken() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "review-fee-token [denom] [approve|reject]",
		Short: "Approve or reject a fee-token proposal (operator only)",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			clientCtx, err := client.GetClientTxContext(cmd)
			if err != nil {
				return err
			}
			var approve bool
			switch args[1] {
			case "approve":
				approve = true
			case "reject":
				approve = false
			default:
				return types.ErrInvalidFeeTable.Wrap("use approve or reject")
			}
			msg := &types.MsgReviewFeeToken{
				Authority: clientCtx.GetFromAddress(),
				Denom:     args[0],
				Approve:   approve,
			}
			return tx.GenerateOrBroadcastTxCLI(clientCtx, cmd.Flags(), msg)
		},
	}
	flags.AddTxFlagsToCmd(cmd)
	return cmd
}
