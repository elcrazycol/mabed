package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/cosmos/cosmos-sdk/client"
	"github.com/cosmos/cosmos-sdk/client/flags"
	"github.com/cosmos/cosmos-sdk/client/tx"
	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/mabed/mabed/x/tokenfactory/types"
)

func GetTxCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:                        types.ModuleName,
		Short:                      "Token factory transactions",
		DisableFlagParsing:         false,
		SuggestionsMinimumDistance: 2,
		RunE:                       client.ValidateCmd,
	}
	cmd.AddCommand(
		CmdCreateDenom(),
		CmdMint(),
		CmdBurn(),
		CmdChangeAdmin(),
		CmdFreeze(),
	)
	return cmd
}

func CmdCreateDenom() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "create-denom [subdenom]",
		Short: "Create an app token and its bank metadata",
		Long: "Creates factory/<creator>/<subdenom>. The creator becomes the admin unless --admin is set. " +
			"A non-zero fee is required to keep token creation from being free state bloat.",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			clientCtx, err := client.GetClientTxContext(cmd)
			if err != nil {
				return err
			}
			name, err := cmd.Flags().GetString("name")
			if err != nil {
				return err
			}
			symbol, err := cmd.Flags().GetString("symbol")
			if err != nil {
				return err
			}
			description, err := cmd.Flags().GetString("description")
			if err != nil {
				return err
			}
			uri, err := cmd.Flags().GetString("uri")
			if err != nil {
				return err
			}
			decimals, err := cmd.Flags().GetUint32("decimals")
			if err != nil {
				return err
			}
			adminRaw, err := cmd.Flags().GetString("admin")
			if err != nil {
				return err
			}
			appID, _ := cmd.Flags().GetString("app-id")
			admin := clientCtx.GetFromAddress()
			if adminRaw != "" {
				admin, err = sdk.AccAddressFromBech32(adminRaw)
				if err != nil {
					return err
				}
			}
			msg := &types.MsgCreateDenom{
				Creator:     clientCtx.GetFromAddress(),
				Subdenom:    args[0],
				Name:        name,
				Symbol:      symbol,
				Decimals:    decimals,
				Description: description,
				Uri:         uri,
				Admin:       admin,
				AppId:       appID,
			}
			return tx.GenerateOrBroadcastTxCLI(clientCtx, cmd.Flags(), msg)
		},
	}
	cmd.Flags().String("name", "", "display name in wallets")
	cmd.Flags().String("symbol", "", "ticker symbol")
	cmd.Flags().Uint32("decimals", 6, "display decimals")
	cmd.Flags().String("description", "", "description")
	cmd.Flags().String("uri", "", "metadata URI")
	cmd.Flags().String("admin", "", "admin address (default: --from)")
	cmd.Flags().String("app-id", "", "app namespace to link the token to (optional)")
	flags.AddTxFlagsToCmd(cmd)
	return cmd
}

func CmdMint() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "mint [denom] [amount] [recipient]",
		Short: "Mint tokens (admin only)",
		Args:  cobra.ExactArgs(3),
		RunE: func(cmd *cobra.Command, args []string) error {
			clientCtx, err := client.GetClientTxContext(cmd)
			if err != nil {
				return err
			}
			amount, err := sdk.ParseCoinNormalized(args[1])
			if err != nil {
				return err
			}
			recipient, err := sdk.AccAddressFromBech32(args[2])
			if err != nil {
				return err
			}
			msg := &types.MsgMint{
				Authority: clientCtx.GetFromAddress(),
				Denom:     args[0],
				Amount:    amount,
				Recipient: recipient,
			}
			return tx.GenerateOrBroadcastTxCLI(clientCtx, cmd.Flags(), msg)
		},
	}
	flags.AddTxFlagsToCmd(cmd)
	return cmd
}

func CmdBurn() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "burn [denom] [amount] [from]",
		Short: "Burn tokens held by an account (admin only)",
		Args:  cobra.ExactArgs(3),
		RunE: func(cmd *cobra.Command, args []string) error {
			clientCtx, err := client.GetClientTxContext(cmd)
			if err != nil {
				return err
			}
			amount, err := sdk.ParseCoinNormalized(args[1])
			if err != nil {
				return err
			}
			from, err := sdk.AccAddressFromBech32(args[2])
			if err != nil {
				return err
			}
			msg := &types.MsgBurn{
				Authority: clientCtx.GetFromAddress(),
				Denom:     args[0],
				Amount:    amount,
				From:      from,
			}
			return tx.GenerateOrBroadcastTxCLI(clientCtx, cmd.Flags(), msg)
		},
	}
	flags.AddTxFlagsToCmd(cmd)
	return cmd
}

func CmdChangeAdmin() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "change-admin [denom] [new-admin]",
		Short: "Transfer token administration",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			clientCtx, err := client.GetClientTxContext(cmd)
			if err != nil {
				return err
			}
			newAdmin, err := sdk.AccAddressFromBech32(args[1])
			if err != nil {
				return err
			}
			msg := &types.MsgChangeAdmin{
				Authority: clientCtx.GetFromAddress(),
				Denom:     args[0],
				NewAdmin:  newAdmin,
			}
			return tx.GenerateOrBroadcastTxCLI(clientCtx, cmd.Flags(), msg)
		},
	}
	flags.AddTxFlagsToCmd(cmd)
	return cmd
}

func CmdFreeze() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "freeze [denom] [account] [true|false]",
		Short: "Freeze or unfreeze an account for a token (admin only)",
		Args:  cobra.ExactArgs(3),
		RunE: func(cmd *cobra.Command, args []string) error {
			clientCtx, err := client.GetClientTxContext(cmd)
			if err != nil {
				return err
			}
			account, err := sdk.AccAddressFromBech32(args[1])
			if err != nil {
				return err
			}
			var frozen bool
			switch args[2] {
			case "true":
				frozen = true
			case "false":
				frozen = false
			default:
				return fmt.Errorf("third argument must be true or false")
			}
			msg := &types.MsgFreezeAccount{
				Authority: clientCtx.GetFromAddress(),
				Denom:     args[0],
				Account:   account,
				Frozen:    frozen,
			}
			return tx.GenerateOrBroadcastTxCLI(clientCtx, cmd.Flags(), msg)
		},
	}
	flags.AddTxFlagsToCmd(cmd)
	return cmd
}
