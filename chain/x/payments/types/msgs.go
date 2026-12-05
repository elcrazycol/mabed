package types

import (
	"unicode/utf8"

	"cosmossdk.io/math"
	sdk "github.com/cosmos/cosmos-sdk/types"
)

// ---------------------------------------------------------------------------
// shared validation
// ---------------------------------------------------------------------------

func validateAmount(amount []sdk.Coin) (sdk.Coins, error) {
	coins := sdk.Coins(amount)
	if !coins.IsValid() || coins.IsZero() {
		return nil, ErrInvalidAmount.Wrap("amount must be positive, sorted and valid")
	}
	return coins, nil
}

func validateOrderID(orderID string, required bool) error {
	if orderID == "" {
		if required {
			return ErrInvalidOrderID.Wrap("order id is required")
		}
		return nil
	}
	if len(orderID) > MaxOrderIDLen {
		return ErrInvalidOrderID.Wrapf("at most %d bytes", MaxOrderIDLen)
	}
	for _, r := range orderID {
		if r < 0x20 || r > 0x7e {
			return ErrInvalidOrderID.Wrap("order id must be printable ASCII")
		}
	}
	return nil
}

func validateMemo(memo string, maxBytes uint32) error {
	if uint32(len(memo)) > maxBytes {
		return ErrMemoTooLong.Wrapf("at most %d bytes", maxBytes)
	}
	return nil
}

func validateMetadata(metadata string, maxBytes uint32) error {
	if uint32(len(metadata)) > maxBytes {
		return ErrInvalidMetadata.Wrapf("at most %d bytes", maxBytes)
	}
	if !utf8.ValidString(metadata) {
		return ErrInvalidMetadata.Wrap("metadata must be valid UTF-8")
	}
	return nil
}

func validateReason(reason string) error {
	if len(reason) > MaxReasonBytes {
		return ErrInvalidMemo.Wrapf("reason at most %d bytes", MaxReasonBytes)
	}
	return nil
}

func validateTTL(ttl uint64) error {
	if ttl < MinTTLSeconds || ttl > MaxTTLSeconds {
		return ErrInvalidTTL.Wrapf("between %d and %d seconds", MinTTLSeconds, MaxTTLSeconds)
	}
	return nil
}

func validateMandatePeriod(period uint64) error {
	if period < MinMandatePeriodSeconds || period > MaxMandatePeriodSeconds {
		return ErrInvalidPeriod.Wrapf("between %d and %d seconds", MinMandatePeriodSeconds, MaxMandatePeriodSeconds)
	}
	return nil
}

func validateLimit(limit string) (math.Int, error) {
	amount, ok := math.NewIntFromString(limit)
	if !ok || !amount.IsPositive() {
		return math.Int{}, ErrInvalidAmount.Wrap("limit must be a positive integer")
	}
	return amount, nil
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

// ---------------------------------------------------------------------------
// transfer
// ---------------------------------------------------------------------------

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
	if err := validateOrderID(m.OrderId, false); err != nil {
		return err
	}
	return nil
}

// ---------------------------------------------------------------------------
// intents
// ---------------------------------------------------------------------------

func (m *MsgCreateIntent) GetSigners() []sdk.AccAddress { return []sdk.AccAddress{m.Payee} }

func (m *MsgCreateIntent) ValidateBasic() error {
	if m.Payee.Empty() {
		return ErrInvalidAmount.Wrap("payee is required")
	}
	if _, err := validateAmount(m.Amount); err != nil {
		return err
	}
	if err := validateOrderID(m.OrderId, true); err != nil {
		return err
	}
	if err := validateMemo(m.Memo, DefaultMaxMemoBytes); err != nil {
		return err
	}
	if err := validateMetadata(m.Metadata, DefaultMaxMetadataBytes); err != nil {
		return err
	}
	return validateTTL(m.TtlSeconds)
}

func (m *MsgPayIntent) GetSigners() []sdk.AccAddress { return []sdk.AccAddress{m.Payer} }

func (m *MsgPayIntent) ValidateBasic() error {
	if m.Payer.Empty() {
		return ErrInvalidAmount.Wrap("payer is required")
	}
	if m.IntentId == "" {
		return ErrIntentNotFound.Wrap("intent id is required")
	}
	_, err := validateAmount(m.Amount)
	return err
}

func (m *MsgSettleIntent) GetSigners() []sdk.AccAddress { return []sdk.AccAddress{m.Payee} }

func (m *MsgSettleIntent) ValidateBasic() error {
	if m.Payee.Empty() {
		return ErrInvalidAmount.Wrap("payee is required")
	}
	if m.IntentId == "" {
		return ErrIntentNotFound.Wrap("intent id is required")
	}
	return nil
}

func (m *MsgRefundIntent) GetSigners() []sdk.AccAddress { return []sdk.AccAddress{m.Payee} }

func (m *MsgRefundIntent) ValidateBasic() error {
	if err := (&MsgSettleIntent{Payee: m.Payee, IntentId: m.IntentId}).ValidateBasic(); err != nil {
		return err
	}
	return validateReason(m.Reason)
}

func (m *MsgCancelIntent) GetSigners() []sdk.AccAddress { return []sdk.AccAddress{m.Payee} }

func (m *MsgCancelIntent) ValidateBasic() error {
	return (&MsgSettleIntent{Payee: m.Payee, IntentId: m.IntentId}).ValidateBasic()
}

// ---------------------------------------------------------------------------
// escrow
// ---------------------------------------------------------------------------

func (m *MsgCreateEscrow) GetSigners() []sdk.AccAddress { return []sdk.AccAddress{m.Payer} }

func (m *MsgCreateEscrow) ValidateBasic() error {
	if m.Payer.Empty() {
		return ErrInvalidAmount.Wrap("payer is required")
	}
	if m.Payee.Empty() {
		return ErrInvalidAmount.Wrap("payee is required")
	}
	if m.Payer.Equals(m.Payee) {
		return ErrInvalidAmount.Wrap("payer and payee must differ")
	}
	if _, err := validateAmount(m.Amount); err != nil {
		return err
	}
	if err := validateOrderID(m.OrderId, true); err != nil {
		return err
	}
	if err := validateMemo(m.Memo, DefaultMaxMemoBytes); err != nil {
		return err
	}
	return validateTTL(m.TtlSeconds)
}

func (m *MsgReleaseEscrow) GetSigners() []sdk.AccAddress { return []sdk.AccAddress{m.Payer} }

func (m *MsgReleaseEscrow) ValidateBasic() error {
	if m.Payer.Empty() {
		return ErrInvalidAmount.Wrap("payer is required")
	}
	if m.EscrowId == "" {
		return ErrEscrowNotFound.Wrap("escrow id is required")
	}
	return nil
}

func (m *MsgRefundEscrow) GetSigners() []sdk.AccAddress { return []sdk.AccAddress{m.Sender} }

func (m *MsgRefundEscrow) ValidateBasic() error {
	if m.Sender.Empty() {
		return ErrInvalidAmount.Wrap("sender is required")
	}
	if m.EscrowId == "" {
		return ErrEscrowNotFound.Wrap("escrow id is required")
	}
	return validateReason(m.Reason)
}

// ---------------------------------------------------------------------------
// mandates
// ---------------------------------------------------------------------------

func (m *MsgCreateMandate) GetSigners() []sdk.AccAddress { return []sdk.AccAddress{m.Owner} }

func (m *MsgCreateMandate) ValidateBasic() error {
	if m.Owner.Empty() {
		return ErrInvalidAmount.Wrap("owner is required")
	}
	if m.Payee.Empty() {
		return ErrInvalidAmount.Wrap("payee is required")
	}
	if m.Owner.Equals(m.Payee) {
		return ErrInvalidAmount.Wrap("owner and payee must differ")
	}
	if err := sdk.ValidateDenom(m.Denom); err != nil {
		return ErrInvalidDenom.Wrapf("%v", err)
	}
	if _, err := validateLimit(m.LimitPerPeriod); err != nil {
		return err
	}
	if err := validateMandatePeriod(m.PeriodSeconds); err != nil {
		return err
	}
	if err := validateOrderID(m.OrderId, true); err != nil {
		return err
	}
	if err := validateMemo(m.Memo, DefaultMaxMemoBytes); err != nil {
		return err
	}
	return nil
}

func (m *MsgChargeMandate) GetSigners() []sdk.AccAddress { return []sdk.AccAddress{m.Payee} }

func (m *MsgChargeMandate) ValidateBasic() error {
	if m.Payee.Empty() {
		return ErrInvalidAmount.Wrap("payee is required")
	}
	if m.MandateId == "" {
		return ErrMandateNotFound.Wrap("mandate id is required")
	}
	if _, err := validateLimit(m.Amount); err != nil {
		return ErrInvalidAmount.Wrap("amount must be a positive integer")
	}
	return validateOrderID(m.OrderId, true)
}

func (m *MsgRevokeMandate) GetSigners() []sdk.AccAddress { return []sdk.AccAddress{m.Owner} }

func (m *MsgRevokeMandate) ValidateBasic() error {
	if m.Owner.Empty() {
		return ErrInvalidAmount.Wrap("owner is required")
	}
	if m.MandateId == "" {
		return ErrMandateNotFound.Wrap("mandate id is required")
	}
	return nil
}
