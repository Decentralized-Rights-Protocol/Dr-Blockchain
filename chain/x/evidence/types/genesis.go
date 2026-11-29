package types

import (
	"errors"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

type GenesisState struct {
	Params      Params               `json:"params"`
	Commitments []EvidenceCommitment `json:"commitments"`
}

// Params holds governance-tunable parameters for the evidence module.
type Params struct {
	// MaxCommitmentsPerBlock caps submissions per block. Must be > 0.
	MaxCommitmentsPerBlock uint64 `json:"max_commitments_per_block"`
	// AllowedEvidenceTypes: empty = all well-formed types allowed.
	AllowedEvidenceTypes []string `json:"allowed_evidence_types"`
	// IPFSGatewayURL is the default public IPFS gateway for CID resolution.
	// This is a convenience param and NOT used for on-chain verification.
	// Override with DRP_IPFS_GATEWAY_URL env var in off-chain services.
	IPFSGatewayURL string `json:"ipfs_gateway_url"`
}

func DefaultParams() Params {
	return Params{
		MaxCommitmentsPerBlock: 50,
		AllowedEvidenceTypes:   []string{},
		IPFSGatewayURL:         "https://ipfs.io/ipfs/",
	}
}

func DefaultGenesis() *GenesisState {
	return &GenesisState{Params: DefaultParams(), Commitments: []EvidenceCommitment{}}
}

// Validate performs full genesis validation. Every commitment must satisfy
// the same invariants enforced by the message server, so imported state can
// never contain records that the live state machine would reject.
func (gs GenesisState) Validate() error {
	if gs.Params.MaxCommitmentsPerBlock == 0 {
		return errors.New("drpevidence: max_commitments_per_block must be positive")
	}
	seenID := make(map[string]bool, len(gs.Commitments))
	seenCID := make(map[string]bool, len(gs.Commitments))
	for _, c := range gs.Commitments {
		if seenID[c.ID] {
			return errors.New("drpevidence: duplicate commitment ID in genesis")
		}
		seenID[c.ID] = true
		if seenCID[c.CID] {
			return errors.New("drpevidence: duplicate commitment CID in genesis")
		}
		seenCID[c.CID] = true
		if c.ID == "" {
			return errors.New("drpevidence: commitment ID must not be empty")
		}
		if _, err := sdk.AccAddressFromBech32(c.Submitter); err != nil {
			return errors.New("drpevidence: commitment submitter must be a valid bech32 address")
		}
		if err := ValidateCIDv1(c.CID); err != nil {
			return errors.New("drpevidence: commitment CID must be a valid CIDv1 string")
		}
		if err := ValidateHashHex(c.ContentHash); err != nil {
			return errors.New("drpevidence: commitment content_hash must be lowercase hex SHA-256")
		}
		if err := ValidateHashHex(c.MetadataHash); err != nil {
			return errors.New("drpevidence: commitment metadata_hash must be lowercase hex SHA-256")
		}
		if err := ValidateEvidenceType(c.EvidenceType); err != nil {
			return errors.New("drpevidence: commitment evidence_type is invalid")
		}
		if !IsEvidenceTypeAllowed(gs.Params, c.EvidenceType) {
			return errors.New("drpevidence: commitment evidence_type is not in the allowed set")
		}
		if c.Status < CommitmentPending || c.Status > CommitmentRevoked {
			return errors.New("drpevidence: commitment status is out of range")
		}
		if c.SubmittedAt.IsZero() {
			return errors.New("drpevidence: commitment submitted_at must be set")
		}
	}
	return nil
}
