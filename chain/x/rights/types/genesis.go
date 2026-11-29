package types

import (
	"errors"
	"fmt"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

type GenesisState struct {
	Params    Params           `json:"params"`
	Proposals []RightsProposal `json:"proposals"`
	NextID    uint64           `json:"next_id"`
}

type Params struct {
	// VotingPeriod is the duration of the voting window (in seconds).
	VotingPeriodSeconds int64 `json:"voting_period_seconds"`
	// MinDeposit is the minimum deposit required to activate a proposal (in udrp).
	MinDeposit uint64 `json:"min_deposit"`
}

func DefaultParams() Params {
	return Params{
		VotingPeriodSeconds: 172800,
		MinDeposit:          10000000,
	}
}

func DefaultGenesis() *GenesisState {
	return &GenesisState{
		Params:    DefaultParams(),
		Proposals: []RightsProposal{},
		NextID:    1,
	}
}

func (gs GenesisState) Validate() error {
	if gs.Params.VotingPeriodSeconds <= 0 {
		return fmt.Errorf("rights: voting_period_seconds must be positive")
	}
	if gs.Params.MinDeposit == 0 {
		return fmt.Errorf("rights: min_deposit must be positive")
	}
	var maxID uint64
	seen := make(map[uint64]bool)
	for _, p := range gs.Proposals {
		if seen[p.ID] {
			return errors.New("rights: duplicate proposal ID in genesis")
		}
		seen[p.ID] = true
		if p.ID == 0 {
			return errors.New("rights: proposal ID must not be zero")
		}
		if p.ID > maxID {
			maxID = p.ID
		}
		if _, err := sdk.AccAddressFromBech32(p.Proposer); err != nil {
			return fmt.Errorf("rights: proposal %d has invalid proposer address: %v", p.ID, err)
		}
		if p.Title == "" {
			return errors.New("rights: proposal title must not be empty")
		}
		if !IsValidRightsCategory(string(p.RightsCategory)) {
			return ErrInvalidRightsCategory.Wrapf("proposal %d has unknown rights_category %q", p.ID, p.RightsCategory)
		}
	}
	if gs.NextID <= maxID {
		return fmt.Errorf("rights: next_id %d must exceed the highest proposal ID %d", gs.NextID, maxID)
	}
	return nil
}
