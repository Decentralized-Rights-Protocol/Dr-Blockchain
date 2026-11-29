package types

import (
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"

	evidencetypes "github.com/decentralized-rights-protocol/drp/chain/x/evidence/types"
)

const (
	TypeMsgIssueTrustStatus  = "issue_trust_status"
	TypeMsgRevokeTrustStatus = "revoke_trust_status"

	// MaxReasonLength caps the free-text revocation reason stored on-chain.
	MaxReasonLength = 256
)

var _ sdk.Msg = &MsgIssueTrustStatus{}
var _ sdk.Msg = &MsgRevokeTrustStatus{}

// NewMsgIssueTrustStatus constructs an issuance message.
func NewMsgIssueTrustStatus(issuer, subject, statusLevel, basisCID string) *MsgIssueTrustStatus {
	return &MsgIssueTrustStatus{
		Issuer:      issuer,
		Subject:     subject,
		StatusLevel: StatusLevel(statusLevel),
		BasisCID:    basisCID,
	}
}

func (msg *MsgIssueTrustStatus) Route() string { return RouterKey }
func (msg *MsgIssueTrustStatus) Type() string  { return TypeMsgIssueTrustStatus }
func (msg *MsgIssueTrustStatus) GetSigners() []sdk.AccAddress {
	addr, err := sdk.AccAddressFromBech32(msg.Issuer)
	if err != nil {
		panic(err)
	}
	return []sdk.AccAddress{addr}
}
func (msg *MsgIssueTrustStatus) GetSignBytes() []byte {
	return sdk.MustSortJSON(ModuleCdc.MustMarshalJSON(msg))
}
func (msg *MsgIssueTrustStatus) ValidateBasic() error {
	if _, err := sdk.AccAddressFromBech32(msg.Issuer); err != nil {
		return sdkerrors.ErrInvalidAddress.Wrapf("invalid issuer: %s", err)
	}
	if _, err := sdk.AccAddressFromBech32(msg.Subject); err != nil {
		return sdkerrors.ErrInvalidAddress.Wrapf("invalid subject: %s", err)
	}
	if !IsValidStatusLevel(string(msg.StatusLevel)) {
		return ErrInvalidStatusLevel.Wrapf("unknown status_level %q", msg.StatusLevel)
	}
	if msg.BasisCID != "" {
		if err := evidencetypes.ValidateCIDv1(msg.BasisCID); err != nil {
			return ErrInvalidCID.Wrapf("%v", err)
		}
	}
	return nil
}

// NewMsgRevokeTrustStatus constructs a revocation message.
func NewMsgRevokeTrustStatus(authority, recordID, reason string) *MsgRevokeTrustStatus {
	return &MsgRevokeTrustStatus{
		Authority: authority,
		RecordID:  recordID,
		Reason:    reason,
	}
}

func (msg *MsgRevokeTrustStatus) Route() string { return RouterKey }
func (msg *MsgRevokeTrustStatus) Type() string  { return TypeMsgRevokeTrustStatus }
func (msg *MsgRevokeTrustStatus) GetSigners() []sdk.AccAddress {
	addr, err := sdk.AccAddressFromBech32(msg.Authority)
	if err != nil {
		panic(err)
	}
	return []sdk.AccAddress{addr}
}
func (msg *MsgRevokeTrustStatus) GetSignBytes() []byte {
	return sdk.MustSortJSON(ModuleCdc.MustMarshalJSON(msg))
}
func (msg *MsgRevokeTrustStatus) ValidateBasic() error {
	if _, err := sdk.AccAddressFromBech32(msg.Authority); err != nil {
		return sdkerrors.ErrInvalidAddress.Wrapf("invalid authority: %s", err)
	}
	if msg.RecordID == "" {
		return sdkerrors.ErrInvalidRequest.Wrap("record_id must not be empty")
	}
	if len(msg.Reason) > MaxReasonLength {
		return sdkerrors.ErrInvalidRequest.Wrapf("reason exceeds %d bytes", MaxReasonLength)
	}
	return nil
}

// IsValidStatusLevel reports whether the value is a recognised tier.
func IsValidStatusLevel(value string) bool {
	switch StatusLevel(value) {
	case StatusLevelUnknown,
		StatusLevelObserver,
		StatusLevelContributor,
		StatusLevelVerified,
		StatusLevelTrusted:
		return true
	}
	return false
}
