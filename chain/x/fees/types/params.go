package types

import (
	"cosmossdk.io/math"
	sdk "github.com/cosmos/cosmos-sdk/types"
)

func DefaultParams() Params {
	return Params{
		FeeTokens:  []FeeToken{},
		MaxFeeUmbd: DefaultMaxFeeUmbd,
		Operator:   "",
	}
}

func (p Params) Validate() error {
	if _, err := math.LegacyNewDecFromStr(p.MaxFeeUmbd); err != nil {
		return ErrInvalidFeeTable.Wrapf("max_fee_umbd: %v", err)
	}
	if p.Operator != "" {
		if _, err := sdk.AccAddressFromBech32(p.Operator); err != nil {
			return ErrInvalidFeeTable.Wrapf("operator: %v", err)
		}
	}
	seen := make(map[string]struct{}, len(p.FeeTokens))
	for _, token := range p.FeeTokens {
		if token.Denom == "" {
			return ErrInvalidFeeTable.Wrap("fee token has an empty denom")
		}
		if token.Denom == BaseDenom {
			return ErrInvalidFeeTable.Wrap("umbd is always allowed and must not be listed")
		}
		if _, dup := seen[token.Denom]; dup {
			return ErrInvalidFeeTable.Wrapf("duplicate fee token %s", token.Denom)
		}
		seen[token.Denom] = struct{}{}
		price, err := math.LegacyNewDecFromStr(token.PriceUmbd)
		if err != nil {
			return ErrInvalidFeeTable.Wrapf("%s price: %v", token.Denom, err)
		}
		if !price.IsPositive() {
			return ErrInvalidFeeTable.Wrapf("%s price must be positive", token.Denom)
		}
	}
	return nil
}

// PriceFor returns the configured price of a denom in umbd, and whether the
// denom is allowed to pay fees at all.
func (p Params) PriceFor(denom string) (math.LegacyDec, bool) {
	if denom == BaseDenom {
		return math.LegacyOneDec(), true
	}
	for _, token := range p.FeeTokens {
		if token.Denom == denom {
			price, err := math.LegacyNewDecFromStr(token.PriceUmbd)
			if err != nil {
				return math.LegacyZeroDec(), false
			}
			return price, true
		}
	}
	return math.LegacyZeroDec(), false
}
