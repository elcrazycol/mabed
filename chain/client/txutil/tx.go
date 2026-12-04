// Package txutil contains the small amount of transaction plumbing that the
// module CLIs share.
package txutil

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/cosmos/cosmos-sdk/client"
	"github.com/cosmos/cosmos-sdk/client/tx"
	sdk "github.com/cosmos/cosmos-sdk/types"
)

// AddAccountFlag lets a command act on behalf of an account that is not the
// signing key's address. This is what makes key rotation usable: after a
// rotation the signer is the new key, while the account address stays the same.
func AddAccountFlag(cmd *cobra.Command) {
	cmd.Flags().String("account", "", "account address to act as (default: the --from address)")
}

// ResolveAccount returns the --account flag or the --from address.
func ResolveAccount(cmd *cobra.Command, clientCtx client.Context) (sdk.AccAddress, error) {
	raw, err := cmd.Flags().GetString("account")
	if err != nil {
		return nil, err
	}
	if raw == "" {
		return clientCtx.GetFromAddress(), nil
	}
	return sdk.AccAddressFromBech32(raw)
}

// Broadcast signs and broadcasts msgs on behalf of account. When the signing
// key's address differs from the account, the transaction's account number and
// sequence are read for the account, not for the key. Signing is done by the
// --from key, so the chain can verify it against the account's active key.
func Broadcast(clientCtx client.Context, cmd *cobra.Command, account sdk.AccAddress, msgs ...sdk.Msg) error {
	if account.Equals(clientCtx.GetFromAddress()) {
		return tx.GenerateOrBroadcastTxCLI(clientCtx, cmd.Flags(), msgs...)
	}

	txf, err := tx.NewFactoryCLI(clientCtx, cmd.Flags())
	if err != nil {
		return err
	}
	num, seq, err := clientCtx.AccountRetriever.GetAccountNumberSequence(clientCtx, account)
	if err != nil {
		return fmt.Errorf("cannot read account %s: %w", account, err)
	}
	txf = txf.WithAccountNumber(num).WithSequence(seq)

	builder, err := txf.BuildUnsignedTx(msgs...)
	if err != nil {
		return err
	}
	if err := tx.Sign(context.Background(), txf, clientCtx.FromName, builder, true); err != nil {
		return err
	}
	txBytes, err := clientCtx.TxConfig.TxEncoder()(builder.GetTx())
	if err != nil {
		return err
	}
	res, err := clientCtx.BroadcastTx(txBytes)
	if err != nil {
		return err
	}
	return clientCtx.PrintProto(res)
}
