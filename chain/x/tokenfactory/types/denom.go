package types

import (
	"regexp"
	"strings"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

var subdenomPattern = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)

// DenomFor builds the canonical denom for an issuer and a subdenom.
func DenomFor(creator sdk.AccAddress, subdenom string) string {
	return DenomPrefix + creator.String() + "/" + subdenom
}

// ValidateSubdenom checks the human-facing token name.
func ValidateSubdenom(subdenom string, params Params) error {
	if len(subdenom) < int(params.MinSubdenomLength) || len(subdenom) > int(params.MaxSubdenomLength) {
		return ErrInvalidSubdenom.Wrapf("length must be between %d and %d", params.MinSubdenomLength, params.MaxSubdenomLength)
	}
	if !subdenomPattern.MatchString(subdenom) {
		return ErrInvalidSubdenom.Wrap("use lowercase letters, digits and dashes, starting with a letter")
	}
	return nil
}

// ParseDenom splits a factory denom back into creator and subdenom.
func ParseDenom(denom string) (sdk.AccAddress, string, error) {
	if !strings.HasPrefix(denom, DenomPrefix) {
		return nil, "", ErrInvalidDenom.Wrap("denom must start with factory/")
	}
	rest := strings.TrimPrefix(denom, DenomPrefix)
	parts := strings.SplitN(rest, "/", 2)
	if len(parts) != 2 {
		return nil, "", ErrInvalidDenom.Wrap("expected factory/<creator>/<subdenom>")
	}
	creator, err := sdk.AccAddressFromBech32(parts[0])
	if err != nil {
		return nil, "", ErrInvalidDenom.Wrap(err.Error())
	}
	return creator, parts[1], nil
}

// ValidateMetadata checks the display fields of a new token.
func ValidateMetadata(name, symbol, description, uri string, decimals uint32, params Params) error {
	if name == "" || len(name) > int(params.MaxNameLength) {
		return ErrInvalidMetadata.Wrapf("name must be 1..%d bytes", params.MaxNameLength)
	}
	if symbol == "" || len(symbol) > int(params.MaxSymbolLength) {
		return ErrInvalidMetadata.Wrapf("symbol must be 1..%d bytes", params.MaxSymbolLength)
	}
	if len(description) > int(params.MaxDescriptionLength) {
		return ErrInvalidMetadata.Wrapf("description must be at most %d bytes", params.MaxDescriptionLength)
	}
	if len(uri) > int(params.MaxUriLength) {
		return ErrInvalidMetadata.Wrapf("uri must be at most %d bytes", params.MaxUriLength)
	}
	if decimals > MaxDecimals {
		return ErrInvalidMetadata.Wrapf("decimals must be at most %d", MaxDecimals)
	}
	return nil
}
