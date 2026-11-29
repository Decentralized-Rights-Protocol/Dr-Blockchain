package types

import (
	"errors"
	"fmt"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

type GenesisState struct {
	Params      Params       `json:"params"`
	TrustStates []TrustState `json:"trust_states"`
}

type Params struct {
	// MaxActivityRefs caps the number of activity proof IDs stored per address.
	MaxActivityRefs uint64 `json:"max_activity_refs"`
}

func DefaultParams() Params { return Params{MaxActivityRefs: 1000} }

func DefaultGenesis() *GenesisState {
	return &GenesisState{Params: DefaultParams(), TrustStates: []TrustState{}}
}

func (gs GenesisState) Validate() error {
	if gs.Params.MaxActivityRefs == 0 {
		return fmt.Errorf("trust: max_activity_refs must be positive")
	}
	seen := make(map[string]bool)
	for _, ts := range gs.TrustStates {
		if seen[ts.Address] {
			return errors.New("trust: duplicate address in genesis")
		}
		seen[ts.Address] = true
		if _, err := sdk.AccAddressFromBech32(ts.Address); err != nil {
			return fmt.Errorf("trust: invalid address %q: %v", ts.Address, err)
		}
		if len(ts.ActivityRefs) > int(gs.Params.MaxActivityRefs) {
			return fmt.Errorf("trust: address %q exceeds max_activity_refs", ts.Address)
		}
	}
	return nil
}
