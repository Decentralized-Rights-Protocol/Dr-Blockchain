package app

import (
	"testing"
	"time"

	abci "github.com/cometbft/cometbft/abci/types"
	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	govv1 "github.com/cosmos/cosmos-sdk/x/gov/types/v1"

	poattypes "github.com/decentralized-rights-protocol/drp/chain/x/poat/types"
)

func abciEndBlock(height int64) abci.RequestEndBlock {
	return abci.RequestEndBlock{Height: height}
}

func poatSubmitMsg(t *testing.T, submitter, cid string) sdk.Msg {
	t.Helper()
	msg := poattypes.NewMsgSubmitActivityProof(submitter, cid, "education",
		"b37f2d4fc68b519925916eb219e6d6646614e5f0ba180e72fbbc260f74fc77fd")
	if err := msg.ValidateBasic(); err != nil {
		t.Fatal(err)
	}
	return msg
}

// TestPoATTxLifecycle delivers a fully signed activity-proof submission
// through the real application, rejects duplicates, and revokes through a
// governance proposal executed by the governance module account.
func TestPoATTxLifecycle(t *testing.T) {
	app, addr, priv, enc, bondDenom := setupEvidenceApp(t)

	beginBlockAt(app, 1, time.Unix(2, 0).UTC())
	res := signAndDeliver(t, app, enc, []sdk.Msg{poatSubmitMsg(t, addr.String(), evidenceTestCID)}, priv, addr)
	requireTxSuccess(t, res, "poat submit transaction")

	proofID := poattypes.BuildProofID(addr.String(), evidenceTestCID,
		"b37f2d4fc68b519925916eb219e6d6646614e5f0ba180e72fbbc260f74fc77fd")

	res = signAndDeliver(t, app, enc, []sdk.Msg{poatSubmitMsg(t, addr.String(), evidenceTestCID)}, priv, addr)
	requireTxFailure(t, res, "duplicate poat submit transaction")

	ctx := app.NewContext(false, cmtproto.Header{ChainID: evidenceChainID, Height: 1})
	proof, found := app.PoATKeeper.GetActivityProof(ctx, proofID)
	if !found {
		t.Fatal("activity proof not found after DeliverTx")
	}
	if proof.Status != poattypes.ProofStatusPending || proof.Submitter != addr.String() {
		t.Fatalf("unexpected proof: %+v", proof)
	}
	if len(app.PoATKeeper.GetProofsBySubmitter(ctx, addr.String())) != 1 {
		t.Fatal("submitter index was not populated")
	}
	app.EndBlock(abciEndBlock(1))
	app.Commit()

	govModAddr := app.PoATKeeper.GetAuthority()
	revokeMsg := poattypes.NewMsgRevokeActivityProof(govModAddr, proofID, "governance dispute decision")

	ctx = app.NewUncachedContext(false, cmtproto.Header{ChainID: evidenceChainID, Height: 1})
	proposal, err := app.GovKeeper.SubmitProposal(ctx, []sdk.Msg{revokeMsg}, "", "Revoke activity proof", "Revoke the disputed activity proof", addr)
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
	proof, found = app.PoATKeeper.GetActivityProof(ctx, proofID)
	if !found {
		t.Fatal("activity proof not found after governance execution")
	}
	if proof.Status != poattypes.ProofStatusRevoked {
		t.Fatalf("governance revocation did not execute: status=%v", proof.Status)
	}
}

// TestPoATSubmitterRevocation checks the submitter revocation path through a
// signed transaction and the persisted revocation reason.
func TestPoATSubmitterRevocation(t *testing.T) {
	app, addr, priv, enc, _ := setupEvidenceApp(t)

	beginBlockAt(app, 1, time.Unix(2, 0).UTC())
	res := signAndDeliver(t, app, enc, []sdk.Msg{poatSubmitMsg(t, addr.String(), evidenceTestCID2)}, priv, addr)
	requireTxSuccess(t, res, "poat submit transaction")
	app.EndBlock(abciEndBlock(1))
	app.Commit()

	proofID := poattypes.BuildProofID(addr.String(), evidenceTestCID2,
		"b37f2d4fc68b519925916eb219e6d6646614e5f0ba180e72fbbc260f74fc77fd")
	revoke := poattypes.NewMsgRevokeActivityProof(addr.String(), proofID, "withdrawn by submitter")

	beginBlockAt(app, 2, time.Unix(3, 0).UTC())
	res = signAndDeliver(t, app, enc, []sdk.Msg{revoke}, priv, addr)
	requireTxSuccess(t, res, "poat revocation transaction")
	app.EndBlock(abciEndBlock(2))
	app.Commit()

	ctx := app.NewUncachedContext(false, cmtproto.Header{ChainID: evidenceChainID, Height: 2})
	proof, _ := app.PoATKeeper.GetActivityProof(ctx, proofID)
	if proof.Status != poattypes.ProofStatusRevoked || proof.RevocationReason != "withdrawn by submitter" {
		t.Fatalf("unexpected proof after revocation: %+v", proof)
	}
}
