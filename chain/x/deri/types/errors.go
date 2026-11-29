package types

import (
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
)

var (
	ErrUnauthorizedMinter  = sdkerrors.Register(ModuleName, 1, "signer is not authorized to mint")
	ErrBlockLimitExceeded  = sdkerrors.Register(ModuleName, 2, "block mint limit exceeded")
	ErrBurnExceedsSupply   = sdkerrors.Register(ModuleName, 3, "burn exceeds total supply")
	ErrInsufficientBalance = sdkerrors.Register(ModuleName, 4, "insufficient balance")
)
