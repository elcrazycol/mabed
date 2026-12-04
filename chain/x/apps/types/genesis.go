package types

import sdk "github.com/cosmos/cosmos-sdk/types"

func DefaultGenesis() *GenesisState {
	return &GenesisState{Apps: []App{}, Params: DefaultParams()}
}

func (gs GenesisState) Validate() error {
	if err := gs.Params.Validate(); err != nil {
		return err
	}
	if gs.Params.Operator != "" {
		if _, err := sdk.AccAddressFromBech32(gs.Params.Operator); err != nil {
			return ErrInvalidMetadata.Wrapf("operator: %v", err)
		}
	}
	seen := make(map[string]struct{}, len(gs.Apps))
	for _, app := range gs.Apps {
		if _, _, err := ParseAppID(app.AppId); err != nil {
			return err
		}
		if app.Owner.Empty() {
			return ErrUnauthorized.Wrapf("app %s has no owner", app.AppId)
		}
		if err := ValidateSlug(app.Slug, gs.Params); err != nil {
			return err
		}
		if err := ValidateMetadata(app.Name, app.Description, app.Uri, gs.Params); err != nil {
			return err
		}
		if _, dup := seen[app.AppId]; dup {
			return ErrAppExists.Wrap(app.AppId)
		}
		seen[app.AppId] = struct{}{}
	}
	return nil
}
