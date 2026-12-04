package types

import (
	"bytes"
	"testing"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

func TestClassIDRoundTrip(t *testing.T) {
	creator := sdk.AccAddress(bytes.Repeat([]byte{3}, 20))
	classID := ClassIDFor(creator, "tickets")

	if len(classID) > MaxClassIDLength {
		t.Fatalf("class id too long: %d", len(classID))
	}
	gotCreator, gotSub, err := ParseClassID(classID)
	if err != nil {
		t.Fatal(err)
	}
	if !gotCreator.Equals(creator) {
		t.Fatalf("creator = %s, want %s", gotCreator, creator)
	}
	if gotSub != "tickets" {
		t.Fatalf("subdenom = %q", gotSub)
	}

	if _, _, err := ParseClassID("tickets"); err == nil {
		t.Fatal("class id without prefix accepted")
	}
	if _, _, err := ParseClassID("class/not-an-address/tickets"); err == nil {
		t.Fatal("bad creator accepted")
	}
}

func TestValidateSubdenomAndNFTID(t *testing.T) {
	params := DefaultParams()

	for _, sub := range []string{"tickets", "badge-2026", "a1"} {
		if err := ValidateSubdenom(sub, params); err != nil {
			t.Fatalf("%q rejected: %v", sub, err)
		}
	}
	for _, sub := range []string{"", "a", "Tickets", "1ticket", "tick_et"} {
		if err := ValidateSubdenom(sub, params); err == nil {
			t.Fatalf("%q accepted", sub)
		}
	}

	for _, id := range []string{"1", "ticket-1", "A_b-9"} {
		if err := ValidateNFTID(id, params); err != nil {
			t.Fatalf("%q rejected: %v", id, err)
		}
	}
	for _, id := range []string{"", "-ticket", "ticket/1", "ticket 1"} {
		if err := ValidateNFTID(id, params); err == nil {
			t.Fatalf("%q accepted", id)
		}
	}
}

func TestValidateClassMetadata(t *testing.T) {
	params := DefaultParams()
	if err := ValidateClassMetadata("Tickets", "TIX", "entry passes", "https://x", "", params); err != nil {
		t.Fatalf("valid metadata rejected: %v", err)
	}
	if err := ValidateClassMetadata("", "TIX", "", "", "", params); err == nil {
		t.Fatal("empty name accepted")
	}
	if err := ValidateClassMetadata("Tickets", "", "", "", "", params); err == nil {
		t.Fatal("empty symbol accepted")
	}
	if err := ValidateClassMetadata("Tickets", "TIX", "", string(make([]byte, 300)), "", params); err == nil {
		t.Fatal("long uri accepted")
	}
}
