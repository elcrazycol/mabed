package types

import (
	"bytes"
	"testing"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

func TestAppIDRoundTrip(t *testing.T) {
	owner := sdk.AccAddress(bytes.Repeat([]byte{5}, 20))
	appID := AppIDFor(owner, "coffee-app")

	if len(appID) > MaxAppIDLength {
		t.Fatalf("app id too long: %d", len(appID))
	}
	gotOwner, gotSlug, err := ParseAppID(appID)
	if err != nil {
		t.Fatal(err)
	}
	if !gotOwner.Equals(owner) {
		t.Fatalf("owner = %s, want %s", gotOwner, owner)
	}
	if gotSlug != "coffee-app" {
		t.Fatalf("slug = %q", gotSlug)
	}

	if _, _, err := ParseAppID("coffee-app"); err == nil {
		t.Fatal("app id without prefix accepted")
	}
	if _, _, err := ParseAppID("app/not-an-address/coffee"); err == nil {
		t.Fatal("bad owner accepted")
	}
}

func TestValidateSlug(t *testing.T) {
	params := DefaultParams()
	for _, slug := range []string{"coffee", "coffee-app", "a1"} {
		if err := ValidateSlug(slug, params); err != nil {
			t.Fatalf("%q rejected: %v", slug, err)
		}
	}
	for _, slug := range []string{"", "a", "Coffee", "1coffee", "cof_fee"} {
		if err := ValidateSlug(slug, params); err == nil {
			t.Fatalf("%q accepted", slug)
		}
	}
}

func TestValidateMetadata(t *testing.T) {
	params := DefaultParams()
	if err := ValidateMetadata("Coffee App", "loyalty", "https://x", params); err != nil {
		t.Fatalf("valid metadata rejected: %v", err)
	}
	if err := ValidateMetadata("", "", "", params); err == nil {
		t.Fatal("empty name accepted")
	}
	if err := ValidateMetadata("Coffee", "", string(make([]byte, 300)), params); err == nil {
		t.Fatal("long uri accepted")
	}
}
