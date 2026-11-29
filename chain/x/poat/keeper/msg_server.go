package keeper

import (
	"context"

	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"

	"github.com/decentralized-rights-protocol/drp/chain/x/poat/types"
)

type msgServer struct {
	keeper Keeper
}

// NewMsgServerImpl returns the transaction service backed by the PoAT keeper.
func NewMsgServerImpl(k Keeper) types.MsgServer {
	return &msgServer{keeper: k}
}

var _ types.MsgServer = (*msgServer)(nil)

// SubmitActivityProof implements Msg/SubmitActivityProof.
//
// State transition:
//  1. ValidateBasic (address, CIDv1, proof type, metadata hash).
//  2. Allowed-proof-type check against governance params.
//  3. Per-block submission limit check (governance parameter).
//  4. Deterministic, domain-separated proof ID with duplicate rejection.
//  5. Persist pending proof with submitter index.
func (s *msgServer) SubmitActivityProof(goCtx context.Context, msg *types.MsgSubmitActivityProof) (*types.MsgSubmitActivityProofResponse, error) {
	if msg == nil {
		return nil, sdkerrors.ErrInvalidRequest.Wrap("nil message")
	}
	if err := msg.ValidateBasic(); err != nil {
		return nil, err
	}

	ctx := sdk.UnwrapSDKContext(goCtx)
	params := s.keeper.GetParams(ctx)
	if !params.IsProofTypeAllowed(msg.ProofType) {
		return nil, types.ErrInvalidProofType.Wrapf("proof_type %q is not in the allowed set", msg.ProofType)
	}

	if count := s.keeper.CountProofsInBlock(ctx); count > params.MaxProofsPerBlock {
		return nil, types.ErrBlockLimitExceeded.Wrapf("block proof limit is %d", params.MaxProofsPerBlock)
	}

	proofID := types.BuildProofID(msg.Submitter, msg.CommitmentCID, msg.MetadataHash)
	if s.keeper.HasActivityProof(ctx, proofID) {
		return nil, types.ErrDuplicateProofID.Wrap("activity proof commitment has already been submitted")
	}

	now := ctx.BlockTime().UTC()
	proof := types.ActivityProof{
		ID:            proofID,
		Submitter:     msg.Submitter,
		CommitmentCID: msg.CommitmentCID,
		ProofType:     msg.ProofType,
		MetadataHash:  msg.MetadataHash,
		Status:        types.ProofStatusPending,
		SubmittedAt:   now,
		UpdatedAt:     now,
	}
	s.keeper.SetActivityProof(ctx, proof)
	ctx.EventManager().EmitEvent(sdk.NewEvent(
		"poat_activity_proof_submitted",
		sdk.NewAttribute("proof_id", proofID),
		sdk.NewAttribute("submitter", msg.Submitter),
		sdk.NewAttribute("proof_type", msg.ProofType),
		sdk.NewAttribute("status", "pending"),
	))
	return &types.MsgSubmitActivityProofResponse{}, nil
}

// RevokeActivityProof implements Msg/RevokeActivityProof.
//
// Authorization: only the original submitter or the governance module
// account may revoke. Governance revocation happens through a standard
// governance proposal whose final message carries Authority = gov module
// address; the gov module executes it with that account as signer.
func (s *msgServer) RevokeActivityProof(goCtx context.Context, msg *types.MsgRevokeActivityProof) (*types.MsgRevokeActivityProofResponse, error) {
	if msg == nil {
		return nil, sdkerrors.ErrInvalidRequest.Wrap("nil message")
	}
	if err := msg.ValidateBasic(); err != nil {
		return nil, err
	}

	ctx := sdk.UnwrapSDKContext(goCtx)
	proof, found := s.keeper.GetActivityProof(ctx, msg.ProofID)
	if !found {
		return nil, types.ErrProofNotFound
	}
	if msg.Authority != proof.Submitter && msg.Authority != s.keeper.GetAuthority() {
		return nil, types.ErrUnauthorized.Wrap("only the original submitter or governance may revoke this proof")
	}
	if proof.Status == types.ProofStatusRevoked {
		return nil, types.ErrAlreadyRevoked
	}

	proof.Status = types.ProofStatusRevoked
	proof.UpdatedAt = ctx.BlockTime().UTC()
	proof.RevocationReason = msg.Reason
	s.keeper.SetActivityProof(ctx, proof)
	ctx.EventManager().EmitEvent(sdk.NewEvent(
		"poat_activity_proof_revoked",
		sdk.NewAttribute("proof_id", proof.ID),
		sdk.NewAttribute("authority", msg.Authority),
		sdk.NewAttribute("reason", msg.Reason),
		sdk.NewAttribute("status", "revoked"),
	))
	return &types.MsgRevokeActivityProofResponse{}, nil
}

// VerifyActivityProof implements Msg/VerifyActivityProof.
//
// Authorization: the governance module account is always authorized; params
// may extend verification rights to a list of trusted verifier addresses.
// State transition: only pending proofs are verifiable; the decision is final
// (accepted proofs may later be revoked via MsgRevokeActivityProof).
func (s *msgServer) VerifyActivityProof(goCtx context.Context, msg *types.MsgVerifyActivityProof) (*types.MsgVerifyActivityProofResponse, error) {
	if msg == nil {
		return nil, sdkerrors.ErrInvalidRequest.Wrap("nil message")
	}
	if err := msg.ValidateBasic(); err != nil {
		return nil, err
	}

	ctx := sdk.UnwrapSDKContext(goCtx)
	proof, found := s.keeper.GetActivityProof(ctx, msg.ProofID)
	if !found {
		return nil, types.ErrProofNotFound
	}
	if proof.Status != types.ProofStatusPending {
		return nil, types.ErrProofNotPending.Wrapf("proof status is %s", proofStatusString(proof.Status))
	}
	params := s.keeper.GetParams(ctx)
	if !params.IsVerifierAllowed(s.keeper.GetAuthority(), msg.Verifier) {
		return nil, types.ErrUnauthorized.Wrap("verifier is not authorized by governance params")
	}

	if msg.Accept {
		proof.Status = types.ProofStatusAccepted
	} else {
		proof.Status = types.ProofStatusRejected
	}
	proof.UpdatedAt = ctx.BlockTime().UTC()
	s.keeper.SetActivityProof(ctx, proof)

	decision := "rejected"
	if msg.Accept {
		decision = "accepted"
	}
	ctx.EventManager().EmitEvent(sdk.NewEvent(
		"poat_activity_proof_verified",
		sdk.NewAttribute("proof_id", proof.ID),
		sdk.NewAttribute("verifier", msg.Verifier),
		sdk.NewAttribute("decision", decision),
		sdk.NewAttribute("reason", msg.Reason),
		sdk.NewAttribute("status", decision),
	))
	return &types.MsgVerifyActivityProofResponse{}, nil
}

func proofStatusString(status types.ProofStatus) string {
	switch status {
	case types.ProofStatusPending:
		return "pending"
	case types.ProofStatusAccepted:
		return "accepted"
	case types.ProofStatusRejected:
		return "rejected"
	case types.ProofStatusRevoked:
		return "revoked"
	default:
		return "unknown"
	}
}
