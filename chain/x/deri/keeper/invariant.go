package keeper

import (
	"fmt"

	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/decentralized-rights-protocol/drp/chain/x/deri/types"
)

// TotalSupplyInvariant checks that the recorded total supply equals the sum of
// all account balances.
func TotalSupplyInvariant(k Keeper) sdk.Invariant {
	return func(ctx sdk.Context) (string, bool) {
		sum := sdk.ZeroInt()
		k.IterateBalances(ctx, func(_ sdk.AccAddress, amount sdk.Int) bool {
			sum = sum.Add(amount)
			return false
		})
		totalSupply := k.GetTotalSupply(ctx)
		broken := !sum.Equal(totalSupply)
		return sdk.FormatInvariant(types.ModuleName, "total-supply",
			fmt.Sprintf("sum of balances %s does not equal recorded total supply %s", sum, totalSupply),
		), broken
	}
}
