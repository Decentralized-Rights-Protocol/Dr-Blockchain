package types

import (
	"encoding/hex"

	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
)

const TypeMsgUpdateTrustState = "update_trust_state"

var _ sdk.Msg = &MsgUpdateTrustState{}

// NewMsgUpdateTrustState constructs a trust state update message.
func NewMsgUpdateTrustState(authority, address string, scoreDelta int64, activityRef string) *MsgUpdateTrustState {
	return &MsgUpdateTrustState{
		Authority:   authority,
		Address:     address,
		ScoreDelta:  scoreDelta,
		ActivityRef: activityRef,
	}
}

// MsgUpdateTrustState allows an authorised party to update a participant's trust state.
// Only the governance module account may invoke this; score changes reference
// the activity proof (PoAT) or status record (PoST) that justifies them.

func (msg *MsgUpdateTrustState) Route() string { return RouterKey }
func (msg *MsgUpdateTrustState) Type() string  { return TypeMsgUpdateTrustState }
func (msg *MsgUpdateTrustState) GetSigners() []sdk.AccAddress {
	addr, err := sdk.AccAddressFromBech32(msg.Authority)
	if err != nil {
		panic(err)
	}
	return []sdk.AccAddress{addr}
}
func (msg *MsgUpdateTrustState) GetSignBytes() []byte {
	return sdk.MustSortJSON(ModuleCdc.MustMarshalJSON(msg))
}
func (msg *MsgUpdateTrustState) ValidateBasic() error {
	if _, err := sdk.AccAddressFromBech32(msg.Authority); err != nil {
		return sdkerrors.ErrInvalidAddress.Wrapf("invalid authority: %s", err)
	}
	if _, err := sdk.AccAddressFromBech32(msg.Address); err != nil {
		return sdkerrors.ErrInvalidAddress.Wrapf("invalid address: %s", err)
	}
	if msg.ScoreDelta == 0 {
		return sdkerrors.ErrInvalidRequest.Wrap("score_delta must not be zero")
	}
	if msg.ActivityRef != "" {
		if len(msg.ActivityRef) != 64 {
			return ErrInvalidActivityRef
		}
		if _, err := hex.DecodeString(msg.ActivityRef); err != nil {
			return ErrInvalidActivityRef
		}
	}
	return nil
}
