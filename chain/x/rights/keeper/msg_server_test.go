package keeper

import (
	"strings"
	"testing"
	"time"

	dbm "github.com/cometbft/cometbft-db"
	"github.com/cometbft/cometbft/libs/log"
	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
	"github.com/cosmos/cosmos-sdk/store/rootmulti"
	storetypes "github.com/cosmos/cosmos-sdk/store/types"
	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/decentralized-rights-protocol/drp/chain/x/rights/types"
)

var (
	proposerA = sdk.AccAddress(make([]byte, 20)).String()
	proposerB = sdk.AccAddress(make([]byte, 19)).String()
	validCID  = "bafkreihdwdcefgh4dqkjv67uzcmw7ojee6xedzdetojuzjevtenxquvyku"
)

func newTestContext(t *testing.T, height int64) (sdk.Context, Keeper) {
	t.Helper()
	key := storetypes.NewKVStoreKey(types.StoreKey)
	db := dbm.NewMemDB()
	ms := rootmulti.NewStore(db, log.NewNopLogger())
	ms.MountStoreWithDB(key, storetypes.StoreTypeIAVL, db)
	if err := ms.LoadLatestVersion(); err != nil {
		t.Fatal(err)
	}
	k := NewKeeper(nil, key)
	ctx := sdk.NewContext(ms, cmtproto.Header{ChainID: "rights-test", Height: height, Time: time.Unix(height, 0).UTC()}, false, log.NewNopLogger())
	return ctx, k
}

func TestSubmitRightsProposalSuccess(t *testing.T) {
	ctx, k := newTestContext(t, 1)
	server := NewMsgServerImpl(k)

	msg := types.NewMsgSubmitRightsProposal(proposerA, "Right to education access",
		"Establish a protocol-level education rights registry", "education", validCID, "Improves access")
	if _, err := server.SubmitRightsProposal(sdk.WrapSDKContext(ctx), msg); err != nil {
		t.Fatalf("submit: %v", err)
	}

	proposal, found := k.GetProposal(ctx, 1)
	if !found {
		t.Fatal("proposal not persisted")
	}
	if proposal.Proposer != proposerA || proposal.Status != types.RightsProposalStatusDeposit {
		t.Fatalf("unexpected proposal: %+v", proposal)
	}
	if proposal.VotingEndTime.Before(proposal.SubmittedAt) {
		t.Fatal("voting end time before submission")
	}
	if k.NextProposalID(ctx) != 2 {
		t.Fatal("proposal counter not advanced")
	}

	second := types.NewMsgSubmitRightsProposal(proposerB, "Second proposal", "desc", "healthcare", "", "")
	if _, err := server.SubmitRightsProposal(sdk.WrapSDKContext(ctx), second); err != nil {
		t.Fatalf("second submit: %v", err)
	}
	if _, found := k.GetProposal(ctx, 2); !found {
		t.Fatal("second proposal not persisted")
	}
}

func TestSubmitRightsProposalValidation(t *testing.T) {
	ctx, k := newTestContext(t, 1)
	_ = k
	server := NewMsgServerImpl(k)

	emptyTitle := types.NewMsgSubmitRightsProposal(proposerA, "", "desc", "education", "", "")
	if _, err := server.SubmitRightsProposal(sdk.WrapSDKContext(ctx), emptyTitle); err == nil {
		t.Fatal("empty title accepted")
	}

	badCategory := types.NewMsgSubmitRightsProposal(proposerA, "Title", "desc", "speculation", "", "")
	if _, err := server.SubmitRightsProposal(sdk.WrapSDKContext(ctx), badCategory); err == nil {
		t.Fatal("unknown category accepted")
	}

	badCID := types.NewMsgSubmitRightsProposal(proposerA, "Title", "desc", "education", "QmNotACID", "")
	if _, err := server.SubmitRightsProposal(sdk.WrapSDKContext(ctx), badCID); err == nil {
		t.Fatal("invalid evidence CID accepted")
	}

	longImpact := types.NewMsgSubmitRightsProposal(proposerA, "Title", "desc", "education", "", strings.Repeat("x", 501))
	if _, err := server.SubmitRightsProposal(sdk.WrapSDKContext(ctx), longImpact); err == nil {
		t.Fatal("over-long impact statement accepted")
	}
}

func TestQueryServerParamsAndProposal(t *testing.T) {
	ctx, k := newTestContext(t, 1)
	server := NewMsgServerImpl(k)
	if _, err := server.SubmitRightsProposal(sdk.WrapSDKContext(ctx),
		types.NewMsgSubmitRightsProposal(proposerA, "Title", "desc", "privacy", "", "")); err != nil {
		t.Fatalf("submit: %v", err)
	}

	queries := NewQueryServer(k)
	paramsRes, err := queries.Params(sdk.WrapSDKContext(ctx), &types.QueryParamsRequest{})
	if err != nil {
		t.Fatalf("query params: %v", err)
	}
	if len(paramsRes.ParamsJson) == 0 {
		t.Fatal("params json empty")
	}

	proposalRes, err := queries.Proposal(sdk.WrapSDKContext(ctx), &types.QueryProposalRequest{ProposalId: 1})
	if err != nil {
		t.Fatalf("query proposal: %v", err)
	}
	if len(proposalRes.RecordJson) == 0 {
		t.Fatal("record json empty")
	}

	if _, err := queries.Proposal(sdk.WrapSDKContext(ctx), &types.QueryProposalRequest{ProposalId: 99}); err == nil {
		t.Fatal("unknown proposal query accepted")
	}
}
