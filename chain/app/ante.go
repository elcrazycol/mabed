package app

import (
	"bytes"
	"context"

	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/x/auth/ante"
	authsigning "github.com/cosmos/cosmos-sdk/x/auth/signing"

	accountstypes "github.com/mabed/mabed/x/accounts/types"
	appstypes "github.com/mabed/mabed/x/apps/types"
	feeskeeper "github.com/mabed/mabed/x/fees/keeper"
	namestypes "github.com/mabed/mabed/x/names/types"
	nftfactorytypes "github.com/mabed/mabed/x/nftfactory/types"
	tokenfactorytypes "github.com/mabed/mabed/x/tokenfactory/types"
)

// AuthAccountKeeper is the part of x/auth the account decorator needs.
type AuthAccountKeeper interface {
	GetAccount(ctx context.Context, addr sdk.AccAddress) sdk.AccountI
	SetAccount(ctx context.Context, acc sdk.AccountI)
	NewAccountWithAddress(ctx context.Context, addr sdk.AccAddress) sdk.AccountI
}

// AccountsReader tells the decorator which signers are protocol accounts whose
// address is intentionally not derived from the current key.
type AccountsReader interface {
	HasAccount(ctx sdk.Context, addr sdk.AccAddress) bool
}

// HandlerOptions extends the stock ante options with the modules that
// participate in transaction admission.
type HandlerOptions struct {
	ante.HandlerOptions

	AuthAccounts AuthAccountKeeper
	Accounts     AccountsReader
	FeesKeeper   feeskeeper.Keeper
}

// NewAnteHandler mirrors the stock chain and inserts two decorators:
//
//   - AutoCreateAccountDecorator creates the x/auth account for a brand new
//     protocol account before fee deduction and signature verification, so the
//     first transaction of a new user can be verified.
//   - FeeGuardDecorator rejects fee assets outside the allowlist and fees above
//     the network cap, with human-readable errors.
func NewAnteHandler(opts HandlerOptions) (sdk.AnteHandler, error) {
	if opts.AccountKeeper == nil {
		return nil, accountstypes.ErrUnauthorized.Wrap("account keeper is required")
	}
	if opts.BankKeeper == nil {
		return nil, accountstypes.ErrUnauthorized.Wrap("bank keeper is required")
	}
	if opts.SignModeHandler == nil {
		return nil, accountstypes.ErrUnauthorized.Wrap("sign mode handler is required")
	}
	if opts.AuthAccounts == nil {
		return nil, accountstypes.ErrUnauthorized.Wrap("auth account keeper is required")
	}
	if opts.Accounts == nil {
		return nil, accountstypes.ErrUnauthorized.Wrap("accounts keeper is required")
	}

	decorators := []sdk.AnteDecorator{
		ante.NewSetUpContextDecorator(),
		ante.NewExtensionOptionsDecorator(opts.ExtensionOptionChecker),
		ante.NewValidateBasicDecorator(),
		ante.NewTxTimeoutHeightDecorator(),
		ante.NewValidateMemoDecorator(opts.AccountKeeper),
		ante.NewConsumeGasForTxSizeDecorator(opts.AccountKeeper),
		NewAutoCreateAccountDecorator(opts.AuthAccounts),
		NewFeeGuardDecorator(opts.FeesKeeper),
		ante.NewDeductFeeDecorator(opts.AccountKeeper, opts.BankKeeper, opts.FeegrantKeeper, opts.TxFeeChecker),
		NewSetPubKeyDecorator(opts.AccountKeeper, opts.Accounts),
		ante.NewValidateSigCountDecorator(opts.AccountKeeper),
		ante.NewSigGasConsumeDecorator(opts.AccountKeeper, opts.SigGasConsumer),
		ante.NewSigVerificationDecorator(opts.AccountKeeper, opts.SignModeHandler, opts.SigVerifyOptions...),
		ante.NewIncrementSequenceDecorator(opts.AccountKeeper),
	}
	return sdk.ChainAnteDecorators(decorators...), nil
}

// AutoCreateAccountDecorator makes a new protocol account visible to x/auth
// before fee deduction. Without it the very first transaction of a user fails
// with "account does not exist" before the message handler ever runs.
type AutoCreateAccountDecorator struct {
	ak AuthAccountKeeper
}

func NewAutoCreateAccountDecorator(ak AuthAccountKeeper) AutoCreateAccountDecorator {
	return AutoCreateAccountDecorator{ak: ak}
}

func (d AutoCreateAccountDecorator) AnteHandle(ctx sdk.Context, tx sdk.Tx, simulate bool, next sdk.AnteHandler) (sdk.Context, error) {
	for _, msg := range tx.GetMsgs() {
		create, ok := msg.(*accountstypes.MsgCreateAccount)
		if !ok {
			continue
		}
		pk, err := accountstypes.ParseSecp256k1PubKey(create.InitialPubkey)
		if err != nil {
			return ctx, err
		}
		addr := accountstypes.AddressFromPubKey(pk)
		if !addr.Equals(create.Creator) {
			return ctx, accountstypes.ErrAddressMismatch.Wrapf("creator is %s, key derives %s", create.Creator, addr)
		}
		if d.ak.GetAccount(ctx, addr) == nil {
			acc := d.ak.NewAccountWithAddress(ctx, addr)
			acc.SetPubKey(pk)
			d.ak.SetAccount(ctx, acc)
		}
	}
	return next(ctx, tx, simulate)
}

// FeeGuardDecorator enforces the fee allowlist and cap before the fee is
// deducted, so failures name the actual problem.
type FeeGuardDecorator struct {
	keeper feeskeeper.Keeper
}

func NewFeeGuardDecorator(k feeskeeper.Keeper) FeeGuardDecorator {
	return FeeGuardDecorator{keeper: k}
}

func (d FeeGuardDecorator) AnteHandle(ctx sdk.Context, tx sdk.Tx, simulate bool, next sdk.AnteHandler) (sdk.Context, error) {
	if simulate {
		return next(ctx, tx, simulate)
	}
	feeTx, ok := tx.(sdk.FeeTx)
	if !ok {
		return ctx, accountstypes.ErrUnauthorized.Wrap("transaction must expose a fee")
	}
	fee := feeTx.GetFee()
	if fee.IsZero() {
		// Creating an account or a token writes state and must not be free.
		// A sponsor pays a real fee through x/feegrant, so this stays
		// compatible with sponsored onboarding.
		for _, msg := range tx.GetMsgs() {
			switch msg.(type) {
			case *accountstypes.MsgCreateAccount:
				return ctx, accountstypes.ErrCreationFeeRequired
			case *tokenfactorytypes.MsgCreateDenom:
				return ctx, tokenfactorytypes.ErrCreationFeeRequired
			case *nftfactorytypes.MsgCreateClass:
				return ctx, nftfactorytypes.ErrCreationFeeRequired
			case *appstypes.MsgCreateApp:
				return ctx, appstypes.ErrCreationFeeRequired
			case *namestypes.MsgClaimName:
				return ctx, namestypes.ErrClaimFeeRequired
			}
		}
	}
	if err := d.keeper.CheckFee(ctx, fee); err != nil {
		return ctx, err
	}
	return next(ctx, tx, simulate)
}

// SetPubKeyDecorator mirrors the stock decorator but skips the
// "pubkey address == signer address" check for protocol accounts. For those,
// the active key is maintained by x/accounts and may legitimately differ from
// the account address after a rotation.
type SetPubKeyDecorator struct {
	ak       ante.AccountKeeper
	accounts AccountsReader
}

func NewSetPubKeyDecorator(ak ante.AccountKeeper, accounts AccountsReader) SetPubKeyDecorator {
	return SetPubKeyDecorator{ak: ak, accounts: accounts}
}

func (d SetPubKeyDecorator) AnteHandle(ctx sdk.Context, tx sdk.Tx, simulate bool, next sdk.AnteHandler) (sdk.Context, error) {
	sigTx, ok := tx.(authsigning.Tx)
	if !ok {
		return ctx, accountstypes.ErrUnauthorized.Wrap("invalid transaction type")
	}
	pubkeys, err := sigTx.GetPubKeys()
	if err != nil {
		return ctx, err
	}
	signers, err := sigTx.GetSigners()
	if err != nil {
		return ctx, err
	}
	if len(pubkeys) != len(signers) {
		return ctx, accountstypes.ErrUnauthorized.Wrapf("expected %d signer infos, got %d", len(signers), len(pubkeys))
	}

	for i, pk := range pubkeys {
		if pk == nil {
			continue
		}
		if !d.accounts.HasAccount(ctx, signers[i]) {
			if !simulate && !bytes.Equal(pk.Address(), signers[i]) && ctx.IsSigverifyTx() {
				return ctx, accountstypes.ErrInvalidPubKey.Wrapf(
					"pubkey does not match signer address %s at index %d", signers[i], i)
			}
		}
		acc := d.ak.GetAccount(ctx, signers[i])
		if acc == nil {
			return ctx, accountstypes.ErrAuthAccountMissing.Wrap(sdk.AccAddress(signers[i]).String())
		}
		if acc.GetPubKey() != nil {
			continue
		}
		if err := acc.SetPubKey(pk); err != nil {
			return ctx, err
		}
		d.ak.SetAccount(ctx, acc)
	}
	return next(ctx, tx, simulate)
}
