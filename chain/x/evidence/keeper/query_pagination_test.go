package keeper

import (
	"testing"
	"time"

	"github.com/cosmos/cosmos-sdk/types/query"

	"github.com/decentralized-rights-protocol/drp/chain/x/evidence/types"
)

func sampleCommitment(id, submitter string) types.EvidenceCommitment {
	return types.EvidenceCommitment{
		ID:          id,
		Submitter:   submitter,
		CID:         validCID,
		ContentHash: validHash,
		Status:      types.CommitmentPending,
		SubmittedAt: time.Unix(1, 0).UTC(),
	}
}

func TestListCommitmentsUnfiltered(t *testing.T) {
	ctx, k := newTestContext(t, 1)
	for _, id := range []string{"c1", "c2", "c3"} {
		k.AnchorCommitment(ctx, sampleCommitment(id, validAddr))
	}

	all, pageResp, err := k.ListCommitments(ctx, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 3 || all[0].ID != "c1" || all[2].ID != "c3" {
		t.Fatalf("unexpected default page: %+v", all)
	}
	if pageResp.NextKey != nil {
		t.Fatalf("expected exhausted default page, got %+v", pageResp)
	}

	page, pageResp, err := k.ListCommitments(ctx, "", &query.PageRequest{Limit: 1, CountTotal: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(page) != 1 || page[0].ID != "c1" || pageResp.Total != 3 || pageResp.NextKey == nil {
		t.Fatalf("unexpected first page: %+v %+v", page, pageResp)
	}
}

func TestListCommitmentsBySubject(t *testing.T) {
	ctx, k := newTestContext(t, 1)
	for _, id := range []string{"a1", "a2"} {
		k.AnchorCommitment(ctx, sampleCommitment(id, validAddr))
	}
	k.AnchorCommitment(ctx, sampleCommitment("b1", secondAddr))

	page, pageResp, err := k.ListCommitments(ctx, validAddr, &query.PageRequest{Limit: 1, CountTotal: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(page) != 1 || page[0].ID != "a1" || pageResp.Total != 2 || pageResp.NextKey != nil {
		t.Fatalf("unexpected filtered page: %+v %+v", page, pageResp)
	}

	if _, _, err := k.ListCommitments(ctx, validAddr, &query.PageRequest{Key: []byte("x")}); err == nil {
		t.Fatal("key-based filtered pagination must be rejected")
	}
}
