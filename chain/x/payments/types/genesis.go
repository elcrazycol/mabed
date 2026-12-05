package types

import (
	"cosmossdk.io/math"
	sdk "github.com/cosmos/cosmos-sdk/types"
)

func DefaultGenesis() *GenesisState {
	return &GenesisState{
		Params:         DefaultParams(),
		Intents:        []PaymentIntent{},
		Escrows:        []Escrow{},
		Mandates:       []Mandate{},
		MandateCharges: []MandateCharge{},
	}
}

func parseGenesisAmount(value string) (math.Int, error) {
	if value == "" {
		return math.ZeroInt(), nil
	}
	amount, ok := math.NewIntFromString(value)
	if !ok || amount.IsNegative() {
		return math.Int{}, ErrInvalidAmount.Wrap("amount must be non-negative")
	}
	return amount, nil
}

func (gs GenesisState) Validate() error {
	if err := gs.Params.Validate(); err != nil {
		return err
	}

	intents := make(map[string]struct{}, len(gs.Intents))
	for _, intent := range gs.Intents {
		if intent.IntentId == "" {
			return ErrIntentNotFound.Wrap("genesis intent has no id")
		}
		if _, dup := intents[intent.IntentId]; dup {
			return ErrInvalidAmount.Wrapf("duplicate intent %s", intent.IntentId)
		}
		intents[intent.IntentId] = struct{}{}
		if intent.Payee.Empty() {
			return ErrInvalidAmount.Wrapf("intent %s has no payee", intent.IntentId)
		}
		if !intent.Amount.IsValid() || intent.Amount.IsZero() {
			return ErrInvalidAmount.Wrapf("intent %s has invalid amount", intent.IntentId)
		}
		if intent.Payer.Empty() && intent.Status != INTENT_STATUS_OPEN && intent.Status != INTENT_STATUS_CANCELLED && intent.Status != INTENT_STATUS_EXPIRED {
			return ErrInvalidStatus.Wrapf("intent %s has no payer", intent.IntentId)
		}
	}

	escrows := make(map[string]struct{}, len(gs.Escrows))
	for _, escrow := range gs.Escrows {
		if escrow.EscrowId == "" {
			return ErrEscrowNotFound.Wrap("genesis escrow has no id")
		}
		if _, dup := escrows[escrow.EscrowId]; dup {
			return ErrInvalidAmount.Wrapf("duplicate escrow %s", escrow.EscrowId)
		}
		escrows[escrow.EscrowId] = struct{}{}
		if escrow.Payer.Empty() || escrow.Payee.Empty() {
			return ErrInvalidAmount.Wrapf("escrow %s has no payer or payee", escrow.EscrowId)
		}
		if !escrow.Amount.IsValid() || escrow.Amount.IsZero() {
			return ErrInvalidAmount.Wrapf("escrow %s has invalid amount", escrow.EscrowId)
		}
	}

	mandates := make(map[string]struct{}, len(gs.Mandates))
	for _, mandate := range gs.Mandates {
		if mandate.MandateId == "" {
			return ErrMandateNotFound.Wrap("genesis mandate has no id")
		}
		if _, dup := mandates[mandate.MandateId]; dup {
			return ErrInvalidAmount.Wrapf("duplicate mandate %s", mandate.MandateId)
		}
		mandates[mandate.MandateId] = struct{}{}
		if mandate.Owner.Empty() || mandate.Payee.Empty() {
			return ErrInvalidAmount.Wrapf("mandate %s has no owner or payee", mandate.MandateId)
		}
		if err := sdk.ValidateDenom(mandate.Denom); err != nil {
			return ErrInvalidDenom.Wrapf("mandate %s: %v", mandate.MandateId, err)
		}
		if _, err := validateLimit(mandate.LimitPerPeriod); err != nil {
			return ErrInvalidAmount.Wrapf("mandate %s: %v", mandate.MandateId, err)
		}
		if _, err := parseGenesisAmount(mandate.SpentInPeriod); err != nil {
			return ErrInvalidAmount.Wrapf("mandate %s: invalid spent amount", mandate.MandateId)
		}
		if _, err := parseGenesisAmount(mandate.TotalSpent); err != nil {
			return ErrInvalidAmount.Wrapf("mandate %s: invalid total spent", mandate.MandateId)
		}
	}

	for _, charge := range gs.MandateCharges {
		if _, ok := mandates[charge.MandateId]; !ok {
			return ErrMandateNotFound.Wrapf("charge for unknown mandate %s", charge.MandateId)
		}
		if charge.OrderId == "" {
			return ErrInvalidOrderID.Wrap("genesis charge has no order id")
		}
		if !charge.Amount.IsValid() || !charge.Amount.Amount.IsPositive() {
			return ErrInvalidAmount.Wrapf("charge %s has invalid amount", charge.OrderId)
		}
	}
	return nil
}
