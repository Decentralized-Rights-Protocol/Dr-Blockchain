package keeper

import (
	"strings"
	"testing"

	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/decentralized-rights-protocol/drp/chain/x/poat/types"
)

func TestSubmitActivityProofSuccess(t *testing.T) {
	ctx, k := newTestContext(t, 1)
	server := NewMsgServerImpl(k)

	msg := types.NewMsgSubmitActivityProof(validAddr, validCID, "education", validHash)
	if _, err := server.SubmitActivityProof(sdk.WrapSDKContext(ctx), msg); err != nil {
		t.Fatalf("submit: %v", err)
	}

	proofID := types.BuildProofID(validAddr, validCID, validHash)
	proof, found := k.GetActivityProof(ctx, proofID)
	if !found {
		t.Fatal("proof not persisted")
	}
	if proof.Status != types.ProofStatusPending || proof.Submitter != validAddr {
		t.Fatalf("unexpected proof: %+v", proof)
	}
	if len(k.GetProofsBySubmitter(ctx, validAddr)) != 1 {
		t.Fatal("submitter index missing")
	}
	events := ctx.EventManager().Events()
	emitted := false
	for _, e := range events {
		if e.Type == "poat_activity_proof_submitted" {
			emitted = true
		}
	}
	if !emitted {
		t.Fatal("submission event not emitted")
	}
}

func TestSubmitActivityProofDuplicate(t *testing.T) {
	ctx, k := newTestContext(t, 1)
	server := NewMsgServerImpl(k)

	msg := types.NewMsgSubmitActivityProof(validAddr, validCID, "education", validHash)
	if _, err := server.SubmitActivityProof(sdk.WrapSDKContext(ctx), msg); err != nil {
		t.Fatalf("first submit: %v", err)
	}
	if _, err := server.SubmitActivityProof(sdk.WrapSDKContext(ctx), msg); err == nil {
		t.Fatal("duplicate submission accepted")
	}
}

func TestSubmitActivityProofTypeRestriction(t *testing.T) {
	ctx, k := newTestContext(t, 1)
	server := NewMsgServerImpl(k)

	params := k.GetParams(ctx)
	params.AllowedProofTypes = []string{"education"}
	if err := k.SetParams(ctx, params); err != nil {
		t.Fatal(err)
	}

	blocked := types.NewMsgSubmitActivityProof(validAddr, validCID, "community", validHash)
	if _, err := server.SubmitActivityProof(sdk.WrapSDKContext(ctx), blocked); err == nil {
		t.Fatal("non-allowed proof type accepted")
	}

	allowed := types.NewMsgSubmitActivityProof(validAddr, validCID, "education", validHash)
	if _, err := server.SubmitActivityProof(sdk.WrapSDKContext(ctx), allowed); err != nil {
		t.Fatalf("allowed proof type rejected: %v", err)
	}
}

func TestSubmitActivityProofBlockLimit(t *testing.T) {
	ctx, k := newTestContext(t, 1)
	server := NewMsgServerImpl(k)

	params := k.GetParams(ctx)
	params.MaxProofsPerBlock = 1
	if err := k.SetParams(ctx, params); err != nil {
		t.Fatal(err)
	}

	first := types.NewMsgSubmitActivityProof(validAddr, validCID, "education", validHash)
	if _, err := server.SubmitActivityProof(sdk.WrapSDKContext(ctx), first); err != nil {
		t.Fatalf("first submit: %v", err)
	}
	second := types.NewMsgSubmitActivityProof(secondAddr, validCID, "education", validHash)
	if _, err := server.SubmitActivityProof(sdk.WrapSDKContext(ctx), second); err == nil {
		t.Fatal("block limit not enforced")
	} else if !strings.Contains(err.Error(), "block proof limit") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestRevokeActivityProofAuthorization(t *testing.T) {
	ctx, k := newTestContext(t, 1)
	server := NewMsgServerImpl(k)

	msg := types.NewMsgSubmitActivityProof(validAddr, validCID, "education", validHash)
	if _, err := server.SubmitActivityProof(sdk.WrapSDKContext(ctx), msg); err != nil {
		t.Fatalf("submit: %v", err)
	}
	proofID := types.BuildProofID(validAddr, validCID, validHash)

	stranger := types.NewMsgRevokeActivityProof(secondAddr, proofID, "not mine")
	if _, err := server.RevokeActivityProof(sdk.WrapSDKContext(ctx), stranger); err == nil {
		t.Fatal("stranger revocation accepted")
	} else if !strings.Contains(err.Error(), "not authorised") {
		t.Fatalf("unexpected error: %v", err)
	}

	notFound := types.NewMsgRevokeActivityProof(validAddr, strings.Repeat("a", 64), "missing proof")
	if _, err := server.RevokeActivityProof(sdk.WrapSDKContext(ctx), notFound); err == nil {
		t.Fatal("revocation of unknown proof accepted")
	}

	bySubmitter := types.NewMsgRevokeActivityProof(validAddr, proofID, "withdrawn")
	if _, err := server.RevokeActivityProof(sdk.WrapSDKContext(ctx), bySubmitter); err != nil {
		t.Fatalf("submitter revocation: %v", err)
	}
	proof, _ := k.GetActivityProof(ctx, proofID)
	if proof.Status != types.ProofStatusRevoked {
		t.Fatalf("proof not revoked: %v", proof.Status)
	}

	if _, err := server.RevokeActivityProof(sdk.WrapSDKContext(ctx), bySubmitter); err == nil {
		t.Fatal("double revocation accepted")
	}
}

func TestRevokeActivityProofByGovernance(t *testing.T) {
	ctx, k := newTestContext(t, 1)
	server := NewMsgServerImpl(k)

	msg := types.NewMsgSubmitActivityProof(validAddr, validCID, "education", validHash)
	if _, err := server.SubmitActivityProof(sdk.WrapSDKContext(ctx), msg); err != nil {
		t.Fatalf("submit: %v", err)
	}
	proofID := types.BuildProofID(validAddr, validCID, validHash)

	govRevoke := types.NewMsgRevokeActivityProof(k.GetAuthority(), proofID, "governance dispute decision")
	if _, err := server.RevokeActivityProof(sdk.WrapSDKContext(ctx), govRevoke); err != nil {
		t.Fatalf("governance revocation: %v", err)
	}
	proof, _ := k.GetActivityProof(ctx, proofID)
	if proof.Status != types.ProofStatusRevoked {
		t.Fatalf("proof not revoked: %v", proof.Status)
	}
}

func TestQueryServerParamsAndRecord(t *testing.T) {
	ctx, k := newTestContext(t, 1)
	server := NewMsgServerImpl(k)

	msg := types.NewMsgSubmitActivityProof(validAddr, validCID, "education", validHash)
	if _, err := server.SubmitActivityProof(sdk.WrapSDKContext(ctx), msg); err != nil {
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

	proofID := types.BuildProofID(validAddr, validCID, validHash)
	recRes, err := queries.ActivityProof(sdk.WrapSDKContext(ctx), &types.QueryActivityProofRequest{ProofId: proofID})
	if err != nil {
		t.Fatalf("query proof: %v", err)
	}
	if len(recRes.RecordJson) == 0 {
		t.Fatal("record json empty")
	}

	if _, err := queries.ActivityProof(sdk.WrapSDKContext(ctx), &types.QueryActivityProofRequest{ProofId: strings.Repeat("f", 64)}); err == nil {
		t.Fatal("unknown proof query accepted")
	}
	if _, err := queries.ActivityProof(sdk.WrapSDKContext(ctx), &types.QueryActivityProofRequest{ProofId: ""}); err == nil {
		t.Fatal("empty id query accepted")
	}
}

func submitPendingProof(t *testing.T, ctx sdk.Context, server types.MsgServer) string {
	t.Helper()
	msg := types.NewMsgSubmitActivityProof(validAddr, validCID, "education", validHash)
	if _, err := server.SubmitActivityProof(sdk.WrapSDKContext(ctx), msg); err != nil {
		t.Fatalf("submit: %v", err)
	}
	return types.BuildProofID(validAddr, validCID, validHash)
}

func TestVerifyActivityProofByGovernance(t *testing.T) {
	ctx, k := newTestContext(t, 1)
	server := NewMsgServerImpl(k)
	proofID := submitPendingProof(t, ctx, server)

	accept := types.NewMsgVerifyActivityProof(govAuthority, proofID, true, "contribution confirmed")
	if _, err := server.VerifyActivityProof(sdk.WrapSDKContext(ctx), accept); err != nil {
		t.Fatalf("verify: %v", err)
	}
	proof, found := k.GetActivityProof(ctx, proofID)
	if !found || proof.Status != types.ProofStatusAccepted {
		t.Fatalf("expected accepted proof, got %+v", proof)
	}

	reject := types.NewMsgVerifyActivityProof(govAuthority, proofID, false, "second opinion")
	if _, err := server.VerifyActivityProof(sdk.WrapSDKContext(ctx), reject); err == nil {
		t.Fatal("re-verifying an accepted proof must fail")
	}
}

func TestVerifyActivityProofRejectPath(t *testing.T) {
	ctx, k := newTestContext(t, 1)
	server := NewMsgServerImpl(k)
	proofID := submitPendingProof(t, ctx, server)

	reject := types.NewMsgVerifyActivityProof(govAuthority, proofID, false, "metadata mismatch")
	if _, err := server.VerifyActivityProof(sdk.WrapSDKContext(ctx), reject); err != nil {
		t.Fatalf("verify: %v", err)
	}
	proof, _ := k.GetActivityProof(ctx, proofID)
	if proof.Status != types.ProofStatusRejected {
		t.Fatalf("expected rejected proof, got %+v", proof)
	}
}

func TestVerifyActivityProofAuthorization(t *testing.T) {
	ctx, k := newTestContext(t, 1)
	server := NewMsgServerImpl(k)
	proofID := submitPendingProof(t, ctx, server)

	stranger := types.NewMsgVerifyActivityProof(secondAddr, proofID, true, "self verification")
	if _, err := server.VerifyActivityProof(sdk.WrapSDKContext(ctx), stranger); err == nil {
		t.Fatal("unauthorized verifier must be rejected")
	}

	params := k.GetParams(ctx)
	params.AllowedVerifiers = []string{secondAddr}
	if err := k.SetParams(ctx, params); err != nil {
		t.Fatal(err)
	}
	if _, err := server.VerifyActivityProof(sdk.WrapSDKContext(ctx), stranger); err != nil {
		t.Fatalf("allow-listed verifier must be accepted: %v", err)
	}
}

func TestVerifyActivityProofNotFoundAndValidation(t *testing.T) {
	ctx, k := newTestContext(t, 1)
	server := NewMsgServerImpl(k)

	missing := types.NewMsgVerifyActivityProof(govAuthority, validHash, true, "no such proof")
	if _, err := server.VerifyActivityProof(sdk.WrapSDKContext(ctx), missing); err == nil {
		t.Fatal("verifying a missing proof must fail")
	}

	badReason := types.NewMsgVerifyActivityProof(govAuthority, validHash, true, "")
	if err := badReason.ValidateBasic(); err == nil {
		t.Fatal("empty reason must fail ValidateBasic")
	}
}
