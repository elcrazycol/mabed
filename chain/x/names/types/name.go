package types

import (
	"regexp"
	"strings"
)

// namePattern is intentionally ASCII-only. A handle that looks identical in two
// alphabets is a phishing surface; display names can stay Unicode and local.
var namePattern = regexp.MustCompile(`^[a-z][a-z0-9_]*[a-z0-9]$`)

// Normalize trims spaces, drops one leading "@" and lowercases the handle.
// Clients may send "@Anna" and the chain stores "anna".
func Normalize(raw string) (string, error) {
	name := strings.TrimSpace(raw)
	name = strings.TrimPrefix(name, "@")
	name = strings.ToLower(name)
	if name == "" {
		return "", ErrInvalidName.Wrap("name is empty")
	}
	return name, nil
}

// ValidateNameFormat checks length and character rules, without reserved-name
// policy. Genesis may use reserved names for project-owned handles.
func ValidateNameFormat(name string, params Params) error {
	if len(name) < int(params.MinLength) || len(name) > int(params.MaxLength) {
		return ErrInvalidName.Wrapf("length must be between %d and %d", params.MinLength, params.MaxLength)
	}
	if !namePattern.MatchString(name) {
		return ErrInvalidName.Wrap("use lowercase latin letters, digits and underscores; start with a letter and end with a letter or digit")
	}
	if strings.Contains(name, "__") {
		return ErrInvalidName.Wrap("consecutive underscores are not allowed")
	}
	return nil
}

// ValidateClaimable applies user-facing policy on top of the format.
func ValidateClaimable(name string, params Params) error {
	if err := ValidateNameFormat(name, params); err != nil {
		return err
	}
	if IsReserved(name, params) {
		return ErrNameReserved.Wrap(name)
	}
	return nil
}

// IsReserved compares case-insensitively. Params.Validate stores reserved
// entries in normalised form, but this stays defensive for genesis data.
func IsReserved(name string, params Params) bool {
	for _, reserved := range params.Reserved {
		if strings.EqualFold(strings.TrimPrefix(reserved, "@"), name) {
			return true
		}
	}
	return false
}
