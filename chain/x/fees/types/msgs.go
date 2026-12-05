package types

import (
	"cosmossdk.io/math"
	sdk "github.com/cosmos/cosmos-sdk/types"
)

func (m *MsgProposeFeeToken) GetSigners() []sdk.AccAddress {
	return []sdk.AccAddress{m.Proposer}
}

func (m *MsgReviewFeeToken) GetSigners() []sdk.AccAddress {
	return []sdk.AccAddress{m.Authority}
}

func (m *MsgProposeFeeToken) ValidateBasic() error {
	if m.Proposer.Empty() {
		return ErrNotTokenAdmin.Wrap("proposer is required")
	}
	if m.Denom == "" {
		return ErrInvalidFeeTable.Wrap("denom is required")
	}
	price, err := math.LegacyNewDecFromStr(m.PriceUmbd)
	if err != nil || !price.IsPositive() {
		return ErrInvalidFeeTable.Wrap("price_umbd must be a positive decimal")
	}
	return nil
}

func (m *MsgReviewFeeToken) ValidateBasic() error {
	if m.Authority.Empty() {
		return ErrOperatorOnly.Wrap("authority is required")
	}
	if m.Denom == "" {
		return ErrInvalidFeeTable.Wrap("denom is required")
	}
	return nil
}
