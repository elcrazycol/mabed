package cli

import (
	"encoding/hex"
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/cosmos/cosmos-sdk/client"
	"github.com/cosmos/cosmos-sdk/client/flags"
	"github.com/cosmos/cosmos-sdk/client/tx"
	cryptotypes "github.com/cosmos/cosmos-sdk/crypto/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/tx/signing"

	"github.com/mabed/mabed/client/txutil"
	"github.com/mabed/mabed/x/accounts/types"
)

// GetTxCmd returns the transaction commands for the accounts module.
func GetTxCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:                        types.ModuleName,
		Short:                      "Account transactions",
		DisableFlagParsing:         false,
		SuggestionsMinimumDistance: 2,
		RunE:                       client.ValidateCmd,
	}
	cmd.AddCommand(
		CmdCreateAccount(),
		CmdAddKey(),
		CmdRemoveKey(),
		CmdSetGuardians(),
		CmdInitiateRecovery(),
		CmdExecuteRecovery(),
		CmdCancelRecovery(),
		CmdRecoverySignature(),
	)
	return cmd
}

// CmdCreateAccount creates a protocol account for the --from key.
func CmdCreateAccount() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "create-account",
		Short: "Create a protocol account for the --from key",
		Long: "Creates an x/accounts object whose address is derived from the --from key. " +
			"The same key signs the transaction, which proves possession before any state is written.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			clientCtx, err := client.GetClientTxContext(cmd)
			if err != nil {
				return err
			}
			guardians, err := parseGuardians(cmd)
			if err != nil {
				return err
			}
			record, err := clientCtx.Keyring.Key(clientCtx.FromName)
			if err != nil {
				return fmt.Errorf("cannot read key %q: %w", clientCtx.FromName, err)
			}
			var pubKey cryptotypes.PubKey
			if err := clientCtx.InterfaceRegistry.UnpackAny(record.PubKey, &pubKey); err != nil {
				return fmt.Errorf("cannot decode key %q: %w", clientCtx.FromName, err)
			}
			msg := &types.MsgCreateAccount{
				Creator:       clientCtx.GetFromAddress(),
				InitialPubkey: pubKey.Bytes(),
				Guardians:     guardians,
			}
			return tx.GenerateOrBroadcastTxCLI(clientCtx, cmd.Flags(), msg)
		},
	}
	addGuardianFlags(cmd)
	flags.AddTxFlagsToCmd(cmd)
	return cmd
}

// CmdAddKey adds a read-only key or rotates the active key.
func CmdAddKey() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "add-key [pubkey-hex] [active|readonly]",
		Short: "Add a key to the --account, or rotate its active key",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			clientCtx, err := client.GetClientTxContext(cmd)
			if err != nil {
				return err
			}
			account, err := txutil.ResolveAccount(cmd, clientCtx)
			if err != nil {
				return err
			}
			pubkey, err := decodeHex(args[0])
			if err != nil {
				return err
			}
			var role types.KeyRole
			switch strings.ToLower(args[1]) {
			case "active":
				role = types.KEY_ROLE_ACTIVE
			case "readonly":
				role = types.KEY_ROLE_READONLY
			default:
				return fmt.Errorf("role must be active or readonly")
			}
			msg := &types.MsgAddKey{
				Authority: account,
				Account:   account,
				NewPubkey: pubkey,
				Role:      role,
			}
			return txutil.Broadcast(clientCtx, cmd, account, msg)
		},
	}
	txutil.AddAccountFlag(cmd)
	flags.AddTxFlagsToCmd(cmd)
	return cmd
}

func CmdRemoveKey() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "remove-key [pubkey-hex]",
		Short: "Remove a non-active key from the --account",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			clientCtx, err := client.GetClientTxContext(cmd)
			if err != nil {
				return err
			}
			account, err := txutil.ResolveAccount(cmd, clientCtx)
			if err != nil {
				return err
			}
			pubkey, err := decodeHex(args[0])
			if err != nil {
				return err
			}
			msg := &types.MsgRemoveKey{Authority: account, Account: account, Pubkey: pubkey}
			return txutil.Broadcast(clientCtx, cmd, account, msg)
		},
	}
	txutil.AddAccountFlag(cmd)
	flags.AddTxFlagsToCmd(cmd)
	return cmd
}

func CmdSetGuardians() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "set-guardians",
		Short: "Replace the recovery policy of the --account",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			clientCtx, err := client.GetClientTxContext(cmd)
			if err != nil {
				return err
			}
			account, err := txutil.ResolveAccount(cmd, clientCtx)
			if err != nil {
				return err
			}
			guardians, err := parseGuardians(cmd)
			if err != nil {
				return err
			}
			msg := &types.MsgSetGuardians{Authority: account, Account: account, Guardians: guardians}
			return txutil.Broadcast(clientCtx, cmd, account, msg)
		},
	}
	txutil.AddAccountFlag(cmd)
	addGuardianFlags(cmd)
	flags.AddTxFlagsToCmd(cmd)
	return cmd
}

func CmdInitiateRecovery() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "initiate-recovery [account] [new-pubkey-hex] [recovery-id-hex]",
		Short: "Start a key recovery with guardian approvals",
		Long: "Starts a recovery that becomes executable after the account's timelock. " +
			"Guardian approvals are collected off-chain and passed as --approval pubkey_hex:signature_hex. " +
			"The --from key only pays for the transaction and can be any account.",
		Args: cobra.ExactArgs(3),
		RunE: func(cmd *cobra.Command, args []string) error {
			clientCtx, err := client.GetClientTxContext(cmd)
			if err != nil {
				return err
			}
			account, err := sdk.AccAddressFromBech32(args[0])
			if err != nil {
				return err
			}
			newPubkey, err := decodeHex(args[1])
			if err != nil {
				return err
			}
			recoveryID, err := decodeHex(args[2])
			if err != nil {
				return err
			}
			rawApprovals, err := cmd.Flags().GetStringArray("approval")
			if err != nil {
				return err
			}
			approvals, err := parseApprovals(rawApprovals)
			if err != nil {
				return err
			}
			msg := &types.MsgInitiateRecovery{
				Sender:     clientCtx.GetFromAddress(),
				Account:    account,
				NewPubkey:  newPubkey,
				RecoveryId: recoveryID,
				Approvals:  approvals,
			}
			return tx.GenerateOrBroadcastTxCLI(clientCtx, cmd.Flags(), msg)
		},
	}
	cmd.Flags().StringArray("approval", nil, "guardian approval as pubkey_hex:signature_hex (repeatable)")
	flags.AddTxFlagsToCmd(cmd)
	return cmd
}

func CmdExecuteRecovery() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "execute-recovery [account]",
		Short: "Execute a recovery after its timelock",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			clientCtx, err := client.GetClientTxContext(cmd)
			if err != nil {
				return err
			}
			account, err := sdk.AccAddressFromBech32(args[0])
			if err != nil {
				return err
			}
			msg := &types.MsgExecuteRecovery{Sender: clientCtx.GetFromAddress(), Account: account}
			return tx.GenerateOrBroadcastTxCLI(clientCtx, cmd.Flags(), msg)
		},
	}
	flags.AddTxFlagsToCmd(cmd)
	return cmd
}

func CmdCancelRecovery() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "cancel-recovery",
		Short: "Cancel a pending recovery (active key only)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			clientCtx, err := client.GetClientTxContext(cmd)
			if err != nil {
				return err
			}
			account, err := txutil.ResolveAccount(cmd, clientCtx)
			if err != nil {
				return err
			}
			msg := &types.MsgCancelRecovery{Authority: account, Account: account}
			return txutil.Broadcast(clientCtx, cmd, account, msg)
		},
	}
	txutil.AddAccountFlag(cmd)
	flags.AddTxFlagsToCmd(cmd)
	return cmd
}

// CmdRecoverySignature prints a guardian approval for a recovery. It does not
// broadcast anything; the operator collects approvals and submits them once.
func CmdRecoverySignature() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "recovery-signature [account] [new-pubkey-hex] [recovery-id-hex]",
		Short: "Sign a recovery request with the --from key and print pubkey:signature",
		Args:  cobra.ExactArgs(3),
		RunE: func(cmd *cobra.Command, args []string) error {
			clientCtx, err := client.GetClientTxContext(cmd)
			if err != nil {
				return err
			}
			account, err := sdk.AccAddressFromBech32(args[0])
			if err != nil {
				return err
			}
			newPubkey, err := decodeHex(args[1])
			if err != nil {
				return err
			}
			recoveryID, err := decodeHex(args[2])
			if err != nil {
				return err
			}
			signBytes := types.RecoverySignBytes(account, newPubkey, recoveryID)
			sig, pk, err := clientCtx.Keyring.Sign(clientCtx.FromName, signBytes, signing.SignMode_SIGN_MODE_DIRECT)
			if err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "%x:%x\n", pk.Bytes(), sig)
			return nil
		},
	}
	flags.AddTxFlagsToCmd(cmd)
	return cmd
}

func addGuardianFlags(cmd *cobra.Command) {
	cmd.Flags().StringArray("guardian", nil, "guardian public key in hex (repeatable)")
	cmd.Flags().Uint32("threshold", 0, "number of guardian approvals required")
	cmd.Flags().Uint64("timelock", 0, "recovery timelock in seconds (0 = module default)")
}

func parseGuardians(cmd *cobra.Command) (types.Guardians, error) {
	raw, err := cmd.Flags().GetStringArray("guardian")
	if err != nil {
		return types.Guardians{}, err
	}
	threshold, err := cmd.Flags().GetUint32("threshold")
	if err != nil {
		return types.Guardians{}, err
	}
	timelock, err := cmd.Flags().GetUint64("timelock")
	if err != nil {
		return types.Guardians{}, err
	}
	g := types.Guardians{Threshold: threshold, TimelockSeconds: timelock}
	for _, key := range raw {
		bz, err := decodeHex(key)
		if err != nil {
			return types.Guardians{}, err
		}
		g.Keys = append(g.Keys, bz)
	}
	return g, nil
}

func parseApprovals(raw []string) ([]types.GuardianApproval, error) {
	out := make([]types.GuardianApproval, 0, len(raw))
	for _, item := range raw {
		parts := strings.SplitN(item, ":", 2)
		if len(parts) != 2 {
			return nil, fmt.Errorf("approval must be pubkey_hex:signature_hex, got %q", item)
		}
		pubkey, err := decodeHex(parts[0])
		if err != nil {
			return nil, err
		}
		sig, err := decodeHex(parts[1])
		if err != nil {
			return nil, err
		}
		out = append(out, types.GuardianApproval{GuardianPubkey: pubkey, Signature: sig})
	}
	return out, nil
}

func decodeHex(s string) ([]byte, error) {
	bz, err := hex.DecodeString(strings.TrimPrefix(strings.TrimPrefix(s, "0x"), "0X"))
	if err != nil {
		return nil, fmt.Errorf("invalid hex %q: %w", s, err)
	}
	return bz, nil
}
