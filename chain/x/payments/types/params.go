package types

const (
	defaultMinTTLSeconds           uint64 = 60
	defaultMaxTTLSeconds           uint64 = 7 * 24 * 60 * 60
	defaultMinMandatePeriodSeconds uint64 = 60
	defaultMaxMandatePeriodSeconds uint64 = 31 * 24 * 60 * 60
	defaultMaxMandateCharges       uint32 = 1000
	defaultMaxMandatesPerOwner     uint32 = 10
)

func DefaultParams() Params {
	return Params{
		MaxMemoBytes:            DefaultMaxMemoBytes,
		MaxMetadataBytes:        DefaultMaxMetadataBytes,
		MinTtlSeconds:           defaultMinTTLSeconds,
		MaxTtlSeconds:           defaultMaxTTLSeconds,
		MinMandatePeriodSeconds: defaultMinMandatePeriodSeconds,
		MaxMandatePeriodSeconds: defaultMaxMandatePeriodSeconds,
		MaxMandateCharges:       defaultMaxMandateCharges,
		MaxMandatesPerOwner:     defaultMaxMandatesPerOwner,
	}
}

func (p Params) Validate() error {
	if p.MaxMemoBytes == 0 {
		return ErrMemoTooLong.Wrap("max_memo_bytes must be positive")
	}
	if p.MaxMetadataBytes == 0 {
		return ErrInvalidMetadata.Wrap("max_metadata_bytes must be positive")
	}
	if p.MinTtlSeconds == 0 || p.MaxTtlSeconds < p.MinTtlSeconds {
		return ErrInvalidTTL.Wrap("ttl bounds are inconsistent")
	}
	if p.MinMandatePeriodSeconds == 0 || p.MaxMandatePeriodSeconds < p.MinMandatePeriodSeconds {
		return ErrInvalidPeriod.Wrap("period bounds are inconsistent")
	}
	if p.MaxMandateCharges == 0 {
		return ErrInvalidPeriod.Wrap("max_mandate_charges must be positive")
	}
	if p.MaxMandatesPerOwner == 0 {
		return ErrMandateLimit.Wrap("max_mandates_per_owner must be positive")
	}
	return nil
}
