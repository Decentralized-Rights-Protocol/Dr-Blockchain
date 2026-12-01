package keeper

import (
	"context"
	"encoding/json"

	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/decentralized-rights-protocol/drp/chain/x/post/types"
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

// StatusRecords returns a page of status records, optionally filtered by
// subject, as a JSON array.
func (s queryServer) StatusRecords(ctx context.Context, req *types.QueryStatusRecordsRequest) (*types.QueryStatusRecordsResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request must not be nil")
	}
	if req.Subject != "" {
		if _, err := sdk.AccAddressFromBech32(req.Subject); err != nil {
			return nil, status.Error(codes.InvalidArgument, "subject must be a valid bech32 address")
		}
	}
	records, pageResp, err := s.keeper.ListStatusRecords(sdk.UnwrapSDKContext(ctx), req.Subject, req.Pagination)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	if records == nil {
		records = []types.StatusRecord{}
	}
	data, err := json.Marshal(records)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to encode records JSON")
	}
	return &types.QueryStatusRecordsResponse{RecordsJson: data, Pagination: pageResp}, nil
}

func (s queryServer) StatusRecord(ctx context.Context, req *types.QueryStatusRecordRequest) (*types.QueryStatusRecordResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request must not be nil")
	}
	if req.RecordId == "" {
		return nil, status.Error(codes.InvalidArgument, "record_id must not be empty")
	}
	record, found := s.keeper.GetStatusRecord(sdk.UnwrapSDKContext(ctx), req.RecordId)
	if !found {
		return nil, status.Error(codes.NotFound, "post record not found")
	}
	data, err := json.Marshal(record)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to encode record JSON")
	}
	return &types.QueryStatusRecordResponse{RecordJson: data}, nil
}
