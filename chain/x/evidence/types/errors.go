package types

import (
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
)

// Registered module errors. Codespace is "drpevidence" so that clients can
// match failures deterministically instead of parsing message strings.
var (
	ErrDuplicateCommitmentID = sdkerrors.Register(ModuleName, 1, "duplicate commitment ID")
	ErrCommitmentNotFound    = sdkerrors.Register(ModuleName, 2, "commitment not found")
	ErrInvalidCID            = sdkerrors.Register(ModuleName, 3, "CID is not a valid CIDv1 string")
	ErrInvalidHash           = sdkerrors.Register(ModuleName, 4, "hash must be a lowercase hex-encoded SHA-256 digest")
	ErrEmptyContentHash      = sdkerrors.Register(ModuleName, 5, "content_hash must not be empty")
	ErrEmptyMetadataHash     = sdkerrors.Register(ModuleName, 6, "metadata_hash must not be empty")
	ErrInvalidEvidenceType   = sdkerrors.Register(ModuleName, 7, "evidence_type is invalid or not allowed")
	ErrDuplicateCID          = sdkerrors.Register(ModuleName, 8, "a commitment for this CID already exists")
	ErrBlockLimitExceeded    = sdkerrors.Register(ModuleName, 9, "per-block commitment limit exceeded")
	ErrUnauthorizedRevoke    = sdkerrors.Register(ModuleName, 10, "caller is not authorised to revoke this commitment")
	ErrAlreadyRevoked        = sdkerrors.Register(ModuleName, 11, "commitment is already revoked")
)
