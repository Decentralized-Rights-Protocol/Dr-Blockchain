package keeper

import (
	"context"
	"encoding/json"

	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/decentralized-rights-protocol/drp/chain/x/poat/types"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// queryServer returns existing keeper records as opaque JSON without
// migrating state.
type queryServer struct {
	types.UnimplementedQueryServer
	keeper Keeper
}

var _ types.QueryServer = (*queryServer)(nil)

func NewQueryServer(k Keeper) types.QueryServer { return &queryServer{keeper: k} }

// Params returns the persisted module parameters. Chains initialized before
// params persistence see the defaults.
func (s queryServer) Params(ctx context.Context, _ *types.QueryParamsRequest) (*types.QueryParamsResponse, error) {
	data, err := json.Marshal(s.keeper.GetParams(sdk.UnwrapSDKContext(ctx)))
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to encode params JSON")
	}
	return &types.QueryParamsResponse{ParamsJson: data}, nil
}

func (s queryServer) ActivityProof(ctx context.Context, req *types.QueryActivityProofRequest) (*types.QueryActivityProofResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request must not be nil")
	}
	if req.ProofId == "" {
		return nil, status.Error(codes.InvalidArgument, "proof_id must not be empty")
	}
	record, found := s.keeper.GetActivityProof(sdk.UnwrapSDKContext(ctx), req.ProofId)
	if !found {
		return nil, status.Error(codes.NotFound, "poat record not found")
	}
	data, err := json.Marshal(record)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to encode record JSON")
	}
	return &types.QueryActivityProofResponse{RecordJson: data}, nil
}
