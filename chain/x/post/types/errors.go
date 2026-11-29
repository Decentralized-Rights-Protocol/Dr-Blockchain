package types

import sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"

var (
	ErrDuplicateRecordID  = sdkerrors.Register(ModuleName, 1, "duplicate status record ID")
	ErrRecordNotFound     = sdkerrors.Register(ModuleName, 2, "status record not found")
	ErrNonTransferable    = sdkerrors.Register(ModuleName, 3, "status records are non-transferable")
	ErrUnauthorizedIssuer = sdkerrors.Register(ModuleName, 4, "caller is not an authorised issuer")
	ErrInvalidStatusLevel = sdkerrors.Register(ModuleName, 5, "status_level is not a recognised tier")
	ErrInvalidCID         = sdkerrors.Register(ModuleName, 6, "basis_cid is not a valid CID")
	ErrAlreadyRevoked     = sdkerrors.Register(ModuleName, 7, "status record is already revoked")
)
