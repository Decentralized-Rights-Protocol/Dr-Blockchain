package keeper

import (
	"testing"

	"github.com/cosmos/cosmos-sdk/types/query"

	"github.com/decentralized-rights-protocol/drp/chain/x/trust/types"
)

func TestListTrustStatesPagination(t *testing.T) {
	ctx, k := newTestContext(t, 1)
	for _, addr := range []string{govAuthority, otherAddr, participant} {
		k.SetTrustState(ctx, types.TrustState{Address: addr, TrustScore: 10})
	}

	all, pageResp, err := k.ListTrustStates(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 3 {
		t.Fatalf("unexpected default page: %+v", all)
	}
	if pageResp.NextKey != nil {
		t.Fatalf("expected exhausted default page, got %+v", pageResp)
	}

	page, pageResp, err := k.ListTrustStates(ctx, &query.PageRequest{Limit: 2, CountTotal: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(page) != 2 || pageResp.Total != 3 || pageResp.NextKey == nil {
		t.Fatalf("unexpected first page: %+v %+v", page, pageResp)
	}

	last, pageResp, err := k.ListTrustStates(ctx, &query.PageRequest{Key: pageResp.NextKey, Limit: 2})
	if err != nil {
		t.Fatal(err)
	}
	if len(last) != 1 || pageResp.NextKey != nil {
		t.Fatalf("unexpected last page: %+v %+v", last, pageResp)
	}
}
