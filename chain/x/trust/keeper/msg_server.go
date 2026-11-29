package keeper

import (
	"context"

	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"

	"github.com/decentralized-rights-protocol/drp/chain/x/trust/types"
)

type msgServer struct {
	keeper Keeper
}

// NewMsgServerImpl returns the transaction service backed by the trust keeper.
func NewMsgServerImpl(k Keeper) types.MsgServer {
	return &msgServer{keeper: k}
}

var _ types.MsgServer = (*msgServer)(nil)

// UpdateTrustState implements Msg/UpdateTrustState.
//
// State transition:
//  1. ValidateBasic (addresses, non-zero delta, optional 32-byte hex
//     activity reference).
//  2. Authorization: only the governance module account may update trust
//     state; score changes reach this module through governance proposals
//     or future oracle integrations authorized by governance.
//  3. Score bounds: the accumulated score must remain non-negative.
//  4. Activity references are deduplicated and capped by the governance
//     parameter MaxActivityRefs.
func (s *msgServer) UpdateTrustState(goCtx context.Context, msg *types.MsgUpdateTrustState) (*types.MsgUpdateTrustStateResponse, error) {
	if msg == nil {
		return nil, sdkerrors.ErrInvalidRequest.Wrap("nil message")
	}
	if err := msg.ValidateBasic(); err != nil {
		return nil, err
	}

	ctx := sdk.UnwrapSDKContext(goCtx)
	if msg.Authority != s.keeper.GetAuthority() {
		return nil, types.ErrUnauthorized.Wrap("only the governance module account may update trust state")
	}

	params := s.keeper.GetParams(ctx)
	state, found := s.keeper.GetTrustState(ctx, msg.Address)
	if !found {
		state = types.TrustState{Address: msg.Address}
	}

	newScore := int64(state.TrustScore) + msg.ScoreDelta
	if newScore < 0 {
		return nil, types.ErrInvalidScore.Wrapf("score %d + delta %d would go negative", state.TrustScore, msg.ScoreDelta)
	}
	state.TrustScore = uint64(newScore)

	if msg.ActivityRef != "" {
		alreadyRef := false
		for _, ref := range state.ActivityRefs {
			if ref == msg.ActivityRef {
				alreadyRef = true
				break
			}
		}
		if !alreadyRef {
			if uint64(len(state.ActivityRefs)) >= params.MaxActivityRefs {
				return nil, types.ErrActivityRefLimit.Wrapf("limit is %d", params.MaxActivityRefs)
			}
			state.ActivityRefs = append(state.ActivityRefs, msg.ActivityRef)
		}
	}
	state.LastUpdated = ctx.BlockTime().UTC()

	s.keeper.SetTrustState(ctx, state)
	ctx.EventManager().EmitEvent(sdk.NewEvent(
		"trust_state_updated",
		sdk.NewAttribute("address", msg.Address),
		sdk.NewAttribute("score_delta", strconvFormatInt64(msg.ScoreDelta)),
		sdk.NewAttribute("trust_score", strconvFormatUint64(state.TrustScore)),
		sdk.NewAttribute("activity_ref", msg.ActivityRef),
	))
	return &types.MsgUpdateTrustStateResponse{}, nil
}
