package types

import sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"

var (
	ErrTrustStateNotFound = sdkerrors.Register(ModuleName, 1, "trust state not found for address")
	ErrInvalidScore       = sdkerrors.Register(ModuleName, 2, "trust score must remain non-negative")
	ErrUnauthorized       = sdkerrors.Register(ModuleName, 3, "caller is not authorised to update trust state")
	ErrActivityRefLimit   = sdkerrors.Register(ModuleName, 4, "activity reference limit reached")
	ErrInvalidActivityRef = sdkerrors.Register(ModuleName, 5, "activity_ref is not a valid proof identifier")
)
