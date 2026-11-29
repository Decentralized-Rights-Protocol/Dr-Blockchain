package types

import (
	"fmt"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

type GenesisState struct {
	Params  Params         `json:"params"`
	Records []StatusRecord `json:"records"`
}

type Params struct {
	// AllowedIssuers: if non-empty, only these addresses may issue status records.
	// Empty means governance address is the sole issuer by default.
	AllowedIssuers []string `json:"allowed_issuers"`
}

func DefaultParams() Params { return Params{AllowedIssuers: []string{}} }

func DefaultGenesis() *GenesisState {
	return &GenesisState{Params: DefaultParams(), Records: []StatusRecord{}}
}

// IsIssuerAllowed reports whether the address may issue status records under
// the current parameters. An empty allow-list restricts issuance to the
// governance module account, which the keeper checks separately.
func (p Params) IsIssuerAllowed(issuer string) bool {
	for _, allowed := range p.AllowedIssuers {
		if allowed == issuer {
			return true
		}
	}
	return false
}

func (gs GenesisState) Validate() error {
	seen := make(map[string]bool)
	for _, r := range gs.Records {
		if seen[r.ID] {
			return ErrDuplicateRecordID
		}
		seen[r.ID] = true
		if r.ID == "" {
			return ErrDuplicateRecordID.Wrap("record ID must not be empty")
		}
		if _, err := sdk.AccAddressFromBech32(r.Subject); err != nil {
			return ErrUnauthorizedIssuer.Wrapf("record %q has invalid subject address: %v", r.ID, err)
		}
		if _, err := sdk.AccAddressFromBech32(r.Issuer); err != nil {
			return ErrUnauthorizedIssuer.Wrapf("record %q has invalid issuer address: %v", r.ID, err)
		}
		if !IsValidStatusLevel(string(r.StatusLevel)) {
			return ErrInvalidStatusLevel.Wrapf("record %q has unknown status_level %q", r.ID, r.StatusLevel)
		}
		if len(r.RevocationReason) > MaxReasonLength {
			return fmt.Errorf("post: record %q revocation reason exceeds %d bytes", r.ID, MaxReasonLength)
		}
	}
	return nil
}
