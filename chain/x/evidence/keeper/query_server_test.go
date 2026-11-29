package keeper

import (
	"encoding/json"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/decentralized-rights-protocol/drp/chain/x/evidence/types"
)

func TestQueryParams(t *testing.T) {
	ctx, k := newTestContext(t, 1)
	params := types.DefaultParams()
	params.MaxCommitmentsPerBlock = 11
	if err := k.SetParams(ctx, params); err != nil {
		t.Fatal(err)
	}

	res, err := NewQueryServer(k).Params(sdk.WrapSDKContext(ctx), &types.QueryParamsRequest{})
	if err != nil {
		t.Fatalf("params query failed: %v", err)
	}
	var got types.Params
	if err := json.Unmarshal(res.ParamsJson, &got); err != nil {
		t.Fatal(err)
	}
	if got.MaxCommitmentsPerBlock != 11 {
		t.Fatalf("unexpected params: %+v", got)
	}
}

func TestQueryCommitment(t *testing.T) {
	ctx, k := newTestContext(t, 1)
	if _, err := NewMsgServerImpl(k).AnchorEvidence(ctx, anchorMsg(validAddr, validCID)); err != nil {
		t.Fatal(err)
	}
	id := types.BuildCommitmentID(validAddr, validCID, ctx.BlockHeight())
	server := NewQueryServer(k)

	res, err := server.Commitment(sdk.WrapSDKContext(ctx), &types.QueryCommitmentRequest{CommitmentId: id})
	if err != nil {
		t.Fatalf("commitment query failed: %v", err)
	}
	var got types.EvidenceCommitment
	if err := json.Unmarshal(res.RecordJson, &got); err != nil {
		t.Fatal(err)
	}
	if got.ID != id || got.CID != validCID {
		t.Fatalf("unexpected record: %+v", got)
	}

	if _, err := server.Commitment(sdk.WrapSDKContext(ctx), &types.QueryCommitmentRequest{CommitmentId: "missing"}); status.Code(err) != codes.NotFound {
		t.Fatalf("missing commitment returned %v, want NotFound", err)
	}
	if _, err := server.Commitment(sdk.WrapSDKContext(ctx), &types.QueryCommitmentRequest{}); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("empty id returned %v, want InvalidArgument", err)
	}
}
