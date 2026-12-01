package keeper

import (
	"testing"
	"time"

	"github.com/cosmos/cosmos-sdk/types/query"

	"github.com/decentralized-rights-protocol/drp/chain/x/rights/types"
)

func sampleProposal(id uint64, proposer string) types.RightsProposal {
	return types.RightsProposal{
		ID:             id,
		Proposer:       proposer,
		Title:          "Proposal",
		Description:    "Description",
		RightsCategory: types.RightsCategoryEducation,
		Status:         types.RightsProposalStatusDeposit,
		SubmittedAt:    time.Unix(1, 0).UTC(),
	}
}

func TestListProposalsPagination(t *testing.T) {
	ctx, k := newTestContext(t, 1)
	for i := uint64(1); i <= 5; i++ {
		k.SetProposal(ctx, sampleProposal(i, proposerA))
	}

	all, pageResp, err := k.ListProposals(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 5 || all[0].ID != 1 || all[4].ID != 5 {
		t.Fatalf("unexpected default page: %+v", all)
	}
	if pageResp.NextKey != nil {
		t.Fatalf("expected exhausted default page, got %+v", pageResp)
	}

	first, pageResp, err := k.ListProposals(ctx, &query.PageRequest{Limit: 2, CountTotal: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(first) != 2 || first[0].ID != 1 || first[1].ID != 2 || pageResp.Total != 5 || pageResp.NextKey == nil {
		t.Fatalf("unexpected first page: %+v %+v", first, pageResp)
	}

	second, pageResp, err := k.ListProposals(ctx, &query.PageRequest{Key: pageResp.NextKey, Limit: 2, CountTotal: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(second) != 2 || second[0].ID != 3 || second[1].ID != 4 {
		t.Fatalf("unexpected second page: %+v", second)
	}

	last, pageResp, err := k.ListProposals(ctx, &query.PageRequest{Key: pageResp.NextKey, Limit: 2})
	if err != nil {
		t.Fatal(err)
	}
	if len(last) != 1 || last[0].ID != 5 || pageResp.NextKey != nil {
		t.Fatalf("unexpected last page: %+v %+v", last, pageResp)
	}
}
