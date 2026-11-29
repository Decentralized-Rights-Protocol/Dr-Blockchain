package types

import sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"

var (
	ErrDuplicateProofID   = sdkerrors.Register(ModuleName, 1, "duplicate proof ID")
	ErrInvalidCID         = sdkerrors.Register(ModuleName, 2, "commitment_cid is not a valid CID")
	ErrProofNotFound      = sdkerrors.Register(ModuleName, 3, "activity proof not found")
	ErrUnauthorized       = sdkerrors.Register(ModuleName, 4, "caller is not authorised to perform this action")
	ErrInvalidProofType   = sdkerrors.Register(ModuleName, 5, "proof_type is not in the allowed set")
	ErrBlockLimitExceeded = sdkerrors.Register(ModuleName, 6, "per-block proof limit exceeded")
	ErrAlreadyRevoked     = sdkerrors.Register(ModuleName, 7, "activity proof is already revoked")
	ErrInvalidHash        = sdkerrors.Register(ModuleName, 8, "metadata_hash is not a valid SHA-256 hex digest")
	ErrProofNotPending    = sdkerrors.Register(ModuleName, 9, "activity proof is not pending verification")
)
