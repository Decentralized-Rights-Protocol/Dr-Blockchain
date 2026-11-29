package types

import (
	"context"
	"reflect"
	"strings"
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	codectypes "github.com/cosmos/cosmos-sdk/codec/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/gogoproto/proto"
)

func TestMessageWireAndAnyRoundTrip(t *testing.T) {
	registry := codectypes.NewInterfaceRegistry()
	RegisterInterfaces(registry)
	messages := []sdk.Msg{&MsgAnchorEvidence{Submitter: "submitter", CID: "cid", ContentHash: "content_hash", MetadataHash: "metadata_hash", EvidenceType: "evidence_type"}, &MsgRevokeEvidence{Authority: "authority", CommitmentID: "commitment_id", Reason: "reason"}}
	for _, msg := range messages {
		t.Run(proto.MessageName(msg), func(t *testing.T) {
			if proto.MessageName(msg) == "" {
				t.Fatal("missing generated message name")
			}
			wire, err := proto.Marshal(msg)
			if err != nil {
				t.Fatal(err)
			}
			decoded := reflect.New(reflect.TypeOf(msg).Elem()).Interface().(sdk.Msg)
			if err := proto.Unmarshal(wire, decoded); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(msg, decoded) {
				t.Fatalf("wire roundtrip changed message: %v", decoded)
			}
			packed, err := codectypes.NewAnyWithValue(msg)
			if err != nil {
				t.Fatal(err)
			}
			// Clear the cached value so unpacking must use registered protobuf types.
			packed = &codectypes.Any{TypeUrl: packed.TypeUrl, Value: packed.Value}
			var unpacked sdk.Msg
			if err := registry.UnpackAny(packed, &unpacked); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(msg, unpacked) {
				t.Fatalf("Any roundtrip changed message: %v", unpacked)
			}
		})
	}
}

// Generated registration must expose both services; scaffold Params cannot
// report defaults as if they were persisted governance parameters.
func TestGeneratedServiceRegistration(t *testing.T) {
	server := grpc.NewServer()
	RegisterMsgServer(server, &UnimplementedMsgServer{})
	RegisterQueryServer(server, &UnimplementedQueryServer{})
	services := server.GetServiceInfo()
	for _, name := range []string{"drp.evidence.Msg", "drp.evidence.Query"} {
		if len(services[name].Methods) == 0 {
			t.Fatalf("service %s has no registered methods", name)
		}
	}
	query := &UnimplementedQueryServer{}
	if _, err := query.Params(context.Background(), &QueryParamsRequest{}); status.Code(err) != codes.Unimplemented {
		t.Fatalf("Params returned %v, want Unimplemented", err)
	}
}

func validMsgAnchor() *MsgAnchorEvidence {
	return &MsgAnchorEvidence{
		Submitter:    validSubmitter,
		CID:          validCID,
		ContentHash:  validHash,
		MetadataHash: validHash,
		EvidenceType: "activity",
	}
}

func TestMsgAnchorEvidenceValidateBasic(t *testing.T) {
	if err := validMsgAnchor().ValidateBasic(); err != nil {
		t.Fatalf("valid message rejected: %v", err)
	}
	bad := validMsgAnchor()
	bad.Submitter = "not-an-address"
	if err := bad.ValidateBasic(); err == nil {
		t.Fatal("invalid submitter accepted")
	}
	bad = validMsgAnchor()
	bad.CID = invalidCID
	if err := bad.ValidateBasic(); err != ErrInvalidCID {
		t.Fatalf("CIDv0 accepted: %v", err)
	}
	bad = validMsgAnchor()
	bad.ContentHash = shortHash
	if err := bad.ValidateBasic(); err == nil {
		t.Fatal("short content hash accepted")
	}
	bad = validMsgAnchor()
	bad.MetadataHash = ""
	if err := bad.ValidateBasic(); err != ErrEmptyMetadataHash {
		t.Fatalf("empty metadata hash accepted: %v", err)
	}
	bad = validMsgAnchor()
	bad.EvidenceType = "Not Valid"
	if err := bad.ValidateBasic(); err == nil {
		t.Fatal("malformed evidence type accepted")
	}
}

func TestMsgRevokeEvidenceValidateBasic(t *testing.T) {
	msg := NewMsgRevokeEvidence(validSubmitter, "commitment-id", "disputed")
	if err := msg.ValidateBasic(); err != nil {
		t.Fatalf("valid message rejected: %v", err)
	}
	if msg.Route() != RouterKey || msg.Type() != TypeMsgRevokeEvidence {
		t.Fatal("wrong route or type")
	}
	signers := msg.GetSigners()
	if len(signers) != 1 || signers[0].String() != validSubmitter {
		t.Fatalf("wrong signers: %v", signers)
	}
	bad := NewMsgRevokeEvidence("authority", "", "")
	if err := bad.ValidateBasic(); err == nil {
		t.Fatal("empty commitment id accepted")
	}
	bad = NewMsgRevokeEvidence(validSubmitter, "id", strings.Repeat("x", MaxReasonLength+1))
	if err := bad.ValidateBasic(); err == nil {
		t.Fatal("oversized reason accepted")
	}
}

func TestBuildCommitmentIDDeterministic(t *testing.T) {
	id1 := BuildCommitmentID(validSubmitter, validCID, 42)
	id2 := BuildCommitmentID(validSubmitter, validCID, 42)
	if id1 != id2 {
		t.Fatal("commitment ID is not deterministic")
	}
	if len(id1) != sha256HexLen {
		t.Fatalf("commitment ID length %d, want %d", len(id1), sha256HexLen)
	}
	if id1 == BuildCommitmentID(validSubmitter, validCID, 43) {
		t.Fatal("different heights produced the same ID")
	}
	if id1 == BuildCommitmentID(validSubmitter, validCID2, 42) {
		t.Fatal("different CIDs produced the same ID")
	}
	// Ambiguity resistance: (a|b) must never collide with a different split.
	if BuildCommitmentID("ab", "c", 0) == BuildCommitmentID("a", "bc", 0) {
		t.Fatal("length prefixes are not applied")
	}
}
