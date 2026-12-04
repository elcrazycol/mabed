package types

// DefaultParams returns the v1 defaults. Timelocks are bounded so a malicious
// recovery cannot be scheduled years ahead, and so a lost-key recovery cannot
// be made instantaneous.
func DefaultParams() Params {
	return Params{
		MaxKeys:            10,
		MaxGuardians:       5,
		MinTimelockSeconds: 60 * 60,           // 1 hour
		MaxTimelockSeconds: 30 * 24 * 60 * 60, // 30 days
	}
}

func (p Params) Validate() error {
	if p.MaxKeys == 0 {
		return ErrTooManyKeys.Wrap("max_keys must be positive")
	}
	if p.MaxGuardians == 0 {
		return ErrGuardiansInvalid.Wrap("max_guardians must be positive")
	}
	if p.MinTimelockSeconds > p.MaxTimelockSeconds {
		return ErrInvalidTimelock.Wrap("min_timelock_seconds is greater than max_timelock_seconds")
	}
	return nil
}

// ValidateGuardians checks the recovery policy against the module limits.
func (g Guardians) Validate(maxGuardians uint32) error {
	if len(g.Keys) > int(maxGuardians) {
		return ErrGuardiansInvalid.Wrapf("at most %d guardians are allowed", maxGuardians)
	}
	if len(g.Keys) == 0 {
		if g.Threshold != 0 {
			return ErrGuardiansInvalid.Wrap("threshold must be zero when there are no guardians")
		}
		return nil
	}
	if g.Threshold == 0 || int(g.Threshold) > len(g.Keys) {
		return ErrGuardiansInvalid.Wrap("threshold must be between 1 and the number of guardians")
	}
	seen := make(map[string]struct{}, len(g.Keys))
	for _, key := range g.Keys {
		if _, err := ParseSecp256k1PubKey(key); err != nil {
			return ErrGuardiansInvalid.Wrap(err.Error())
		}
		if _, dup := seen[string(key)]; dup {
			return ErrGuardiansInvalid.Wrap("duplicate guardian key")
		}
		seen[string(key)] = struct{}{}
	}
	return nil
}
