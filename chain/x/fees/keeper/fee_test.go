package keeper

import (
	"errors"
	"testing"

	"cosmossdk.io/math"
	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/mabed/mabed/x/fees/types"
)

func mustCoin(t *testing.T, amount int64, denom string) sdk.Coin {
	t.Helper()
	return sdk.NewCoin(denom, math.NewInt(amount))
}

func noDecimals(string) (uint32, bool) { return 0, false }

func TestValidateFee(t *testing.T) {
	params := types.Params{
		FeeTokens: []types.FeeToken{
			{Denom: "uusd", PriceUmbd: "0.001"},
		},
		MaxFeeUmbd: "10000",
	}

	tests := []struct {
		name     string
		fee      sdk.Coins
		decimals func(string) (uint32, bool)
		wantErr  error
	}{
		{
			name: "zero fee is sponsored",
			fee:  sdk.NewCoins(),
		},
		{
			name: "base denom under cap",
			fee:  sdk.NewCoins(mustCoin(t, 1000, "umbd")),
		},
		{
			name:    "base denom over cap",
			fee:     sdk.NewCoins(mustCoin(t, 20000, "umbd")),
			wantErr: types.ErrFeeTooHigh,
		},
		{
			name:    "unknown denom",
			fee:     sdk.NewCoins(mustCoin(t, 1, "uatom")),
			wantErr: types.ErrFeeDenomNotAllowed,
		},
		{
			name:     "allowlisted token needs metadata",
			fee:      sdk.NewCoins(mustCoin(t, 1_000_000, "uusd")),
			decimals: noDecimals,
			wantErr:  types.ErrFeeTokenMetadata,
		},
		{
			name:     "allowlisted token converts with decimals",
			fee:      sdk.NewCoins(mustCoin(t, 1_000_000, "uusd")), // 1.0 uusd
			decimals: func(string) (uint32, bool) { return 6, true },
		},
		{
			name:     "allowlisted token over cap",
			fee:      sdk.NewCoins(mustCoin(t, 20_000_000_000_000, "uusd")), // 20,000,000 uusd * 0.001 = 20000
			decimals: func(string) (uint32, bool) { return 6, true },
			wantErr:  types.ErrFeeTooHigh,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			decimals := tc.decimals
			if decimals == nil {
				decimals = noDecimals
			}
			err := ValidateFee(params, tc.fee, decimals)
			if tc.wantErr == nil {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("got %v, want %v", err, tc.wantErr)
			}
		})
	}
}

func TestFeeTableValidation(t *testing.T) {
	valid := types.DefaultParams()
	if err := valid.Validate(); err != nil {
		t.Fatalf("default params invalid: %v", err)
	}

	cases := map[string]types.Params{
		"bad max":            {MaxFeeUmbd: "not-a-number"},
		"empty denom":        {MaxFeeUmbd: "1", FeeTokens: []types.FeeToken{{PriceUmbd: "1"}}},
		"umbd listed":        {MaxFeeUmbd: "1", FeeTokens: []types.FeeToken{{Denom: "umbd", PriceUmbd: "1"}}},
		"duplicate":          {MaxFeeUmbd: "1", FeeTokens: []types.FeeToken{{Denom: "uusd", PriceUmbd: "1"}, {Denom: "uusd", PriceUmbd: "1"}}},
		"non-positive price": {MaxFeeUmbd: "1", FeeTokens: []types.FeeToken{{Denom: "uusd", PriceUmbd: "0"}}},
	}
	for name, p := range cases {
		if err := p.Validate(); err == nil {
			t.Fatalf("%s accepted", name)
		}
	}
}
