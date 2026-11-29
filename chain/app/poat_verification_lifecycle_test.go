package app

import (
	"testing"
	"time"

	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	govv1 "github.com/cosmos/cosmos-sdk/x/gov/types/v1"

	poattypes "github.com/decentralized-rights-protocol/drp/chain/x/poat/types"
)

// TestPoATVerificationLifecycle submits a signed activity proof, then accepts
// it through the governance proposal cycle, and finally revokes the accepted
// proof as its submitter, proving the full proof status machine end-to-end.
func TestPoATVerificationLifecycle(t *testing.T) {
	app, addr, priv, enc, bondDenom := setupEvidenceApp(t)
	govModAddr := app.PoATKeeper.GetAuthority()

	beginBlockAt(app, 1, time.Unix(2, 0).UTC())

	submitMsg := poattypes.NewMsgSubmitActivityProof(addr.String(), evidenceTestCID, "education", evidenceTestCID2)
	submitMsg.MetadataHash = poattypes.BuildProofID(addr.String(), evidenceTestCID, "seed")[:64]
	if err := submitMsg.ValidateBasic(); err != nil {
		t.Fatal(err)
	}
	res := signAndDeliver(t, app, enc, []sdk.Msg{submitMsg}, priv, addr)
	requireTxSuccess(t, res, "proof submission")
	app.EndBlock(abciEndBlock(1))
	app.Commit()

	proofID := poattypes.BuildProofID(addr.String(), evidenceTestCID, submitMsg.MetadataHash)
	ctx := app.NewUncachedContext(false, cmtproto.Header{ChainID: evidenceChainID, Height: 1})
	if proof, found := app.PoATKeeper.GetActivityProof(ctx, proofID); !found || proof.Status != poattypes.ProofStatusPending {
		t.Fatalf("expected pending proof, got %+v found=%v", proof, found)
	}

	beginBlockAt(app, 2, time.Unix(9, 0).UTC())
	nonGovernance := poattypes.NewMsgVerifyActivityProof(addr.String(), proofID, true, "self acceptance")
	res = signAndDeliver(t, app, enc, []sdk.Msg{nonGovernance}, priv, addr)
	requireTxFailure(t, res, "non-governance verification")
	app.EndBlock(abciEndBlock(2))
	app.Commit()

	ctx = app.NewUncachedContext(false, cmtproto.Header{ChainID: evidenceChainID, Height: 2})
	verifyMsg := poattypes.NewMsgVerifyActivityProof(govModAddr, proofID, true, "contribution confirmed")
	if err := verifyMsg.ValidateBasic(); err != nil {
		t.Fatal(err)
	}
	proposal, err := app.GovKeeper.SubmitProposal(ctx, []sdk.Msg{verifyMsg}, "", "Verify activity proof", "Accept the submitted activity proof", addr)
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

	beginBlockAt(app, 3, time.Unix(10, 0).UTC())
	app.EndBlock(abciEndBlock(3))
	app.Commit()

	ctx = app.NewUncachedContext(false, cmtproto.Header{ChainID: evidenceChainID, Height: 3})
	proof, found := app.PoATKeeper.GetActivityProof(ctx, proofID)
	if !found || proof.Status != poattypes.ProofStatusAccepted {
		t.Fatalf("expected accepted proof after governance execution, got %+v found=%v", proof, found)
	}

	beginBlockAt(app, 4, time.Unix(11, 0).UTC())
	revokeMsg := poattypes.NewMsgRevokeActivityProof(addr.String(), proofID, "evidence withdrawn")
	res = signAndDeliver(t, app, enc, []sdk.Msg{revokeMsg}, priv, addr)
	requireTxSuccess(t, res, "submitter revocation of accepted proof")
	app.EndBlock(abciEndBlock(4))
	app.Commit()

	ctx = app.NewUncachedContext(false, cmtproto.Header{ChainID: evidenceChainID, Height: 4})
	proof, _ = app.PoATKeeper.GetActivityProof(ctx, proofID)
	if proof.Status != poattypes.ProofStatusRevoked {
		t.Fatalf("expected revoked proof, got %+v", proof)
	}
}
