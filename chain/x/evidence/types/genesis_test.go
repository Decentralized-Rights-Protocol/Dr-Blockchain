package types

import (
	"testing"
	"time"
)

func validGenesisCommitment() EvidenceCommitment {
	return EvidenceCommitment{
		ID:           BuildCommitmentID(validSubmitter, validCID, 1),
		Submitter:    validSubmitter,
		CID:          validCID,
		ContentHash:  validHash,
		MetadataHash: validHash,
		EvidenceType: "activity",
		Status:       CommitmentPending,
		SubmittedAt:  time.Unix(1, 0).UTC(),
	}
}

func TestDefaultGenesisValidate(t *testing.T) {
	if err := DefaultGenesis().Validate(); err != nil {
		t.Fatalf("default genesis rejected: %v", err)
	}
}

func TestGenesisValidate(t *testing.T) {
	gs := GenesisState{Params: DefaultParams(), Commitments: []EvidenceCommitment{validGenesisCommitment()}}
	if err := gs.Validate(); err != nil {
		t.Fatalf("valid genesis rejected: %v", err)
	}

	dupID := gs
	dupID.Commitments = append(dupID.Commitments, validGenesisCommitment())
	if err := dupID.Validate(); err == nil {
		t.Fatal("duplicate commitment ID accepted")
	}

	dupCID := gs
	second := validGenesisCommitment()
	second.ID = BuildCommitmentID(validSubmitter, validCID, 2)
	dupCID.Commitments = append(dupCID.Commitments, second)
	if err := dupCID.Validate(); err == nil {
		t.Fatal("duplicate CID accepted")
	}

	badCID := gs
	badCID.Commitments[0].CID = invalidCID
	if err := badCID.Validate(); err == nil {
		t.Fatal("invalid CID accepted")
	}

	badHash := gs
	badHash.Commitments[0].ContentHash = shortHash
	if err := badHash.Validate(); err == nil {
		t.Fatal("invalid content hash accepted")
	}

	badType := gs
	badType.Commitments[0].EvidenceType = "unlisted"
	if err := badType.Validate(); err == nil {
		t.Fatal("evidence type outside allow-list accepted")
	}

	badParams := gs
	badParams.Params.MaxCommitmentsPerBlock = 0
	if err := badParams.Validate(); err == nil {
		t.Fatal("zero block limit accepted")
	}
}
