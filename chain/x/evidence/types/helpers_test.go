package types

import (
	sdk "github.com/cosmos/cosmos-sdk/types"
)

var validSubmitter = sdk.AccAddress(make([]byte, 20)).String()
