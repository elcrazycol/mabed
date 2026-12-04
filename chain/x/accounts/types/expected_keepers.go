package types

import (
	"context"

	cryptotypes "github.com/cosmos/cosmos-sdk/crypto/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
)

// AuthKeeper is the narrow surface of x/auth the module needs. Accounts must be
// visible to the standard signature verifier, so the module keeps x/auth in
// sync with the active key.
type AuthKeeper interface {
	GetAccount(ctx context.Context, addr sdk.AccAddress) sdk.AccountI
	SetAccount(ctx context.Context, acc sdk.AccountI)
	NewAccountWithAddress(ctx context.Context, addr sdk.AccAddress) sdk.AccountI
	GetPubKey(ctx context.Context, addr sdk.AccAddress) (cryptotypes.PubKey, error)
}
