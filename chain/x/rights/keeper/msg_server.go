package keeper

import (
	"context"
	"strconv"
	"time"

	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"

	"github.com/decentralized-rights-protocol/drp/chain/x/rights/types"
)

type msgServer struct {
	keeper Keeper
}

// NewMsgServerImpl returns the transaction service backed by the rights keeper.
func NewMsgServerImpl(k Keeper) types.MsgServer {
	return &msgServer{keeper: k}
}

var _ types.MsgServer = (*msgServer)(nil)

// SubmitRightsProposal implements Msg/SubmitRightsProposal.
//
// State transition:
//  1. ValidateBasic (address, title, description, category, optional
//     evidence CID, impact statement).
//  2. Auto-incremented proposal ID from the persisted counter.
//  3. Registration: the proposal enters the deposit/registration state with
//     a submission window derived from the governance parameter. Lifecycle
//     progression (voting, tally, execution) remains the responsibility of
//     the standard x/gov module; this record carries the rights context.
func (s *msgServer) SubmitRightsProposal(goCtx context.Context, msg *types.MsgSubmitRightsProposal) (*types.MsgSubmitRightsProposalResponse, error) {
	if msg == nil {
		return nil, sdkerrors.ErrInvalidRequest.Wrap("nil message")
	}
	if err := msg.ValidateBasic(); err != nil {
		return nil, err
	}

	ctx := sdk.UnwrapSDKContext(goCtx)
	params := s.keeper.GetParams(ctx)

	proposalID := s.keeper.NextProposalID(ctx)
	now := ctx.BlockTime().UTC()
	proposal := types.RightsProposal{
		ID:              proposalID,
		Proposer:        msg.Proposer,
		Title:           msg.Title,
		Description:     msg.Description,
		RightsCategory:  types.RightsCategory(msg.RightsCategory),
		EvidenceCID:     msg.EvidenceCID,
		ImpactStatement: msg.ImpactStatement,
		Status:          types.RightsProposalStatusDeposit,
		SubmittedAt:     now,
		VotingEndTime:   now.Add(time.Duration(params.VotingPeriodSeconds) * time.Second),
	}
	s.keeper.SetProposal(ctx, proposal)
	s.keeper.SetNextProposalID(ctx, proposalID+1)

	ctx.EventManager().EmitEvent(sdk.NewEvent(
		"rights_proposal_submitted",
		sdk.NewAttribute("proposal_id", strconv.FormatUint(proposalID, 10)),
		sdk.NewAttribute("proposer", msg.Proposer),
		sdk.NewAttribute("rights_category", string(msg.RightsCategory)),
		sdk.NewAttribute("status", "deposit"),
	))
	return &types.MsgSubmitRightsProposalResponse{}, nil
}
