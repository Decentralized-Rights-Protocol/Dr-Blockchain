package keeper

import (
	"testing"

	"github.com/cosmos/cosmos-sdk/types/query"
)

func TestListActivityProofsUnfiltered(t *testing.T) {
	ctx, k := newTestContext(t, 1)
	for _, id := range []string{"p1", "p2", "p3", "p4", "p5"} {
		k.SetActivityProof(ctx, sampleProof(id, validAddr))
	}

	all, pageResp, err := k.ListActivityProofs(ctx, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 5 || all[0].ID != "p1" || all[4].ID != "p5" {
		t.Fatalf("unexpected default page: %+v", all)
	}
	if pageResp == nil || pageResp.NextKey != nil {
		t.Fatalf("expected exhausted default page, got %+v", pageResp)
	}

	first, pageResp, err := k.ListActivityProofs(ctx, "", &query.PageRequest{Limit: 2, CountTotal: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(first) != 2 || first[0].ID != "p1" || first[1].ID != "p2" {
		t.Fatalf("unexpected first page: %+v", first)
	}
	if pageResp.Total != 5 || pageResp.NextKey == nil {
		t.Fatalf("unexpected pagination: %+v", pageResp)
	}

	second, pageResp, err := k.ListActivityProofs(ctx, "", &query.PageRequest{Key: pageResp.NextKey, Limit: 2, CountTotal: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(second) != 2 || second[0].ID != "p3" || second[1].ID != "p4" {
		t.Fatalf("unexpected second page: %+v", second)
	}

	last, pageResp, err := k.ListActivityProofs(ctx, "", &query.PageRequest{Key: pageResp.NextKey, Limit: 2})
	if err != nil {
		t.Fatal(err)
	}
	if len(last) != 1 || last[0].ID != "p5" || pageResp.NextKey != nil {
		t.Fatalf("unexpected last page: %+v %+v", last, pageResp)
	}
}

func TestListActivityProofsBySubmitter(t *testing.T) {
	ctx, k := newTestContext(t, 1)
	for _, id := range []string{"a1", "a2", "a3"} {
		k.SetActivityProof(ctx, sampleProof(id, validAddr))
	}
	for _, id := range []string{"b1", "b2"} {
		k.SetActivityProof(ctx, sampleProof(id, secondAddr))
	}

	page, pageResp, err := k.ListActivityProofs(ctx, validAddr, &query.PageRequest{Offset: 1, Limit: 2, CountTotal: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(page) != 2 || page[0].ID != "a2" || page[1].ID != "a3" {
		t.Fatalf("unexpected filtered page: %+v", page)
	}
	if pageResp.Total != 3 || pageResp.NextKey != nil {
		t.Fatalf("unexpected filtered pagination: %+v", pageResp)
	}

	reverse, pageResp, err := k.ListActivityProofs(ctx, validAddr, &query.PageRequest{Limit: 2, Reverse: true, CountTotal: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(reverse) != 2 || reverse[0].ID != "a3" || reverse[1].ID != "a2" || pageResp.Total != 3 {
		t.Fatalf("unexpected reversed page: %+v", reverse)
	}

	if _, _, err := k.ListActivityProofs(ctx, validAddr, &query.PageRequest{Key: []byte("x")}); err == nil {
		t.Fatal("key-based filtered pagination must be rejected")
	}
}
