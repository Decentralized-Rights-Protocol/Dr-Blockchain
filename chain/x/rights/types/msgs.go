package types

import (
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"

	evidencetypes "github.com/decentralized-rights-protocol/drp/chain/x/evidence/types"
)

const TypeMsgSubmitRightsProposal = "submit_rights_proposal"

// MaxImpactStatementLength caps the free-text impact statement stored on-chain.
const MaxImpactStatementLength = 500

var _ sdk.Msg = &MsgSubmitRightsProposal{}

// NewMsgSubmitRightsProposal constructs a rights proposal submission message.
func NewMsgSubmitRightsProposal(proposer, title, description, category, evidenceCID, impactStatement string) *MsgSubmitRightsProposal {
	return &MsgSubmitRightsProposal{
		Proposer:        proposer,
		Title:           title,
		Description:     description,
		RightsCategory:  RightsCategory(category),
		EvidenceCID:     evidenceCID,
		ImpactStatement: impactStatement,
	}
}

// MsgSubmitRightsProposal submits a DRP rights-focused governance proposal.

func (msg *MsgSubmitRightsProposal) Route() string { return RouterKey }
func (msg *MsgSubmitRightsProposal) Type() string  { return TypeMsgSubmitRightsProposal }
func (msg *MsgSubmitRightsProposal) GetSigners() []sdk.AccAddress {
	addr, err := sdk.AccAddressFromBech32(msg.Proposer)
	if err != nil {
		panic(err)
	}
	return []sdk.AccAddress{addr}
}
func (msg *MsgSubmitRightsProposal) GetSignBytes() []byte {
	return sdk.MustSortJSON(ModuleCdc.MustMarshalJSON(msg))
}
func (msg *MsgSubmitRightsProposal) ValidateBasic() error {
	if _, err := sdk.AccAddressFromBech32(msg.Proposer); err != nil {
		return sdkerrors.ErrInvalidAddress.Wrapf("invalid proposer: %s", err)
	}
	if msg.Title == "" {
		return ErrInvalidProposalTitle
	}
	if len(msg.Title) > 140 {
		return sdkerrors.ErrInvalidRequest.Wrap("title exceeds 140 characters")
	}
	if len(msg.Description) > 1000 {
		return sdkerrors.ErrInvalidRequest.Wrap("description exceeds 1000 characters")
	}
	if !IsValidRightsCategory(string(msg.RightsCategory)) {
		return ErrInvalidRightsCategory.Wrapf("unknown rights_category %q", msg.RightsCategory)
	}
	if msg.EvidenceCID != "" {
		if err := evidencetypes.ValidateCIDv1(msg.EvidenceCID); err != nil {
			return ErrInvalidEvidenceCID.Wrapf("%v", err)
		}
	}
	if len(msg.ImpactStatement) > MaxImpactStatementLength {
		return sdkerrors.ErrInvalidRequest.Wrapf("impact_statement exceeds %d bytes", MaxImpactStatementLength)
	}
	return nil
}

// IsValidRightsCategory reports whether the value is a recognised rights domain.
func IsValidRightsCategory(value string) bool {
	switch RightsCategory(value) {
	case RightsCategoryEducation,
		RightsCategoryHealthcare,
		RightsCategoryHumanitarian,
		RightsCategoryPrivacy,
		RightsCategoryDignity,
		RightsCategoryOther:
		return true
	}
	return false
}
