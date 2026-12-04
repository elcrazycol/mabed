package types

import (
	sdk "github.com/cosmos/cosmos-sdk/types"
)

func (m *MsgCreateApp) GetSigners() []sdk.AccAddress { return []sdk.AccAddress{m.Owner} }
func (m *MsgUpdateApp) GetSigners() []sdk.AccAddress { return []sdk.AccAddress{m.Owner} }
func (m *MsgSetAppStatus) GetSigners() []sdk.AccAddress {
	return []sdk.AccAddress{m.Authority}
}

func (m *MsgCreateApp) ValidateBasic() error {
	if m.Owner.Empty() {
		return ErrUnauthorized.Wrap("owner is required")
	}
	params := DefaultParams()
	if err := ValidateSlug(m.Slug, params); err != nil {
		return err
	}
	if err := ValidateMetadata(m.Name, m.Description, m.Uri, params); err != nil {
		return err
	}
	if len(AppIDFor(m.Owner, m.Slug)) > MaxAppIDLength {
		return ErrInvalidAppID.Wrap("resulting app id is too long")
	}
	return nil
}

func (m *MsgUpdateApp) ValidateBasic() error {
	if m.Owner.Empty() || m.AppId == "" {
		return ErrUnauthorized.Wrap("owner and app id are required")
	}
	return ValidateMetadata(m.Name, m.Description, m.Uri, DefaultParams())
}

func (m *MsgSetAppStatus) ValidateBasic() error {
	if m.Authority.Empty() || m.AppId == "" {
		return ErrUnauthorized.Wrap("authority and app id are required")
	}
	if m.Status != APP_STATUS_ACTIVE && m.Status != APP_STATUS_FROZEN {
		return ErrInvalidStatus.Wrap("status must be ACTIVE or FROZEN")
	}
	return nil
}
