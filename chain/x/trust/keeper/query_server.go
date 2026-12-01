package keeper

import (
	"context"
	"encoding/json"

	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/decentralized-rights-protocol/drp/chain/x/trust/types"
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

// TrustStates returns a page of trust states as a JSON array.
func (s queryServer) TrustStates(ctx context.Context, req *types.QueryTrustStatesRequest) (*types.QueryTrustStatesResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request must not be nil")
	}
	records, pageResp, err := s.keeper.ListTrustStates(sdk.UnwrapSDKContext(ctx), req.Pagination)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	if records == nil {
		records = []types.TrustState{}
	}
	data, err := json.Marshal(records)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to encode records JSON")
	}
	return &types.QueryTrustStatesResponse{RecordsJson: data, Pagination: pageResp}, nil
}

func (s queryServer) TrustState(ctx context.Context, req *types.QueryTrustStateRequest) (*types.QueryTrustStateResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request must not be nil")
	}
	if req.Address == "" {
		return nil, status.Error(codes.InvalidArgument, "address must not be empty")
	}
	record, found := s.keeper.GetTrustState(sdk.UnwrapSDKContext(ctx), req.Address)
	if !found {
		return nil, status.Error(codes.NotFound, "trust record not found")
	}
	data, err := json.Marshal(record)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to encode record JSON")
	}
	return &types.QueryTrustStateResponse{RecordJson: data}, nil
}
