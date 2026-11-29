package keeper

import (
	"context"

	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"

	"github.com/decentralized-rights-protocol/drp/chain/x/post/types"
)

type msgServer struct {
	keeper Keeper
}

// NewMsgServerImpl returns the transaction service backed by the PoST keeper.
func NewMsgServerImpl(k Keeper) types.MsgServer {
	return &msgServer{keeper: k}
}

var _ types.MsgServer = (*msgServer)(nil)

// IssueTrustStatus implements Msg/IssueTrustStatus.
//
// State transition:
//  1. ValidateBasic (addresses, status tier, optional evidence CID).
//  2. Issuer authorization: params allow-list, or the governance module
//     account when no allow-list is configured.
//  3. Deterministic record ID; records are non-transferable — the subject
//     is immutable after issuance.
func (s *msgServer) IssueTrustStatus(goCtx context.Context, msg *types.MsgIssueTrustStatus) (*types.MsgIssueTrustStatusResponse, error) {
	if msg == nil {
		return nil, sdkerrors.ErrInvalidRequest.Wrap("nil message")
	}
	if err := msg.ValidateBasic(); err != nil {
		return nil, err
	}

	ctx := sdk.UnwrapSDKContext(goCtx)
	if !s.keeper.IsAuthorizedIssuer(ctx, msg.Issuer) {
		return nil, types.ErrUnauthorizedIssuer.Wrap("issuer is not in the configured allow-list")
	}

	recordID := types.BuildRecordID(msg.Issuer, msg.Subject, string(msg.StatusLevel), ctx.BlockHeight())
	if s.keeper.HasStatusRecord(ctx, recordID) {
		return nil, types.ErrDuplicateRecordID.Wrap("status record already issued for this subject, tier and block")
	}

	record := types.StatusRecord{
		ID:          recordID,
		Subject:     msg.Subject,
		StatusLevel: types.StatusLevel(msg.StatusLevel),
		BasisCID:    msg.BasisCID,
		Issuer:      msg.Issuer,
		IssuedAt:    ctx.BlockTime().UTC(),
	}
	s.keeper.SetStatusRecord(ctx, record)
	ctx.EventManager().EmitEvent(sdk.NewEvent(
		"post_status_issued",
		sdk.NewAttribute("record_id", recordID),
		sdk.NewAttribute("issuer", msg.Issuer),
		sdk.NewAttribute("subject", msg.Subject),
		sdk.NewAttribute("status_level", string(msg.StatusLevel)),
	))
	return &types.MsgIssueTrustStatusResponse{}, nil
}

// RevokeTrustStatus implements Msg/RevokeTrustStatus.
//
// Authorization: only the original issuer or the governance module account
// may revoke. Revocation marks the record; it never deletes it, so the
// audit trail stays intact.
func (s *msgServer) RevokeTrustStatus(goCtx context.Context, msg *types.MsgRevokeTrustStatus) (*types.MsgRevokeTrustStatusResponse, error) {
	if msg == nil {
		return nil, sdkerrors.ErrInvalidRequest.Wrap("nil message")
	}
	if err := msg.ValidateBasic(); err != nil {
		return nil, err
	}

	ctx := sdk.UnwrapSDKContext(goCtx)
	record, found := s.keeper.GetStatusRecord(ctx, msg.RecordID)
	if !found {
		return nil, types.ErrRecordNotFound
	}
	if msg.Authority != record.Issuer && msg.Authority != s.keeper.GetAuthority() {
		return nil, types.ErrUnauthorizedIssuer.Wrap("only the original issuer or governance may revoke this record")
	}
	if record.Revoked {
		return nil, types.ErrAlreadyRevoked
	}

	record.Revoked = true
	record.RevocationReason = msg.Reason
	s.keeper.SetStatusRecord(ctx, record)
	ctx.EventManager().EmitEvent(sdk.NewEvent(
		"post_status_revoked",
		sdk.NewAttribute("record_id", record.ID),
		sdk.NewAttribute("authority", msg.Authority),
		sdk.NewAttribute("reason", msg.Reason),
	))
	return &types.MsgRevokeTrustStatusResponse{}, nil
}
