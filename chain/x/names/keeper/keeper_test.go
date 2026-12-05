package keeper

import (
	"bytes"
	"context"
	"testing"

	"github.com/cosmos/cosmos-sdk/codec"
	codectypes "github.com/cosmos/cosmos-sdk/codec/types"
	"github.com/cosmos/cosmos-sdk/runtime"
	storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
	"github.com/cosmos/cosmos-sdk/testutil"
	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/mabed/mabed/x/names/types"
)

type mockBank struct {
	sent sdk.Coins
}

func (m *mockBank) SendCoinsFromAccountToModule(_ context.Context, _ sdk.AccAddress, _ string, amt sdk.Coins) error {
	m.sent = amt
	return nil
}

func newKeeper(t *testing.T) (Keeper, sdk.Context, *mockBank) {
	t.Helper()
	key := storetypes.NewKVStoreKey(types.StoreKey)
	ctx := testutil.DefaultContext(key, storetypes.NewTransientStoreKey("transient_"+types.StoreKey))
	bank := &mockBank{}
	cdc := codec.NewProtoCodec(codectypes.NewInterfaceRegistry())
	k := NewKeeper(cdc, runtime.NewKVStoreService(key), bank)
	return k, ctx, bank
}

func TestClaimAndRelease(t *testing.T) {
	k, ctx, bank := newKeeper(t)
	owner := sdk.AccAddress(bytes.Repeat([]byte{2}, 20))
	other := sdk.AccAddress(bytes.Repeat([]byte{3}, 20))

	item, err := k.ClaimName(ctx, owner, "@Anna")
	if err != nil {
		t.Fatalf("claim: %v", err)
	}
	if item.Name != "anna" || !item.Owner.Equals(owner) {
		t.Fatalf("bad name: %+v", item)
	}
	if got, found := k.GetName(ctx, "anna"); !found || !got.Owner.Equals(owner) {
		t.Fatalf("name not stored: %+v %v", got, found)
	}
	if got, found := k.GetNameByOwner(ctx, owner); !found || got.Name != "anna" {
		t.Fatalf("owner index not stored: %+v %v", got, found)
	}

	if _, err := k.ClaimName(ctx, other, "anna"); err == nil {
		t.Fatal("duplicate name accepted")
	}
	if _, err := k.ClaimName(ctx, owner, "coffee"); err == nil {
		t.Fatal("second name for one account accepted")
	}
	if len(bank.sent) != 0 {
		t.Fatalf("fee charged on free params: %v", bank.sent)
	}

	if err := k.ReleaseName(ctx, other, "anna"); err == nil {
		t.Fatal("foreign release accepted")
	}
	if err := k.ReleaseName(ctx, owner, "anna"); err != nil {
		t.Fatalf("release: %v", err)
	}
	if _, found := k.GetName(ctx, "anna"); found {
		t.Fatal("name still stored after release")
	}
	if _, err := k.ClaimName(ctx, other, "anna"); err != nil {
		t.Fatalf("claim after release: %v", err)
	}
}

func TestClaimChargesRegistrationFee(t *testing.T) {
	k, ctx, bank := newKeeper(t)
	params := types.DefaultParams()
	params.RegistrationFeeUmbd = "5"
	if err := k.SetParams(ctx, params); err != nil {
		t.Fatal(err)
	}
	owner := sdk.AccAddress(bytes.Repeat([]byte{4}, 20))
	if _, err := k.ClaimName(ctx, owner, "coffee"); err != nil {
		t.Fatalf("claim: %v", err)
	}
	if bank.sent.String() != "5umbd" {
		t.Fatalf("fee = %s", bank.sent)
	}
}
