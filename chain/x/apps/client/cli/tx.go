package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/cosmos/cosmos-sdk/client"
	"github.com/cosmos/cosmos-sdk/client/flags"
	"github.com/cosmos/cosmos-sdk/client/tx"

	"github.com/mabed/mabed/x/apps/types"
)

func GetTxCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:                        types.ModuleName,
		Short:                      "App namespace transactions",
		DisableFlagParsing:         false,
		SuggestionsMinimumDistance: 2,
		RunE:                       client.ValidateCmd,
	}
	cmd.AddCommand(CmdCreateApp(), CmdUpdateApp(), CmdSetStatus())
	return cmd
}

func CmdCreateApp() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "create-app [slug]",
		Short: "Create an app namespace",
		Long: "Creates app/<owner>/<slug>. Tokens and NFT collections can then be linked to this app. " +
			"A non-zero fee is required.",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			clientCtx, err := client.GetClientTxContext(cmd)
			if err != nil {
				return err
			}
			name, _ := cmd.Flags().GetString("name")
			description, _ := cmd.Flags().GetString("description")
			uri, _ := cmd.Flags().GetString("uri")
			msg := &types.MsgCreateApp{
				Owner:       clientCtx.GetFromAddress(),
				Slug:        args[0],
				Name:        name,
				Description: description,
				Uri:         uri,
			}
			return tx.GenerateOrBroadcastTxCLI(clientCtx, cmd.Flags(), msg)
		},
	}
	cmd.Flags().String("name", "", "app display name")
	cmd.Flags().String("description", "", "app description")
	cmd.Flags().String("uri", "", "app metadata URI")
	flags.AddTxFlagsToCmd(cmd)
	return cmd
}

func CmdUpdateApp() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "update-app [app-id]",
		Short: "Update an app's metadata",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			clientCtx, err := client.GetClientTxContext(cmd)
			if err != nil {
				return err
			}
			name, _ := cmd.Flags().GetString("name")
			description, _ := cmd.Flags().GetString("description")
			uri, _ := cmd.Flags().GetString("uri")
			msg := &types.MsgUpdateApp{
				Owner:       clientCtx.GetFromAddress(),
				AppId:       args[0],
				Name:        name,
				Description: description,
				Uri:         uri,
			}
			return tx.GenerateOrBroadcastTxCLI(clientCtx, cmd.Flags(), msg)
		},
	}
	cmd.Flags().String("name", "", "app display name")
	cmd.Flags().String("description", "", "app description")
	cmd.Flags().String("uri", "", "app metadata URI")
	flags.AddTxFlagsToCmd(cmd)
	return cmd
}

func CmdSetStatus() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "set-status [app-id] [active|frozen]",
		Short: "Freeze or unfreeze an app (operator only)",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			clientCtx, err := client.GetClientTxContext(cmd)
			if err != nil {
				return err
			}
			var status types.AppStatus
			switch args[1] {
			case "active":
				status = types.APP_STATUS_ACTIVE
			case "frozen":
				status = types.APP_STATUS_FROZEN
			default:
				return fmt.Errorf("status must be active or frozen")
			}
			msg := &types.MsgSetAppStatus{
				Authority: clientCtx.GetFromAddress(),
				AppId:     args[0],
				Status:    status,
			}
			return tx.GenerateOrBroadcastTxCLI(clientCtx, cmd.Flags(), msg)
		},
	}
	flags.AddTxFlagsToCmd(cmd)
	return cmd
}
