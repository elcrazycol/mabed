package types

import (
	sdk "github.com/cosmos/cosmos-sdk/types"
)

func (m *MsgClaimName) GetSigners() []sdk.AccAddress   { return []sdk.AccAddress{m.Owner} }
func (m *MsgReleaseName) GetSigners() []sdk.AccAddress { return []sdk.AccAddress{m.Owner} }

// basicParams is the widest policy ValidateBasic can enforce without reading
// chain state. Keeper validation applies the real params and reserved list.
var basicParams = Params{MinLength: 3, MaxLength: 32, MaxNamesPerAccount: 1}

func (m *MsgClaimName) ValidateBasic() error {
	if m.Owner.Empty() {
		return ErrUnauthorized.Wrap("owner is required")
	}
	name, err := Normalize(m.Name)
	if err != nil {
		return err
	}
	return ValidateNameFormat(name, basicParams)
}

func (m *MsgReleaseName) ValidateBasic() error {
	if m.Owner.Empty() {
		return ErrUnauthorized.Wrap("owner is required")
	}
	name, err := Normalize(m.Name)
	if err != nil {
		return err
	}
	return ValidateNameFormat(name, basicParams)
}
