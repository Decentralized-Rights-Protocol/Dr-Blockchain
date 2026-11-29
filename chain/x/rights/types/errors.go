package types

import sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"

var (
	ErrProposalNotFound      = sdkerrors.Register(ModuleName, 1, "proposal not found")
	ErrInvalidProposalTitle  = sdkerrors.Register(ModuleName, 2, "proposal title must not be empty")
	ErrUnauthorized          = sdkerrors.Register(ModuleName, 3, "caller is not authorised")
	ErrInvalidRightsCategory = sdkerrors.Register(ModuleName, 4, "rights_category is not recognised")
	ErrInvalidEvidenceCID    = sdkerrors.Register(ModuleName, 5, "evidence_cid is not a valid CID")
)
