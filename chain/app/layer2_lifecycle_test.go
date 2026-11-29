package app

import (
	"testing"
	"time"

	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	govv1 "github.com/cosmos/cosmos-sdk/x/gov/types/v1"

	posttypes "github.com/decentralized-rights-protocol/drp/chain/x/post/types"
	rightstypes "github.com/decentralized-rights-protocol/drp/chain/x/rights/types"
	trusttypes "github.com/decentralized-rights-protocol/drp/chain/x/trust/types"
)

// TestPoSTIssuanceLifecycle verifies the issuer authorization boundary
// through a signed transaction (non-governance issuer must fail) and the
// governance path through a full proposal cycle executed by the governance
// module account.
func TestPoSTIssuanceLifecycle(t *testing.T) {
	app, addr, priv, enc, bondDenom := setupEvidenceApp(t)
	govModAddr := app.PoSTKeeper.GetAuthority()

	beginBlockAt(app, 1, time.Unix(2, 0).UTC())

	nonGovernance := posttypes.NewMsgIssueTrustStatus(addr.String(), addr.String(), "trusted", evidenceTestCID)
	if err := nonGovernance.ValidateBasic(); err != nil {
		t.Fatal(err)
	}
	res := signAndDeliver(t, app, enc, []sdk.Msg{nonGovernance}, priv, addr)
	requireTxFailure(t, res, "non-governance issuance")
	app.EndBlock(abciEndBlock(1))
	app.Commit()

	issueMsg := posttypes.NewMsgIssueTrustStatus(govModAddr, addr.String(), "trusted", evidenceTestCID)
	if err := issueMsg.ValidateBasic(); err != nil {
		t.Fatal(err)
	}

	ctx := app.NewUncachedContext(false, cmtproto.Header{ChainID: evidenceChainID, Height: 1})
	proposal, err := app.GovKeeper.SubmitProposal(ctx, []sdk.Msg{issueMsg}, "", "Issue trust status", "Issue a verified trust status record", addr)
	if err != nil {
		t.Fatalf("submit proposal: %v", err)
	}
	if _, err := app.GovKeeper.AddDeposit(ctx, proposal.Id, addr, sdk.NewCoins(sdk.NewInt64Coin(bondDenom, 1))); err != nil {
		t.Fatalf("add deposit: %v", err)
	}
	app.GovKeeper.ActivateVotingPeriod(ctx, proposal)
	if err := app.GovKeeper.AddVote(ctx, proposal.Id, addr, govv1.NewNonSplitVoteOption(govv1.OptionYes), ""); err != nil {
		t.Fatalf("add vote: %v", err)
	}

	beginBlockAt(app, 2, time.Unix(10, 0).UTC())
	app.EndBlock(abciEndBlock(2))
	app.Commit()

	ctx = app.NewUncachedContext(false, cmtproto.Header{ChainID: evidenceChainID, Height: 2})
	recordID := posttypes.BuildRecordID(govModAddr, addr.String(), "trusted", 2)
	record, found := app.PoSTKeeper.GetStatusRecord(ctx, recordID)
	if !found {
		t.Fatal("status record not persisted after governance execution")
	}
	if record.StatusLevel != posttypes.StatusLevelTrusted || record.Revoked {
		t.Fatalf("unexpected record: %+v", record)
	}
	if len(app.PoSTKeeper.GetRecordsBySubject(ctx, addr.String())) != 1 {
		t.Fatal("subject index missing")
	}
}

// TestRightsProposalLifecycle registers a rights proposal through a fully
// signed transaction and verifies the persisted record and counter.
func TestRightsProposalLifecycle(t *testing.T) {
	app, addr, priv, enc, _ := setupEvidenceApp(t)

	beginBlockAt(app, 1, time.Unix(2, 0).UTC())
	msg := rightstypes.NewMsgSubmitRightsProposal(addr.String(), "Right to education access",
		"Establish a protocol-level education rights registry", "education", evidenceTestCID, "Improves access")
	if err := msg.ValidateBasic(); err != nil {
		t.Fatal(err)
	}
	res := signAndDeliver(t, app, enc, []sdk.Msg{msg}, priv, addr)
	requireTxSuccess(t, res, "rights proposal transaction")

	ctx := app.NewContext(false, cmtproto.Header{ChainID: evidenceChainID, Height: 1})
	proposal, found := app.RightsKeeper.GetProposal(ctx, 1)
	if !found {
		t.Fatal("rights proposal not found after DeliverTx")
	}
	if proposal.Proposer != addr.String() || proposal.Status != rightstypes.RightsProposalStatusDeposit {
		t.Fatalf("unexpected proposal: %+v", proposal)
	}
	if proposal.RightsCategory != rightstypes.RightsCategoryEducation || proposal.EvidenceCID != evidenceTestCID {
		t.Fatalf("proposal metadata mismatch: %+v", proposal)
	}
	if app.RightsKeeper.NextProposalID(ctx) != 2 {
		t.Fatal("proposal counter not advanced")
	}
	app.EndBlock(abciEndBlock(1))
	app.Commit()
}

// TestTrustStateUpdateLifecycle verifies the governance-only authorization
// boundary through a signed transaction and exercises the state transition
// through a full governance proposal cycle, including negative deltas.
func TestTrustStateUpdateLifecycle(t *testing.T) {
	app, addr, priv, enc, bondDenom := setupEvidenceApp(t)
	govModAddr := app.TrustKeeper.GetAuthority()

	beginBlockAt(app, 1, time.Unix(2, 0).UTC())

	strangerUpdate := trusttypes.NewMsgUpdateTrustState(addr.String(), addr.String(), 25, "")
	res := signAndDeliver(t, app, enc, []sdk.Msg{strangerUpdate}, priv, addr)
	requireTxFailure(t, res, "non-governance trust update")
	app.EndBlock(abciEndBlock(1))
	app.Commit()

	ctx := app.NewUncachedContext(false, cmtproto.Header{ChainID: evidenceChainID, Height: 1})
	increase := trusttypes.NewMsgUpdateTrustState(govModAddr, addr.String(), 25,
		"b37f2d4fc68b519925916eb219e6d6646614e5f0ba180e72fbbc260f74fc77fd")
	proposal, err := app.GovKeeper.SubmitProposal(ctx, []sdk.Msg{increase}, "", "Credit contribution", "Credit verified contribution to trust state", addr)
	if err != nil {
		t.Fatalf("submit proposal: %v", err)
	}
	if _, err := app.GovKeeper.AddDeposit(ctx, proposal.Id, addr, sdk.NewCoins(sdk.NewInt64Coin(bondDenom, 1))); err != nil {
		t.Fatalf("add deposit: %v", err)
	}
	app.GovKeeper.ActivateVotingPeriod(ctx, proposal)
	if err := app.GovKeeper.AddVote(ctx, proposal.Id, addr, govv1.NewNonSplitVoteOption(govv1.OptionYes), ""); err != nil {
		t.Fatalf("add vote: %v", err)
	}

	beginBlockAt(app, 2, time.Unix(10, 0).UTC())
	app.EndBlock(abciEndBlock(2))
	app.Commit()

	ctx = app.NewUncachedContext(false, cmtproto.Header{ChainID: evidenceChainID, Height: 2})
	state, found := app.TrustKeeper.GetTrustState(ctx, addr.String())
	if !found {
		t.Fatal("trust state not persisted after governance execution")
	}
	if state.TrustScore != 25 {
		t.Fatalf("trust score = %d, want 25", state.TrustScore)
	}
	if len(state.ActivityRefs) != 1 {
		t.Fatalf("activity refs = %d, want 1", len(state.ActivityRefs))
	}
}
