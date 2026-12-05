package types

import (
	"strings"

	"cosmossdk.io/math"
)

func DefaultParams() Params {
	return Params{
		MinLength:           3,
		MaxLength:           20,
		RegistrationFeeUmbd: "0",
		MaxNamesPerAccount:  1,
		Reserved: []string{
			"admin", "api", "app", "help", "mabed", "pay", "root", "support", "wallet", "www",
		},
	}
}

func (p Params) Validate() error {
	if p.MinLength < 3 {
		return ErrInvalidParams.Wrap("min_length must be at least 3")
	}
	if p.MaxLength > 32 {
		return ErrInvalidParams.Wrap("max_length must be at most 32")
	}
	if p.MinLength > p.MaxLength {
		return ErrInvalidParams.Wrap("min_length exceeds max_length")
	}
	if p.MaxNamesPerAccount == 0 {
		return ErrInvalidParams.Wrap("max_names_per_account must be positive")
	}
	if _, ok := math.NewIntFromString(p.RegistrationFeeUmbd); !ok {
		return ErrInvalidFee.Wrap("registration_fee_umbd must be an integer")
	}
	if p.RegistrationFeeUmbd != "" && strings.HasPrefix(p.RegistrationFeeUmbd, "-") {
		return ErrInvalidFee.Wrap("registration_fee_umbd must not be negative")
	}
	seen := make(map[string]struct{}, len(p.Reserved))
	for _, raw := range p.Reserved {
		name, err := Normalize(raw)
		if err != nil {
			return ErrInvalidParams.Wrapf("reserved name %q: %v", raw, err)
		}
		if err := ValidateNameFormat(name, p); err != nil {
			return ErrInvalidParams.Wrapf("reserved name %q: %v", raw, err)
		}
		if _, dup := seen[name]; dup {
			return ErrInvalidParams.Wrapf("duplicate reserved name %q", name)
		}
		seen[name] = struct{}{}
	}
	return nil
}

func (p Params) RegistrationFee() (math.Int, error) {
	fee, ok := math.NewIntFromString(p.RegistrationFeeUmbd)
	if !ok {
		return math.Int{}, ErrInvalidFee.Wrap("registration_fee_umbd must be an integer")
	}
	if fee.IsNegative() {
		return math.Int{}, ErrInvalidFee.Wrap("registration_fee_umbd must not be negative")
	}
	return fee, nil
}
