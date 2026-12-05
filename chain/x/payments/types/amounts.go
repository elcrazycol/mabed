package types

import (
	"cosmossdk.io/math"
)

// ParsePositiveAmount parses a decimal integer string and requires it to be > 0.
func ParsePositiveAmount(value string) (math.Int, error) {
	amount, ok := math.NewIntFromString(value)
	if !ok || !amount.IsPositive() {
		return math.Int{}, ErrInvalidAmount.Wrap("amount must be a positive integer")
	}
	return amount, nil
}

// ParseNonNegativeAmount parses a decimal integer string and requires it to be >= 0.
func ParseNonNegativeAmount(value string) (math.Int, error) {
	if value == "" {
		return math.ZeroInt(), nil
	}
	amount, ok := math.NewIntFromString(value)
	if !ok || amount.IsNegative() {
		return math.Int{}, ErrInvalidAmount.Wrap("amount must be a non-negative integer")
	}
	return amount, nil
}
