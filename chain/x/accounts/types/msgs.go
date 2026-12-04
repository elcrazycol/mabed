package types

import (
	sdk "github.com/cosmos/cosmos-sdk/types"
)

// GetSigners and ValidateBasic are implemented explicitly so the module does not
// depend on descriptor-level signer annotations alone. The first signer is the
// address the ante handler verifies.

func (m *MsgCreateAccount) GetSigners() []sdk.AccAddress { return []sdk.AccAddress{m.Creator} }
func (m *MsgAddKey) GetSigners() []sdk.AccAddress        { return []sdk.AccAddress{m.Authority} }
func (m *MsgRemoveKey) GetSigners() []sdk.AccAddress     { return []sdk.AccAddress{m.Authority} }
func (m *MsgSetGuardians) GetSigners() []sdk.AccAddress  { return []sdk.AccAddress{m.Authority} }
func (m *MsgInitiateRecovery) GetSigners() []sdk.AccAddress {
	return []sdk.AccAddress{m.Sender}
}
func (m *MsgExecuteRecovery) GetSigners() []sdk.AccAddress { return []sdk.AccAddress{m.Sender} }
func (m *MsgCancelRecovery) GetSigners() []sdk.AccAddress  { return []sdk.AccAddress{m.Authority} }

func (m *MsgCreateAccount) ValidateBasic() error {
	if m.Creator.Empty() {
		return ErrUnauthorized.Wrap("creator is required")
	}
	if _, err := ParseSecp256k1PubKey(m.InitialPubkey); err != nil {
		return err
	}
	if err := m.Guardians.Validate(DefaultParams().MaxGuardians); err != nil {
		return err
	}
	return nil
}

func (m *MsgAddKey) ValidateBasic() error {
	if m.Authority.Empty() || m.Account.Empty() {
		return ErrUnauthorized.Wrap("authority and account are required")
	}
	if _, err := ParseSecp256k1PubKey(m.NewPubkey); err != nil {
		return err
	}
	if m.Role != KEY_ROLE_ACTIVE && m.Role != KEY_ROLE_READONLY {
		return ErrInvalidRole.Wrap("role must be ACTIVE or READONLY; use SetGuardians for guardians")
	}
	return nil
}

func (m *MsgRemoveKey) ValidateBasic() error {
	if m.Authority.Empty() || m.Account.Empty() {
		return ErrUnauthorized.Wrap("authority and account are required")
	}
	if _, err := ParseSecp256k1PubKey(m.Pubkey); err != nil {
		return err
	}
	return nil
}

func (m *MsgSetGuardians) ValidateBasic() error {
	if m.Authority.Empty() || m.Account.Empty() {
		return ErrUnauthorized.Wrap("authority and account are required")
	}
	return m.Guardians.Validate(DefaultParams().MaxGuardians)
}

func (m *MsgInitiateRecovery) ValidateBasic() error {
	if m.Sender.Empty() || m.Account.Empty() {
		return ErrUnauthorized.Wrap("sender and account are required")
	}
	if _, err := ParseSecp256k1PubKey(m.NewPubkey); err != nil {
		return err
	}
	if len(m.RecoveryId) < MinRecoveryIDLen || len(m.RecoveryId) > MaxRecoveryIDLen {
		return ErrInvalidRecoveryID.Wrapf("expected %d..%d bytes", MinRecoveryIDLen, MaxRecoveryIDLen)
	}
	if len(m.Approvals) == 0 {
		return ErrThresholdNotMet.Wrap("no approvals provided")
	}
	for _, a := range m.Approvals {
		if _, err := ParseSecp256k1PubKey(a.GuardianPubkey); err != nil {
			return err
		}
		if len(a.Signature) == 0 {
			return ErrInvalidSignature.Wrap("empty signature")
		}
	}
	return nil
}

func (m *MsgExecuteRecovery) ValidateBasic() error {
	if m.Sender.Empty() || m.Account.Empty() {
		return ErrUnauthorized.Wrap("sender and account are required")
	}
	return nil
}

func (m *MsgCancelRecovery) ValidateBasic() error {
	if m.Authority.Empty() || m.Account.Empty() {
		return ErrUnauthorized.Wrap("authority and account are required")
	}
	return nil
}
