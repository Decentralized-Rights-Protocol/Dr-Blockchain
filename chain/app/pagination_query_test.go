package app

import (
	"encoding/json"
	"testing"
	"time"

	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
	"github.com/cosmos/cosmos-sdk/baseapp"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/query"

	evidencekeeper "github.com/decentralized-rights-protocol/drp/chain/x/evidence/keeper"
	evidencetypes "github.com/decentralized-rights-protocol/drp/chain/x/evidence/types"
)

const paginationTestHash = "b37f2d4fc68b519925916eb219e6d6646614e5f0ba180e72fbbc260f74fc77fd"

// TestEvidenceListQueryPagination submits several commitments through the
// application and verifies the paginated gRPC list endpoint end to end.
func TestEvidenceListQueryPagination(t *testing.T) {
	app, addr, priv, enc, _ := setupEvidenceApp(t)

	beginBlockAt(app, 1, time.Unix(2, 0).UTC())
	msgs := []sdk.Msg{}
	for _, cid := range []string{
		"bafkreihdwdcefgh4dqkjv67uzcmw7ojee6xedzdetojuzjevtenxquvyku",
		"bafkreiawgz5kznt2jiaxzdnivokwqlglheegg6apoekn3ifa4dcvmrghyq",
		"bafkreifr5gjsiuc32mw2bypylxhv4gnatwyeqhukcx3cyqplgibqjkhje4",
	} {
		msgs = append(msgs, evidencetypes.NewMsgAnchorEvidence(addr.String(), cid, paginationTestHash, paginationTestHash, "activity"))
	}
	signAndDeliver(t, app, enc, msgs, priv, addr)
	app.EndBlock(abciEndBlock(1))
	app.Commit()

	ctx := app.NewUncachedContext(false, cmtproto.Header{ChainID: evidenceChainID, Height: 1})
	queryHelper := baseapp.NewQueryServerTestHelper(ctx, app.interfaceRegistry)
	evidencetypes.RegisterQueryServer(queryHelper, evidencekeeper.NewQueryServer(app.EvidenceKeeper))
	q := evidencetypes.NewQueryClient(queryHelper)

	res, err := q.Commitments(sdk.WrapSDKContext(ctx), &evidencetypes.QueryCommitmentsRequest{
		Pagination: &query.PageRequest{Limit: 2, CountTotal: true},
	})
	if err != nil {
		t.Fatalf("commitments list query: %v", err)
	}
	if res.Pagination == nil || res.Pagination.Total != 3 || res.Pagination.NextKey == nil {
		t.Fatalf("unexpected pagination: %+v", res.Pagination)
	}
	var page1 []map[string]any
	if err := json.Unmarshal(res.RecordsJson, &page1); err != nil {
		t.Fatal(err)
	}
	if len(page1) != 2 {
		t.Fatalf("expected 2 records on first page, got %d", len(page1))
	}

	res2, err := q.Commitments(sdk.WrapSDKContext(ctx), &evidencetypes.QueryCommitmentsRequest{
		Pagination: &query.PageRequest{Key: res.Pagination.NextKey, Limit: 2},
	})
	if err != nil {
		t.Fatalf("commitments second page: %v", err)
	}
	var page2 []map[string]any
	if err := json.Unmarshal(res2.RecordsJson, &page2); err != nil {
		t.Fatal(err)
	}
	if len(page2) != 1 || res2.Pagination.NextKey != nil {
		t.Fatalf("unexpected second page: %d records, pagination %+v", len(page2), res2.Pagination)
	}
}
