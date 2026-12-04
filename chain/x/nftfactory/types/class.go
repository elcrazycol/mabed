package types

import (
	"regexp"
	"strings"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

var (
	subdenomPattern = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)
	nftIDPattern    = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_-]*$`)
)

// ClassIDFor builds the canonical collection id for a creator and subdenom.
func ClassIDFor(creator sdk.AccAddress, subdenom string) string {
	return ClassPrefix + creator.String() + "/" + subdenom
}

// ParseClassID splits a collection id back into creator and subdenom.
func ParseClassID(classID string) (sdk.AccAddress, string, error) {
	if !strings.HasPrefix(classID, ClassPrefix) {
		return nil, "", ErrInvalidClassID.Wrap("collection id must start with class/")
	}
	rest := strings.TrimPrefix(classID, ClassPrefix)
	parts := strings.SplitN(rest, "/", 2)
	if len(parts) != 2 {
		return nil, "", ErrInvalidClassID.Wrap("expected class/<creator>/<subdenom>")
	}
	creator, err := sdk.AccAddressFromBech32(parts[0])
	if err != nil {
		return nil, "", ErrInvalidClassID.Wrap(err.Error())
	}
	return creator, parts[1], nil
}

func ValidateSubdenom(subdenom string, params Params) error {
	if len(subdenom) < int(params.MinSubdenomLength) || len(subdenom) > int(params.MaxSubdenomLength) {
		return ErrInvalidSubdenom.Wrapf("length must be between %d and %d", params.MinSubdenomLength, params.MaxSubdenomLength)
	}
	if !subdenomPattern.MatchString(subdenom) {
		return ErrInvalidSubdenom.Wrap("use lowercase letters, digits and dashes, starting with a letter")
	}
	return nil
}

func ValidateNFTID(id string, params Params) error {
	if len(id) == 0 || len(id) > int(params.MaxNftIdLength) {
		return ErrInvalidNFTID.Wrapf("length must be 1..%d", params.MaxNftIdLength)
	}
	if !nftIDPattern.MatchString(id) {
		return ErrInvalidNFTID.Wrap("use letters, digits, dashes and underscores")
	}
	return nil
}

func ValidateClassMetadata(name, symbol, description, uri, uriHash string, params Params) error {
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
	if len(uriHash) > 128 {
		return ErrInvalidMetadata.Wrap("uri_hash is too long")
	}
	return nil
}
