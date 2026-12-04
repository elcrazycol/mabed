package types

import (
	sdk "github.com/cosmos/cosmos-sdk/types"
)

func (m *MsgTransfer) GetSigners() []sdk.AccAddress { return []sdk.AccAddress{m.Sender} }

func (m *MsgTransfer) ValidateBasic() error {
	if m.Sender.Empty() {
		return ErrInvalidAmount.Wrap("sender is required")
	}
	if m.Recipient.Empty() {
		return ErrInvalidAmount.Wrap("recipient is required")
	}
	amount := sdk.NewCoins(m.Amount...)
	if !amount.IsValid() || amount.IsZero() {
		return ErrInvalidAmount.Wrap("amount must be positive and valid")
	}
	if len(m.Memo) > int(DefaultMaxMemoBytes) {
		return ErrMemoTooLong.Wrapf("at most %d bytes", DefaultMaxMemoBytes)
	}
	if len(m.OrderId) > MaxOrderIDLen {
		return ErrInvalidOrderID.Wrapf("at most %d bytes", MaxOrderIDLen)
	}
	for _, r := range m.OrderId {
		if r < 0x20 || r > 0x7e {
			return ErrInvalidOrderID.Wrap("order id must be printable ASCII")
		}
	}
	return nil
}

// Validate checks the transfer against module params, which may be tighter than
// the compile-time limits.
func (m *MsgTransfer) Validate(params Params) error {
	if err := m.ValidateBasic(); err != nil {
		return err
	}
	if len(m.Memo) > int(params.MaxMemoBytes) {
		return ErrMemoTooLong.Wrapf("at most %d bytes", params.MaxMemoBytes)
	}
	return nil
}
