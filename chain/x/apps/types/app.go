package types

import (
	"regexp"
	"strings"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

var slugPattern = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)

// AppIDFor builds the canonical app id for an owner and slug.
func AppIDFor(owner sdk.AccAddress, slug string) string {
	return AppIDPrefix + owner.String() + "/" + slug
}

// ParseAppID splits an app id into owner and slug.
func ParseAppID(appID string) (sdk.AccAddress, string, error) {
	if !strings.HasPrefix(appID, AppIDPrefix) {
		return nil, "", ErrInvalidAppID.Wrap("app id must start with app/")
	}
	rest := strings.TrimPrefix(appID, AppIDPrefix)
	parts := strings.SplitN(rest, "/", 2)
	if len(parts) != 2 {
		return nil, "", ErrInvalidAppID.Wrap("expected app/<owner>/<slug>")
	}
	owner, err := sdk.AccAddressFromBech32(parts[0])
	if err != nil {
		return nil, "", ErrInvalidAppID.Wrap(err.Error())
	}
	return owner, parts[1], nil
}

func ValidateSlug(slug string, params Params) error {
	if len(slug) < int(params.MinSlugLength) || len(slug) > int(params.MaxSlugLength) {
		return ErrInvalidSlug.Wrapf("length must be between %d and %d", params.MinSlugLength, params.MaxSlugLength)
	}
	if !slugPattern.MatchString(slug) {
		return ErrInvalidSlug.Wrap("use lowercase letters, digits and dashes, starting with a letter")
	}
	return nil
}

func ValidateMetadata(name, description, uri string, params Params) error {
	if name == "" || len(name) > int(params.MaxNameLength) {
		return ErrInvalidMetadata.Wrapf("name must be 1..%d bytes", params.MaxNameLength)
	}
	if len(description) > int(params.MaxDescriptionLength) {
		return ErrInvalidMetadata.Wrapf("description must be at most %d bytes", params.MaxDescriptionLength)
	}
	if len(uri) > int(params.MaxUriLength) {
		return ErrInvalidMetadata.Wrapf("uri must be at most %d bytes", params.MaxUriLength)
	}
	return nil
}
