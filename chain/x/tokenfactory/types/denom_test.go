package types

import (
	"bytes"
	"testing"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

func TestValidateSubdenom(t *testing.T) {
	params := DefaultParams()

	valid := []string{"coffee", "usd-coin", "a1", "points2"}
	for _, sub := range valid {
		if err := ValidateSubdenom(sub, params); err != nil {
			t.Fatalf("%q rejected: %v", sub, err)
		}
	}

	invalid := []string{"", "a", "Coffee", "1coffee", "cof_fee", "cof fee", "-coffee"}
	for _, sub := range invalid {
		if err := ValidateSubdenom(sub, params); err == nil {
			t.Fatalf("%q accepted", sub)
		}
	}
}

func TestDenomRoundTrip(t *testing.T) {
	creator := sdk.AccAddress(bytes.Repeat([]byte{7}, 20))
	denom := DenomFor(creator, "coffee")

	if len(denom) > MaxDenomLength {
		t.Fatalf("denom too long: %d", len(denom))
	}
	gotCreator, gotSub, err := ParseDenom(denom)
	if err != nil {
		t.Fatal(err)
	}
	if !gotCreator.Equals(creator) {
		t.Fatalf("creator = %s, want %s", gotCreator, creator)
	}
	if gotSub != "coffee" {
		t.Fatalf("subdenom = %q", gotSub)
	}

	if _, _, err := ParseDenom("uatom"); err == nil {
		t.Fatal("non-factory denom accepted")
	}
	if _, _, err := ParseDenom("factory/not-an-address/coffee"); err == nil {
		t.Fatal("bad creator accepted")
	}
}

func TestValidateMetadata(t *testing.T) {
	params := DefaultParams()

	if err := ValidateMetadata("Coffee Coin", "COFFEE", "beans", "https://x", 6, params); err != nil {
		t.Fatalf("valid metadata rejected: %v", err)
	}
	if err := ValidateMetadata("", "COFFEE", "", "", 6, params); err == nil {
		t.Fatal("empty name accepted")
	}
	if err := ValidateMetadata("Coffee", "", "", "", 6, params); err == nil {
		t.Fatal("empty symbol accepted")
	}
	if err := ValidateMetadata("Coffee", "COFFEE", "", "", 19, params); err == nil {
		t.Fatal("decimals above the limit accepted")
	}
	if err := ValidateMetadata("Coffee", "COFFEE", "", "", 6, Params{MaxNameLength: 3, MaxSymbolLength: 16}); err == nil {
		t.Fatal("name above the param limit accepted")
	}
}
