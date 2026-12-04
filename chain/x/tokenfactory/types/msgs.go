package types

import (
	sdk "github.com/cosmos/cosmos-sdk/types"
)

func (m *MsgCreateDenom) GetSigners() []sdk.AccAddress { return []sdk.AccAddress{m.Creator} }
func (m *MsgMint) GetSigners() []sdk.AccAddress        { return []sdk.AccAddress{m.Authority} }
func (m *MsgBurn) GetSigners() []sdk.AccAddress        { return []sdk.AccAddress{m.Authority} }
func (m *MsgChangeAdmin) GetSigners() []sdk.AccAddress { return []sdk.AccAddress{m.Authority} }
func (m *MsgFreezeAccount) GetSigners() []sdk.AccAddress {
	return []sdk.AccAddress{m.Authority}
}

func (m *MsgCreateDenom) ValidateBasic() error {
	if m.Creator.Empty() {
		return ErrUnauthorized.Wrap("creator is required")
	}
	params := DefaultParams()
	if err := ValidateSubdenom(m.Subdenom, params); err != nil {
		return err
	}
	if err := ValidateMetadata(m.Name, m.Symbol, m.Description, m.Uri, m.Decimals, params); err != nil {
		return err
	}
	if len(m.Admin) > 0 && m.Admin.Empty() {
		return ErrUnauthorized.Wrap("admin is invalid")
	}
	if len(DenomFor(m.Creator, m.Subdenom)) > MaxDenomLength {
		return ErrInvalidDenom.Wrap("resulting denom is too long")
	}
	if len(m.AppId) > 128 {
		return ErrInvalidDenom.Wrap("app id is too long")
	}
	return nil
}

func (m *MsgMint) ValidateBasic() error {
	if m.Authority.Empty() || m.Recipient.Empty() {
		return ErrUnauthorized.Wrap("authority and recipient are required")
	}
	if m.Denom == "" {
		return ErrInvalidDenom.Wrap("denom is required")
	}
	if m.Amount.Denom != m.Denom {
		return ErrInvalidAmount.Wrap("amount denom must match the message denom")
	}
	if !m.Amount.IsValid() || !m.Amount.IsPositive() {
		return ErrInvalidAmount.Wrap("amount must be positive")
	}
	return nil
}

func (m *MsgBurn) ValidateBasic() error {
	if m.Authority.Empty() || m.From.Empty() {
		return ErrUnauthorized.Wrap("authority and from are required")
	}
	if m.Denom == "" {
		return ErrInvalidDenom.Wrap("denom is required")
	}
	if m.Amount.Denom != m.Denom {
		return ErrInvalidAmount.Wrap("amount denom must match the message denom")
	}
	if !m.Amount.IsValid() || !m.Amount.IsPositive() {
		return ErrInvalidAmount.Wrap("amount must be positive")
	}
	return nil
}

func (m *MsgChangeAdmin) ValidateBasic() error {
	if m.Authority.Empty() || m.NewAdmin.Empty() {
		return ErrUnauthorized.Wrap("authority and new admin are required")
	}
	if m.Denom == "" {
		return ErrInvalidDenom.Wrap("denom is required")
	}
	return nil
}

func (m *MsgFreezeAccount) ValidateBasic() error {
	if m.Authority.Empty() || m.Account.Empty() {
		return ErrUnauthorized.Wrap("authority and account are required")
	}
	if m.Denom == "" {
		return ErrInvalidDenom.Wrap("denom is required")
	}
	return nil
}
