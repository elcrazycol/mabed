package types

func DefaultGenesis() *GenesisState {
	return &GenesisState{
		Denoms:  []DenomInfo{},
		Freezes: []FreezeEntry{},
		Params:  DefaultParams(),
	}
}

func (gs GenesisState) Validate() error {
	if err := gs.Params.Validate(); err != nil {
		return err
	}
	known := make(map[string]struct{}, len(gs.Denoms))
	for _, info := range gs.Denoms {
		if _, _, err := ParseDenom(info.Denom); err != nil {
			return err
		}
		if info.Creator.Empty() || info.Admin.Empty() {
			return ErrUnauthorized.Wrapf("denom %s has no creator or admin", info.Denom)
		}
		if err := ValidateMetadata(info.Name, info.Symbol, info.Description, info.Uri, info.Decimals, gs.Params); err != nil {
			return err
		}
		if _, dup := known[info.Denom]; dup {
			return ErrDenomExists.Wrap(info.Denom)
		}
		known[info.Denom] = struct{}{}
	}
	for _, freeze := range gs.Freezes {
		if _, ok := known[freeze.Denom]; !ok {
			return ErrDenomNotFound.Wrap(freeze.Denom)
		}
		if freeze.Account.Empty() {
			return ErrInvalidAmount.Wrap("freeze entry has an empty account")
		}
	}
	return nil
}
