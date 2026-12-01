package keeper

import (
	"testing"
	"time"

	"github.com/cosmos/cosmos-sdk/types/query"

	"github.com/decentralized-rights-protocol/drp/chain/x/post/types"
)

func sampleStatusRecord(id, subject string) types.StatusRecord {
	return types.StatusRecord{
		ID:          id,
		Subject:     subject,
		StatusLevel: types.StatusLevelContributor,
		BasisCID:    validCID,
		Issuer:      govAuthority,
		IssuedAt:    time.Unix(1, 0).UTC(),
	}
}

func TestListStatusRecordsUnfiltered(t *testing.T) {
	ctx, k := newTestContext(t, 1)
	for _, id := range []string{"r1", "r2", "r3", "r4"} {
		k.SetStatusRecord(ctx, sampleStatusRecord(id, subjectA))
	}

	all, pageResp, err := k.ListStatusRecords(ctx, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 4 || all[0].ID != "r1" || all[3].ID != "r4" {
		t.Fatalf("unexpected default page: %+v", all)
	}
	if pageResp.NextKey != nil {
		t.Fatalf("expected exhausted default page, got %+v", pageResp)
	}

	page, pageResp, err := k.ListStatusRecords(ctx, "", &query.PageRequest{Limit: 2, CountTotal: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(page) != 2 || page[0].ID != "r1" || pageResp.Total != 4 || pageResp.NextKey == nil {
		t.Fatalf("unexpected first page: %+v %+v", page, pageResp)
	}
}

func TestListStatusRecordsBySubject(t *testing.T) {
	ctx, k := newTestContext(t, 1)
	for _, id := range []string{"a1", "a2"} {
		k.SetStatusRecord(ctx, sampleStatusRecord(id, subjectA))
	}
	for _, id := range []string{"b1", "b2", "b3"} {
		k.SetStatusRecord(ctx, sampleStatusRecord(id, subjectB))
	}

	page, pageResp, err := k.ListStatusRecords(ctx, subjectB, &query.PageRequest{Limit: 2, CountTotal: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(page) != 2 || page[0].ID != "b1" || page[1].ID != "b2" || pageResp.Total != 3 {
		t.Fatalf("unexpected filtered page: %+v %+v", page, pageResp)
	}

	if _, _, err := k.ListStatusRecords(ctx, subjectB, &query.PageRequest{Key: []byte("x")}); err == nil {
		t.Fatal("key-based filtered pagination must be rejected")
	}
}
