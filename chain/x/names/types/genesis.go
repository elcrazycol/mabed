package types

func DefaultGenesis() *GenesisState {
	return &GenesisState{Names: []Name{}, Params: DefaultParams()}
}

func (gs GenesisState) Validate() error {
	if err := gs.Params.Validate(); err != nil {
		return err
	}
	seenNames := make(map[string]struct{}, len(gs.Names))
	seenOwners := make(map[string]struct{}, len(gs.Names))
	for _, item := range gs.Names {
		if item.Owner.Empty() {
			return ErrUnauthorized.Wrapf("name %s has no owner", item.Name)
		}
		name, err := Normalize(item.Name)
		if err != nil {
			return err
		}
		if err := ValidateNameFormat(name, gs.Params); err != nil {
			return err
		}
		if _, dup := seenNames[name]; dup {
			return ErrNameTaken.Wrap(name)
		}
		owner := item.Owner.String()
		if _, dup := seenOwners[owner]; dup {
			return ErrNameAlreadyOwned.Wrap(owner)
		}
		seenNames[name] = struct{}{}
		seenOwners[owner] = struct{}{}
	}
	return nil
}
