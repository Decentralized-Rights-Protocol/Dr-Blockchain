package keeper

import (
	"context"
	"encoding/json"

	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/decentralized-rights-protocol/drp/chain/x/rights/types"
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

// Proposals returns a page of rights proposals as a JSON array.
func (s queryServer) Proposals(ctx context.Context, req *types.QueryProposalsRequest) (*types.QueryProposalsResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request must not be nil")
	}
	records, pageResp, err := s.keeper.ListProposals(sdk.UnwrapSDKContext(ctx), req.Pagination)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	if records == nil {
		records = []types.RightsProposal{}
	}
	data, err := json.Marshal(records)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to encode records JSON")
	}
	return &types.QueryProposalsResponse{RecordsJson: data, Pagination: pageResp}, nil
}

func (s queryServer) Proposal(ctx context.Context, req *types.QueryProposalRequest) (*types.QueryProposalResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request must not be nil")
	}
	if req.ProposalId == 0 {
		return nil, status.Error(codes.InvalidArgument, "proposal_id must not be zero")
	}
	record, found := s.keeper.GetProposal(sdk.UnwrapSDKContext(ctx), req.ProposalId)
	if !found {
		return nil, status.Error(codes.NotFound, "rights record not found")
	}
	data, err := json.Marshal(record)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to encode record JSON")
	}
	return &types.QueryProposalResponse{RecordJson: data}, nil
}
