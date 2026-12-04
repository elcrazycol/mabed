package types

func DefaultParams() Params {
	return Params{
		MaxAppsPerOwner:      10,
		MaxDenomsPerApp:      20,
		MaxClassesPerApp:     20,
		MinSlugLength:        2,
		MaxSlugLength:        32,
		MaxNameLength:        64,
		MaxDescriptionLength: 256,
		MaxUriLength:         256,
		Operator:             "",
	}
}

func (p Params) Validate() error {
	if p.MinSlugLength < 2 {
		return ErrInvalidSlug.Wrap("min_slug_length must be at least 2")
	}
	if p.MinSlugLength > p.MaxSlugLength {
		return ErrInvalidSlug.Wrap("min_slug_length exceeds max_slug_length")
	}
	if p.MaxAppsPerOwner == 0 || p.MaxDenomsPerApp == 0 || p.MaxClassesPerApp == 0 {
		return ErrQuotaExceeded.Wrap("quota limits must be positive")
	}
	if p.MaxNameLength == 0 {
		return ErrInvalidMetadata.Wrap("max_name_length must be positive")
	}
	return nil
}
