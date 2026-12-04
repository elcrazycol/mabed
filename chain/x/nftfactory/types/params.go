package types

func DefaultParams() Params {
	return Params{
		MinSubdenomLength:    2,
		MaxSubdenomLength:    32,
		MaxNftIdLength:       64,
		MaxUriLength:         256,
		MaxNameLength:        64,
		MaxSymbolLength:      16,
		MaxDescriptionLength: 256,
	}
}

func (p Params) Validate() error {
	if p.MinSubdenomLength < 2 {
		return ErrInvalidSubdenom.Wrap("min_subdenom_length must be at least 2")
	}
	if p.MinSubdenomLength > p.MaxSubdenomLength {
		return ErrInvalidSubdenom.Wrap("min_subdenom_length exceeds max_subdenom_length")
	}
	if p.MaxNftIdLength == 0 || p.MaxUriLength == 0 || p.MaxNameLength == 0 || p.MaxSymbolLength == 0 {
		return ErrInvalidMetadata.Wrap("limits must be positive")
	}
	return nil
}
