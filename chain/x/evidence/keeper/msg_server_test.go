package keeper

import (
	"testing"

	"github.com/decentralized-rights-protocol/drp/chain/x/evidence/types"
)

func TestAnchorEvidenceHappyPath(t *testing.T) {
	ctx, k := newTestContext(t, 1)
	server := NewMsgServerImpl(k)

	if _, err := server.AnchorEvidence(ctx, anchorMsg(validAddr, validCID)); err != nil {
		t.Fatalf("anchor rejected: %v", err)
	}

	id := types.BuildCommitmentID(validAddr, validCID, ctx.BlockHeight())
	got, found := k.GetCommitment(ctx, id)
	if !found {
		t.Fatal("commitment not persisted")
	}
	if got.Status != types.CommitmentPending || got.Submitter != validAddr || got.CID != validCID {
		t.Fatalf("unexpected commitment: %+v", got)
	}
	if got.SubmittedAt.IsZero() {
		t.Fatal("submitted_at not set")
	}
	if len(k.GetCommitmentsBySubmitter(ctx, validAddr)) != 1 {
		t.Fatal("subject index missing record")
	}
	if len(k.GetCommitmentsByCID(ctx, validCID)) != 1 {
		t.Fatal("CID index missing record")
	}

	events := ctx.EventManager().Events()
	if len(events) != 1 || events[0].Type != types.EventTypeCommitmentAnchored {
		t.Fatalf("unexpected events: %v", events)
	}
}

func TestAnchorEvidenceDuplicatesRejected(t *testing.T) {
	ctx, k := newTestContext(t, 1)
	server := NewMsgServerImpl(k)

	if _, err := server.AnchorEvidence(ctx, anchorMsg(validAddr, validCID)); err != nil {
		t.Fatalf("first anchor rejected: %v", err)
	}
	if _, err := server.AnchorEvidence(ctx, anchorMsg(validAddr, validCID)); err == nil {
		t.Fatal("duplicate CID by same submitter accepted")
	}
	if _, err := server.AnchorEvidence(ctx, anchorMsg(secondAddr, validCID)); err == nil {
		t.Fatal("duplicate CID by other submitter accepted")
	}
	if len(k.GetAllCommitments(ctx)) != 1 {
		t.Fatalf("expected 1 commitment, got %d", len(k.GetAllCommitments(ctx)))
	}
}

func TestAnchorEvidencePerBlockLimit(t *testing.T) {
	ctx, k := newTestContext(t, 1)
	params := types.DefaultParams()
	params.MaxCommitmentsPerBlock = 1
	if err := k.SetParams(ctx, params); err != nil {
		t.Fatal(err)
	}
	server := NewMsgServerImpl(k)

	if _, err := server.AnchorEvidence(ctx, anchorMsg(validAddr, validCID)); err != nil {
		t.Fatalf("first anchor rejected: %v", err)
	}
	if _, err := server.AnchorEvidence(ctx, anchorMsg(secondAddr, validCID2)); err == nil {
		t.Fatal("second commitment in block accepted")
	}
	if _, err := server.AnchorEvidence(ctx, anchorMsg(secondAddr, validCID2)); err == nil {
		t.Fatal("retry within same block accepted")
	}
}

func TestAnchorEvidenceEvidenceTypeRestriction(t *testing.T) {
	ctx, k := newTestContext(t, 1)
	params := types.DefaultParams()
	params.AllowedEvidenceTypes = []string{"credential"}
	if err := k.SetParams(ctx, params); err != nil {
		t.Fatal(err)
	}
	server := NewMsgServerImpl(k)

	if _, err := server.AnchorEvidence(ctx, anchorMsg(validAddr, validCID)); err == nil {
		t.Fatal("disallowed evidence type accepted")
	}
}

func TestRevokeEvidenceAuthorization(t *testing.T) {
	ctx, k := newTestContext(t, 1)
	server := NewMsgServerImpl(k)
	if _, err := server.AnchorEvidence(ctx, anchorMsg(validAddr, validCID)); err != nil {
		t.Fatalf("anchor rejected: %v", err)
	}
	id := types.BuildCommitmentID(validAddr, validCID, ctx.BlockHeight())

	if _, err := server.RevokeEvidence(ctx, types.NewMsgRevokeEvidence(secondAddr, id, "reason")); err == nil {
		t.Fatal("unauthorized revoke accepted")
	}
	if _, err := server.RevokeEvidence(ctx, types.NewMsgRevokeEvidence(validAddr, id, "withdrawn")); err != nil {
		t.Fatalf("submitter revoke rejected: %v", err)
	}
	got, _ := k.GetCommitment(ctx, id)
	if got.Status != types.CommitmentRevoked {
		t.Fatalf("status not updated: %v", got.Status)
	}
	if _, err := server.RevokeEvidence(ctx, types.NewMsgRevokeEvidence(validAddr, id, "again")); err == nil {
		t.Fatal("double revoke accepted")
	}
	if _, err := server.RevokeEvidence(ctx, types.NewMsgRevokeEvidence(validAddr, "unknown", "x")); err == nil {
		t.Fatal("revoke of unknown commitment accepted")
	}
}

func TestRevokeEvidenceGovernanceAuthority(t *testing.T) {
	ctx, k := newTestContext(t, 1)
	server := NewMsgServerImpl(k)
	if _, err := server.AnchorEvidence(ctx, anchorMsg(validAddr, validCID)); err != nil {
		t.Fatalf("anchor rejected: %v", err)
	}
	id := types.BuildCommitmentID(validAddr, validCID, ctx.BlockHeight())

	if k.GetAuthority() != govAuthority {
		t.Fatalf("authority mismatch: %s", k.GetAuthority())
	}
	if _, err := server.RevokeEvidence(ctx, types.NewMsgRevokeEvidence(govAuthority, id, "governance decision")); err != nil {
		t.Fatalf("governance revoke rejected: %v", err)
	}
	got, _ := k.GetCommitment(ctx, id)
	if got.Status != types.CommitmentRevoked {
		t.Fatalf("status not updated: %v", got.Status)
	}
}

func TestRevokedCIDCannotBeReanchored(t *testing.T) {
	ctx, k := newTestContext(t, 1)
	server := NewMsgServerImpl(k)
	if _, err := server.AnchorEvidence(ctx, anchorMsg(validAddr, validCID)); err != nil {
		t.Fatal(err)
	}
	id := types.BuildCommitmentID(validAddr, validCID, ctx.BlockHeight())
	if _, err := server.RevokeEvidence(ctx, types.NewMsgRevokeEvidence(validAddr, id, "withdrawn")); err != nil {
		t.Fatal(err)
	}
	ctx = ctx.WithBlockHeight(2)
	if _, err := server.AnchorEvidence(ctx, anchorMsg(secondAddr, validCID)); err == nil {
		t.Fatal("revoked CID re-anchored")
	}
}

func TestParamsPersistenceAndDefaults(t *testing.T) {
	ctx, k := newTestContext(t, 1)

	defaults := k.GetParams(ctx)
	if defaults.MaxCommitmentsPerBlock != 50 {
		t.Fatalf("unexpected default limit: %d", defaults.MaxCommitmentsPerBlock)
	}

	params := types.DefaultParams()
	params.MaxCommitmentsPerBlock = 7
	if err := k.SetParams(ctx, params); err != nil {
		t.Fatal(err)
	}
	if got := k.GetParams(ctx); got.MaxCommitmentsPerBlock != 7 {
		t.Fatalf("params not persisted: %d", got.MaxCommitmentsPerBlock)
	}
	if err := k.SetParams(ctx, types.Params{}); err == nil {
		t.Fatal("zero block limit accepted")
	}
}

func TestGenesisRoundTrip(t *testing.T) {
	ctx, k := newTestContext(t, 1)
	if _, err := NewMsgServerImpl(k).AnchorEvidence(ctx, anchorMsg(validAddr, validCID)); err != nil {
		t.Fatal(err)
	}

	exported := k.ExportGenesis(ctx)
	if err := exported.Validate(); err != nil {
		t.Fatalf("exported genesis invalid: %v", err)
	}

	ctx2, k2 := newTestContext(t, 1)
	k2.InitGenesis(ctx2, *exported)
	if len(k2.GetAllCommitments(ctx2)) != 1 {
		t.Fatal("imported genesis missing commitment")
	}
	if k2.GetParams(ctx2).MaxCommitmentsPerBlock != exported.Params.MaxCommitmentsPerBlock {
		t.Fatal("params not round-tripped")
	}
}

func TestGenesisBackwardCompatibleEmptyParams(t *testing.T) {
	ctx, k := newTestContext(t, 1)
	k.InitGenesis(ctx, types.GenesisState{})
	if got := k.GetParams(ctx); got.MaxCommitmentsPerBlock != types.DefaultParams().MaxCommitmentsPerBlock {
		t.Fatalf("legacy genesis without params did not fall back to defaults: %d", got.MaxCommitmentsPerBlock)
	}
}

func TestNilMessagesRejected(t *testing.T) {
	ctx, k := newTestContext(t, 1)
	server := NewMsgServerImpl(k)
	if _, err := server.AnchorEvidence(ctx, nil); err == nil {
		t.Fatal("nil anchor accepted")
	}
	if _, err := server.RevokeEvidence(ctx, nil); err == nil {
		t.Fatal("nil revoke accepted")
	}
}
