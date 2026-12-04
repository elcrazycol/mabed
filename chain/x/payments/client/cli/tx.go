package cli

import (
	"github.com/spf13/cobra"

	"github.com/cosmos/cosmos-sdk/client"
	"github.com/cosmos/cosmos-sdk/client/flags"
	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/mabed/mabed/client/txutil"
	"github.com/mabed/mabed/x/payments/types"
)

func GetTxCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:                        types.ModuleName,
		Short:                      "Payment transactions",
		DisableFlagParsing:         false,
		SuggestionsMinimumDistance: 2,
		RunE:                       client.ValidateCmd,
	}
	cmd.AddCommand(CmdTransfer())
	return cmd
}

func CmdTransfer() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "transfer [recipient] [amount]",
		Short: "Send a payment with a memo and an idempotency key",
		Long: "Sends coins and optionally records an order id. Reusing an order id from the " +
			"same sender fails, so a retried request cannot charge twice.",
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			clientCtx, err := client.GetClientTxContext(cmd)
			if err != nil {
				return err
			}
			recipient, err := sdk.AccAddressFromBech32(args[0])
			if err != nil {
				return err
			}
			amount, err := sdk.ParseCoinsNormalized(args[1])
			if err != nil {
				return err
			}
			memo, err := cmd.Flags().GetString("memo")
			if err != nil {
				return err
			}
			orderID, err := cmd.Flags().GetString("order-id")
			if err != nil {
				return err
			}
			account, err := txutil.ResolveAccount(cmd, clientCtx)
			if err != nil {
				return err
			}
			msg := &types.MsgTransfer{
				Sender:    account,
				Recipient: recipient,
				Amount:    amount,
				Memo:      memo,
				OrderId:   orderID,
			}
			return txutil.Broadcast(clientCtx, cmd, account, msg)
		},
	}
	cmd.Flags().String("memo", "", "payment memo (optional)")
	txutil.AddAccountFlag(cmd)
	cmd.Flags().String("order-id", "", "idempotency key, unique per sender (optional)")
	flags.AddTxFlagsToCmd(cmd)
	return cmd
}
