package cli

import (
	"github.com/spf13/cobra"

	"github.com/cosmos/cosmos-sdk/client"
	"github.com/cosmos/cosmos-sdk/client/flags"
	"github.com/cosmos/cosmos-sdk/client/tx"
	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/mabed/mabed/x/nftfactory/types"
)

func GetTxCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:                        types.ModuleName,
		Short:                      "NFT factory transactions",
		DisableFlagParsing:         false,
		SuggestionsMinimumDistance: 2,
		RunE:                       client.ValidateCmd,
	}
	cmd.AddCommand(
		CmdCreateClass(),
		CmdMintNFT(),
		CmdBurnNFT(),
		CmdTransferNFT(),
	)
	return cmd
}

func CmdCreateClass() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "create-class [subdenom]",
		Short: "Create an NFT collection",
		Long: "Creates class/<creator>/<subdenom>. The creator becomes the admin unless --admin is set. " +
			"A non-zero fee is required.",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			clientCtx, err := client.GetClientTxContext(cmd)
			if err != nil {
				return err
			}
			name, _ := cmd.Flags().GetString("name")
			symbol, _ := cmd.Flags().GetString("symbol")
			description, _ := cmd.Flags().GetString("description")
			uri, _ := cmd.Flags().GetString("uri")
			uriHash, _ := cmd.Flags().GetString("uri-hash")
			adminRaw, _ := cmd.Flags().GetString("admin")
			appID, _ := cmd.Flags().GetString("app-id")
			admin := clientCtx.GetFromAddress()
			if adminRaw != "" {
				admin, err = sdk.AccAddressFromBech32(adminRaw)
				if err != nil {
					return err
				}
			}
			msg := &types.MsgCreateClass{
				Creator:     clientCtx.GetFromAddress(),
				Subdenom:    args[0],
				Name:        name,
				Symbol:      symbol,
				Description: description,
				Uri:         uri,
				UriHash:     uriHash,
				Admin:       admin,
				AppId:       appID,
			}
			return tx.GenerateOrBroadcastTxCLI(clientCtx, cmd.Flags(), msg)
		},
	}
	cmd.Flags().String("name", "", "collection display name")
	cmd.Flags().String("symbol", "", "collection symbol")
	cmd.Flags().String("description", "", "collection description")
	cmd.Flags().String("uri", "", "collection metadata URI")
	cmd.Flags().String("uri-hash", "", "metadata URI hash")
	cmd.Flags().String("admin", "", "admin address (default: --from)")
	cmd.Flags().String("app-id", "", "app namespace to link the collection to (optional)")
	flags.AddTxFlagsToCmd(cmd)
	return cmd
}

func CmdMintNFT() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "mint [class-id] [nft-id] [recipient]",
		Short: "Mint an NFT (collection admin only)",
		Args:  cobra.ExactArgs(3),
		RunE: func(cmd *cobra.Command, args []string) error {
			clientCtx, err := client.GetClientTxContext(cmd)
			if err != nil {
				return err
			}
			recipient, err := sdk.AccAddressFromBech32(args[2])
			if err != nil {
				return err
			}
			uri, _ := cmd.Flags().GetString("uri")
			uriHash, _ := cmd.Flags().GetString("uri-hash")
			msg := &types.MsgMintNFT{
				Authority: clientCtx.GetFromAddress(),
				ClassId:   args[0],
				NftId:     args[1],
				Uri:       uri,
				UriHash:   uriHash,
				Recipient: recipient,
			}
			return tx.GenerateOrBroadcastTxCLI(clientCtx, cmd.Flags(), msg)
		},
	}
	cmd.Flags().String("uri", "", "nft metadata URI")
	cmd.Flags().String("uri-hash", "", "metadata URI hash")
	flags.AddTxFlagsToCmd(cmd)
	return cmd
}

func CmdBurnNFT() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "burn [class-id] [nft-id]",
		Short: "Burn an NFT (admin or owner)",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			clientCtx, err := client.GetClientTxContext(cmd)
			if err != nil {
				return err
			}
			msg := &types.MsgBurnNFT{
				Authority: clientCtx.GetFromAddress(),
				ClassId:   args[0],
				NftId:     args[1],
			}
			return tx.GenerateOrBroadcastTxCLI(clientCtx, cmd.Flags(), msg)
		},
	}
	flags.AddTxFlagsToCmd(cmd)
	return cmd
}

func CmdTransferNFT() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "transfer [class-id] [nft-id] [recipient]",
		Short: "Transfer an NFT you own",
		Args:  cobra.ExactArgs(3),
		RunE: func(cmd *cobra.Command, args []string) error {
			clientCtx, err := client.GetClientTxContext(cmd)
			if err != nil {
				return err
			}
			recipient, err := sdk.AccAddressFromBech32(args[2])
			if err != nil {
				return err
			}
			msg := &types.MsgTransferNFT{
				Authority: clientCtx.GetFromAddress(),
				ClassId:   args[0],
				NftId:     args[1],
				Recipient: recipient,
			}
			return tx.GenerateOrBroadcastTxCLI(clientCtx, cmd.Flags(), msg)
		},
	}
	flags.AddTxFlagsToCmd(cmd)
	return cmd
}
