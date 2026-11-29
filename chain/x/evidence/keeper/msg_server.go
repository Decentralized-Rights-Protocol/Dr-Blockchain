package keeper

import (
	"context"

	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"

	"github.com/decentralized-rights-protocol/drp/chain/x/evidence/types"
)

type msgServer struct {
	keeper Keeper
}

// NewMsgServerImpl returns the transaction service backed by the evidence keeper.
func NewMsgServerImpl(k Keeper) types.MsgServer {
	return &msgServer{keeper: k}
}

var _ types.MsgServer = (*msgServer)(nil)

// AnchorEvidence implements Msg/AnchorEvidence.
//
// State transition:
//  1. ValidateBasic (address, CIDv1, SHA-256 hex hashes, evidence type).
//  2. Duplicate prevention by CID (content-addressed uniqueness).
//  3. Per-block commitment limit check (governance parameter).
//  4. Deterministic ID = sha256(submitter ‖ cid ‖ block height).
//  5. Persist commitment (status: pending) with subject and CID indexes.
func (s *msgServer) AnchorEvidence(goCtx context.Context, msg *types.MsgAnchorEvidence) (*types.MsgAnchorEvidenceResponse, error) {
	if msg == nil {
		return nil, sdkerrors.ErrInvalidRequest.Wrap("nil message")
	}
	if err := msg.ValidateBasic(); err != nil {
		return nil, err
	}

	ctx := sdk.UnwrapSDKContext(goCtx)
	params := s.keeper.GetParams(ctx)
	if !types.IsEvidenceTypeAllowed(params, msg.EvidenceType) {
		return nil, types.ErrInvalidEvidenceType.Wrapf("evidence_type %q is not in the allowed set", msg.EvidenceType)
	}

	if s.keeper.HasCommitmentByCID(ctx, msg.CID) {
		return nil, types.ErrDuplicateCID.Wrapf("CID %s is already anchored", msg.CID)
	}

	if count := s.keeper.CountCommitmentsInBlock(ctx); count > params.MaxCommitmentsPerBlock {
		return nil, types.ErrBlockLimitExceeded.Wrapf("block commitment limit is %d", params.MaxCommitmentsPerBlock)
	}

	id := types.BuildCommitmentID(msg.Submitter, msg.CID, ctx.BlockHeight())
	if s.keeper.HasCommitment(ctx, id) {
		return nil, types.ErrDuplicateCommitmentID
	}

	commitment := types.EvidenceCommitment{
		ID:           id,
		Submitter:    msg.Submitter,
		CID:          msg.CID,
		ContentHash:  msg.ContentHash,
		MetadataHash: msg.MetadataHash,
		EvidenceType: msg.EvidenceType,
		Status:       types.CommitmentPending,
		SubmittedAt:  ctx.BlockTime().UTC(),
	}
	s.keeper.AnchorCommitment(ctx, commitment)

	ctx.EventManager().EmitEvent(sdk.NewEvent(
		types.EventTypeCommitmentAnchored,
		sdk.NewAttribute(types.AttributeKeyCommitmentID, id),
		sdk.NewAttribute(types.AttributeKeySubmitter, msg.Submitter),
		sdk.NewAttribute(types.AttributeKeyCID, msg.CID),
		sdk.NewAttribute(types.AttributeKeyEvidenceType, msg.EvidenceType),
		sdk.NewAttribute(types.AttributeKeyStatus, "pending"),
	))
	return &types.MsgAnchorEvidenceResponse{}, nil
}

// RevokeEvidence implements Msg/RevokeEvidence.
//
// Authorization: only the original submitter or the governance module
// account may revoke. Governance revocation happens through a standard
// governance proposal whose final message carries Authority = gov module
// address; the gov module executes it with that account as signer.
func (s *msgServer) RevokeEvidence(goCtx context.Context, msg *types.MsgRevokeEvidence) (*types.MsgRevokeEvidenceResponse, error) {
	if msg == nil {
		return nil, sdkerrors.ErrInvalidRequest.Wrap("nil message")
	}
	if err := msg.ValidateBasic(); err != nil {
		return nil, err
	}

	ctx := sdk.UnwrapSDKContext(goCtx)
	commitment, found := s.keeper.GetCommitment(ctx, msg.CommitmentID)
	if !found {
		return nil, types.ErrCommitmentNotFound
	}
	if msg.Authority != commitment.Submitter && msg.Authority != s.keeper.GetAuthority() {
		return nil, types.ErrUnauthorizedRevoke
	}
	if commitment.Status == types.CommitmentRevoked {
		return nil, types.ErrAlreadyRevoked
	}

	commitment.Status = types.CommitmentRevoked
	s.keeper.AnchorCommitment(ctx, commitment)

	ctx.EventManager().EmitEvent(sdk.NewEvent(
		types.EventTypeCommitmentRevoked,
		sdk.NewAttribute(types.AttributeKeyCommitmentID, commitment.ID),
		sdk.NewAttribute(types.AttributeKeyAuthority, msg.Authority),
		sdk.NewAttribute(types.AttributeKeyReason, msg.Reason),
		sdk.NewAttribute(types.AttributeKeyStatus, "revoked"),
	))
	return &types.MsgRevokeEvidenceResponse{}, nil
}
