package types

import (
	"fmt"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

// GenesisState defines the PoAT module genesis state.
// At genesis there are no pre-existing activity proofs.
type GenesisState struct {
	Params Params          `json:"params"`
	Proofs []ActivityProof `json:"proofs"`
}

// Params holds the governance-settable parameters for the PoAT module.
type Params struct {
	// MaxProofsPerBlock caps proof submissions per block to prevent spam.
	MaxProofsPerBlock uint64 `json:"max_proofs_per_block"`
	// AllowedProofTypes is the set of accepted proof type strings.
	// An empty slice means all types are accepted (open during early development).
	AllowedProofTypes []string `json:"allowed_proof_types"`
	// AllowedVerifiers lists addresses authorized to accept or reject proofs.
	// The governance authority is always authorized; this list extends that
	// with additional trusted verifiers registered through governance.
	AllowedVerifiers []string `json:"allowed_verifiers"`
}

// DefaultParams returns safe defaults for the PoAT module.
func DefaultParams() Params {
	return Params{
		MaxProofsPerBlock: 100,
		AllowedProofTypes: []string{},
		AllowedVerifiers:  []string{},
	}
}

// IsProofTypeAllowed reports whether the proof type is accepted under the
// current parameters. An empty allow-list means every syntactically valid
// type is accepted.
func (p Params) IsProofTypeAllowed(proofType string) bool {
	if len(p.AllowedProofTypes) == 0 {
		return true
	}
	for _, allowed := range p.AllowedProofTypes {
		if allowed == proofType {
			return true
		}
	}
	return false
}

// IsVerifierAllowed reports whether the address may verify proofs. The
// governance authority is always authorized; a non-empty list extends
// verification rights to the listed addresses.
func (p Params) IsVerifierAllowed(authority, verifier string) bool {
	if verifier == authority {
		return true
	}
	for _, allowed := range p.AllowedVerifiers {
		if allowed == verifier {
			return true
		}
	}
	return false
}

// DefaultGenesis returns the default genesis state for PoAT.
func DefaultGenesis() *GenesisState {
	return &GenesisState{
		Params: DefaultParams(),
		Proofs: []ActivityProof{},
	}
}

// Validate performs full validation of the genesis state: unique proof IDs
// plus well-formed proof records and parameters.
func (gs GenesisState) Validate() error {
	if gs.Params.MaxProofsPerBlock == 0 {
		return ErrBlockLimitExceeded.Wrap("max_proofs_per_block must be positive")
	}
	for _, verifier := range gs.Params.AllowedVerifiers {
		if _, err := sdk.AccAddressFromBech32(verifier); err != nil {
			return ErrUnauthorized.Wrapf("invalid allowed_verifiers entry %q: %v", verifier, err)
		}
	}
	seen := make(map[string]bool)
	for _, p := range gs.Proofs {
		if seen[p.ID] {
			return ErrDuplicateProofID
		}
		seen[p.ID] = true
		if p.ID == "" {
			return ErrDuplicateProofID.Wrap("proof ID must not be empty")
		}
		if _, err := sdk.AccAddressFromBech32(p.Submitter); err != nil {
			return ErrUnauthorized.Wrapf("proof %q has invalid submitter address: %v", p.ID, err)
		}
		if err := ValidateCID(p.CommitmentCID); err != nil {
			return ErrInvalidCID.Wrapf("proof %q: %v", p.ID, err)
		}
		if err := ValidateProofType(p.ProofType); err != nil {
			return ErrInvalidProofType.Wrapf("proof %q: %v", p.ID, err)
		}
		if err := ValidateMetadataHash(p.MetadataHash); err != nil {
			return ErrInvalidHash.Wrapf("proof %q: %v", p.ID, err)
		}
		if p.Status < ProofStatusPending || p.Status > ProofStatusRevoked {
			return ErrInvalidProofType.Wrapf("proof %q has out-of-range status %d", p.ID, p.Status)
		}
		if p.SubmittedAt.IsZero() {
			return fmt.Errorf("poat: proof %q must have a non-zero submitted_at", p.ID)
		}
	}
	return nil
}
