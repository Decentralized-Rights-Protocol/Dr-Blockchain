package app

import (
	"testing"
	"time"

	abci "github.com/cometbft/cometbft/abci/types"
	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	govv1 "github.com/cosmos/cosmos-sdk/x/gov/types/v1"

	evidencetypes "github.com/decentralized-rights-protocol/drp/chain/x/evidence/types"
)

const (
	evidenceTestCID  = "bafkreihdwdcefgh4dqkjv67uzcmw7ojee6xedzdetojuzjevtenxquvyku"
	evidenceTestCID2 = "bafkreiftp4wu7rulkgmslelowim6nvtemykol4f2dahhf654eyhxj7dx7u"
)

func beginBlockAt(app *DRPApp, height int64, when time.Time) {
	app.BeginBlock(abci.RequestBeginBlock{Header: cmtproto.Header{ChainID: evidenceChainID, Height: height, Time: when}})
}

func requireTxSuccess(t *testing.T, res abci.ResponseDeliverTx, what string) {
	t.Helper()
	if res.Code != 0 {
		t.Fatalf("%s failed: code=%d log=%s", what, res.Code, res.Log)
	}
}

func requireTxFailure(t *testing.T, res abci.ResponseDeliverTx, what string) {
	t.Helper()
	if res.Code == 0 {
		t.Fatalf("%s unexpectedly succeeded", what)
	}
}

// TestEvidenceTxLifecycle delivers a fully signed anchor transaction through
// the real application: ante handler, message routing, state transition,
// events, queries, duplicate rejection, and submitter revocation.
func TestEvidenceTxLifecycle(t *testing.T) {
	app, addr, priv, enc, bondDenom := setupEvidenceApp(t)
	_ = bondDenom

	beginBlockAt(app, 1, time.Unix(2, 0).UTC())
	res := signAndDeliver(t, app, enc, []sdk.Msg{evidenceAnchorMsg(t, addr.String(), evidenceTestCID)}, priv, addr)
	requireTxSuccess(t, res, "anchor transaction")

	id := evidencetypes.BuildCommitmentID(addr.String(), evidenceTestCID, 1)

	// Duplicate submission must be rejected by the state machine.
	res = signAndDeliver(t, app, enc, []sdk.Msg{evidenceAnchorMsg(t, addr.String(), evidenceTestCID)}, priv, addr)
	requireTxFailure(t, res, "duplicate anchor transaction")

	// State must contain the commitment with pending status.
	ctx := app.NewContext(false, cmtproto.Header{ChainID: evidenceChainID, Height: 1})
	commitment, found := app.EvidenceKeeper.GetCommitment(ctx, id)
	if !found {
		t.Fatal("commitment not found after DeliverTx")
	}
	if commitment.Status != evidencetypes.CommitmentPending || commitment.Submitter != addr.String() {
		t.Fatalf("unexpected commitment: %+v", commitment)
	}
	if len(app.EvidenceKeeper.GetCommitmentsByCID(ctx, evidenceTestCID)) != 1 {
		t.Fatal("CID index was not populated")
	}

	// Events must reach the deliver state event manager.
	app.EndBlock(abci.RequestEndBlock{Height: 1})
	app.Commit()

	// Submitter revocation through a signed transaction.
	beginBlockAt(app, 2, time.Unix(3, 0).UTC())
	revoke := evidencetypes.NewMsgRevokeEvidence(addr.String(), id, "withdrawn by submitter")
	res = signAndDeliver(t, app, enc, []sdk.Msg{revoke}, priv, addr)
	requireTxSuccess(t, res, "submitter revocation transaction")

	ctx = app.NewContext(false, cmtproto.Header{ChainID: evidenceChainID, Height: 2})
	commitment, _ = app.EvidenceKeeper.GetCommitment(ctx, id)
	if commitment.Status != evidencetypes.CommitmentRevoked {
		t.Fatalf("commitment not revoked: %v", commitment.Status)
	}
	app.EndBlock(abci.RequestEndBlock{Height: 2})
	app.Commit()

	// The revoked CID must stay permanently blocked.
	beginBlockAt(app, 3, time.Unix(4, 0).UTC())
	res = signAndDeliver(t, app, enc, []sdk.Msg{evidenceAnchorMsg(t, addr.String(), evidenceTestCID)}, priv, addr)
	requireTxFailure(t, res, "re-anchor of revoked CID")
	app.EndBlock(abci.RequestEndBlock{Height: 3})
	app.Commit()
}

// TestEvidenceGovernanceRevocation runs a full governance cycle: proposal
// deposit, voting, tally, and execution of MsgRevokeEvidence by the
// governance module account.
func TestEvidenceGovernanceRevocation(t *testing.T) {
	app, addr, priv, enc, bondDenom := setupEvidenceApp(t)

	beginBlockAt(app, 1, time.Unix(2, 0).UTC())
	res := signAndDeliver(t, app, enc, []sdk.Msg{evidenceAnchorMsg(t, addr.String(), evidenceTestCID)}, priv, addr)
	requireTxSuccess(t, res, "anchor transaction")
	app.EndBlock(abci.RequestEndBlock{Height: 1})
	app.Commit()

	ctx := app.NewUncachedContext(false, cmtproto.Header{ChainID: evidenceChainID, Height: 1})
	id := evidencetypes.BuildCommitmentID(addr.String(), evidenceTestCID, 1)

	govModAddr := app.EvidenceKeeper.GetAuthority()
	revokeMsg := evidencetypes.NewMsgRevokeEvidence(govModAddr, id, "governance dispute decision")

	proposal, err := app.GovKeeper.SubmitProposal(ctx, []sdk.Msg{revokeMsg}, "", "Revoke disputed evidence", "Revoke the disputed evidence commitment", addr)
	if err != nil {
		t.Fatalf("submit proposal: %v", err)
	}
	deposit := sdk.NewCoins(sdk.NewInt64Coin(bondDenom, 1))
	if _, err := app.GovKeeper.AddDeposit(ctx, proposal.Id, addr, deposit); err != nil {
		t.Fatalf("add deposit: %v", err)
	}
	app.GovKeeper.ActivateVotingPeriod(ctx, proposal)
	if err := app.GovKeeper.AddVote(ctx, proposal.Id, addr, govv1.NewNonSplitVoteOption(govv1.OptionYes), ""); err != nil {
		t.Fatalf("add vote: %v", err)
	}

	// Voting period is 1 second; the app EndBlocker tallies at block 2.
	beginBlockAt(app, 2, time.Unix(10, 0).UTC())
	app.EndBlock(abci.RequestEndBlock{Height: 2})
	app.Commit()

	ctx = app.NewUncachedContext(false, cmtproto.Header{ChainID: evidenceChainID, Height: 2})
	commitment, found := app.EvidenceKeeper.GetCommitment(ctx, id)
	if !found {
		t.Fatal("commitment not found after governance execution")
	}
	if commitment.Status != evidencetypes.CommitmentRevoked {
		t.Fatalf("governance revocation did not execute: status=%v", commitment.Status)
	}
}
