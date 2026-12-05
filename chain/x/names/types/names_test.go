package types

import (
	"testing"
)

func TestNormalize(t *testing.T) {
	cases := map[string]string{
		"Anna":    "anna",
		" @Anna ": "anna",
		"bob_2":   "bob_2",
	}
	for input, want := range cases {
		got, err := Normalize(input)
		if err != nil || got != want {
			t.Fatalf("Normalize(%q) = %q, %v; want %q", input, got, err, want)
		}
	}
	for _, bad := range []string{"", " ", "@"} {
		if _, err := Normalize(bad); err == nil {
			t.Fatalf("Normalize(%q) accepted", bad)
		}
	}
}

func TestValidateNameFormat(t *testing.T) {
	params := DefaultParams()
	for _, good := range []string{"anna", "bob_2", "a1b", "coffee_shop"} {
		if err := ValidateNameFormat(good, params); err != nil {
			t.Fatalf("%q rejected: %v", good, err)
		}
	}
	for _, bad := range []string{
		"ab",      // too short
		"a",       // too short
		"Anna",    // uppercase
		"1anna",   // starts with a digit
		"anna-",   // hyphen
		"anna.",   // dot
		"anna__b", // double underscore
		"_anna",   // starts with underscore
		"anna ",   // trailing space
		"очень_длинное_имя_которое_не_влезет",
	} {
		if err := ValidateNameFormat(bad, params); err == nil {
			t.Fatalf("%q accepted", bad)
		}
	}
}

func TestReservedNames(t *testing.T) {
	params := DefaultParams()
	if !IsReserved("MABED", params) {
		t.Fatal("reserved comparison should be case-insensitive")
	}
	if err := ValidateClaimable("mabed", params); err == nil {
		t.Fatal("reserved name was claimable")
	}
	if err := ValidateClaimable("coffee", params); err != nil {
		t.Fatalf("ordinary name rejected: %v", err)
	}
}

func TestParamsValidate(t *testing.T) {
	if err := DefaultParams().Validate(); err != nil {
		t.Fatalf("default params invalid: %v", err)
	}
	bad := DefaultParams()
	bad.MinLength = 2
	if err := bad.Validate(); err == nil {
		t.Fatal("min length 2 accepted")
	}
	bad = DefaultParams()
	bad.RegistrationFeeUmbd = "-1"
	if err := bad.Validate(); err == nil {
		t.Fatal("negative fee accepted")
	}
	bad = DefaultParams()
	bad.Reserved = append(bad.Reserved, "MABED")
	if err := bad.Validate(); err == nil {
		t.Fatal("duplicate reserved name accepted")
	}
}

func TestGenesisValidate(t *testing.T) {
	owner := []byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20}
	gs := DefaultGenesis()
	gs.Names = []Name{{Name: "anna", Owner: owner}}
	if err := gs.Validate(); err != nil {
		t.Fatalf("valid genesis rejected: %v", err)
	}
	gs.Names = append(gs.Names, Name{Name: "anna", Owner: append([]byte{}, owner...)})
	if err := gs.Validate(); err == nil {
		t.Fatal("duplicate name accepted")
	}
}
