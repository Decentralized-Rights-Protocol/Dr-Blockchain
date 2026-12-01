package keeper

import (
	"context"
	"encoding/json"

	sdk "github.com/cosmos/cosmos-sdk/types"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/decentralized-rights-protocol/drp/chain/x/evidence/types"
)

// queryServer serves evidence module queries from the keeper store.
type queryServer struct {
	types.UnimplementedQueryServer
	keeper Keeper
}

var _ types.QueryServer = (*queryServer)(nil)

func NewQueryServer(k Keeper) types.QueryServer { return &queryServer{keeper: k} }

// Params returns the persisted module parameters as JSON.
func (s queryServer) Params(ctx context.Context, _ *types.QueryParamsRequest) (*types.QueryParamsResponse, error) {
	params := s.keeper.GetParams(sdk.UnwrapSDKContext(ctx))
	data, err := json.Marshal(params)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to encode params JSON")
	}
	return &types.QueryParamsResponse{ParamsJson: data}, nil
}

// Commitments returns a page of evidence commitments, optionally filtered by
// subject, as a JSON array.
func (s queryServer) Commitments(ctx context.Context, req *types.QueryCommitmentsRequest) (*types.QueryCommitmentsResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request must not be nil")
	}
	if req.Subject != "" {
		if _, err := sdk.AccAddressFromBech32(req.Subject); err != nil {
			return nil, status.Error(codes.InvalidArgument, "subject must be a valid bech32 address")
		}
	}
	records, pageResp, err := s.keeper.ListCommitments(sdk.UnwrapSDKContext(ctx), req.Subject, req.Pagination)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	if records == nil {
		records = []types.EvidenceCommitment{}
	}
	data, err := json.Marshal(records)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to encode records JSON")
	}
	return &types.QueryCommitmentsResponse{RecordsJson: data, Pagination: pageResp}, nil
}

// Commitment returns an existing commitment as JSON.
func (s queryServer) Commitment(ctx context.Context, req *types.QueryCommitmentRequest) (*types.QueryCommitmentResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request must not be nil")
	}
	if req.CommitmentId == "" {
		return nil, status.Error(codes.InvalidArgument, "commitment_id must not be empty")
	}
	record, found := s.keeper.GetCommitment(sdk.UnwrapSDKContext(ctx), req.CommitmentId)
	if !found {
		return nil, status.Error(codes.NotFound, "evidence record not found")
	}
	data, err := json.Marshal(record)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to encode record JSON")
	}
	return &types.QueryCommitmentResponse{RecordJson: data}, nil
}
