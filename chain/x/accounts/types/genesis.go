package types

// DefaultGenesis returns the default genesis state for the accounts module.
func DefaultGenesis() *GenesisState {
	return &GenesisState{Params: DefaultParams()}
}

// Validate performs basic genesis state validation.
func (gs GenesisState) Validate() error {
	if err := gs.Params.Validate(); err != nil {
		return err
	}
	seen := make(map[string]struct{}, len(gs.Accounts))
	for _, acc := range gs.Accounts {
		if len(acc.Address) == 0 {
			return ErrAccountNotFound.Wrap("genesis account has an empty address")
		}
		if _, dup := seen[string(acc.Address)]; dup {
			return ErrAccountExists.Wrap("duplicate genesis account")
		}
		seen[string(acc.Address)] = struct{}{}

		active := 0
		for _, k := range acc.Keys {
			if _, err := ParseSecp256k1PubKey(k.Pubkey); err != nil {
				return err
			}
			if k.Role == KEY_ROLE_ACTIVE {
				active++
			}
		}
		if active != 1 {
			return ErrActiveKeyRequired.Wrapf("account %s has %d active keys", acc.Address, active)
		}
		if err := acc.Guardians.Validate(gs.Params.MaxGuardians); err != nil {
			return err
		}
	}
	return nil
}
