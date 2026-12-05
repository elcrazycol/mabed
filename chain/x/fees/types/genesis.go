package types

import "cosmossdk.io/math"

func DefaultGenesis() *GenesisState {
	return &GenesisState{Params: DefaultParams(), Proposals: []FeeProposal{}}
}

func (gs GenesisState) Validate() error {
	if err := gs.Params.Validate(); err != nil {
		return err
	}
	seen := make(map[string]struct{}, len(gs.Proposals))
	for _, proposal := range gs.Proposals {
		if proposal.Denom == "" {
			return ErrInvalidFeeTable.Wrap("proposal has an empty denom")
		}
		if proposal.Proposer.Empty() {
			return ErrNotTokenAdmin.Wrapf("proposal %s has no proposer", proposal.Denom)
		}
		price, err := math.LegacyNewDecFromStr(proposal.PriceUmbd)
		if err != nil || !price.IsPositive() {
			return ErrInvalidFeeTable.Wrapf("proposal %s price", proposal.Denom)
		}
		switch proposal.Status {
		case FEE_PROPOSAL_STATUS_PENDING, FEE_PROPOSAL_STATUS_APPROVED, FEE_PROPOSAL_STATUS_REJECTED:
		default:
			return ErrInvalidFeeTable.Wrapf("proposal %s has an invalid status", proposal.Denom)
		}
		if _, dup := seen[proposal.Denom]; dup {
			return ErrInvalidFeeTable.Wrapf("duplicate proposal %s", proposal.Denom)
		}
		seen[proposal.Denom] = struct{}{}
	}
	return nil
}
