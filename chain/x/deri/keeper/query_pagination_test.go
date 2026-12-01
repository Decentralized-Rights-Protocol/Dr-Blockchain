package keeper

import (
	"testing"

	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/query"
)

func TestListBalancesPagination(t *testing.T) {
	ctx, k := newTestContext(t, 1)
	addr20, err := sdk.AccAddressFromBech32(govAuthority)
	if err != nil {
		t.Fatal(err)
	}
	addr21 := sdk.AccAddress(make([]byte, 21))
	addr19 := sdk.AccAddress(make([]byte, 19))
	for _, addr := range []sdk.AccAddress{addr20, addr21, addr19} {
		if err := k.SetBalance(ctx, addr, sdk.NewInt(100)); err != nil {
			t.Fatal(err)
		}
	}

	all, pageResp, err := k.ListBalances(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 3 || all[0].Address != addr19.String() || all[2].Address != addr21.String() {
		t.Fatalf("unexpected default page: %+v", all)
	}
	if all[0].Amount != "100" {
		t.Fatalf("unexpected balance entry: %+v", all[0])
	}
	if pageResp.NextKey != nil {
		t.Fatalf("expected exhausted default page, got %+v", pageResp)
	}

	first, pageResp, err := k.ListBalances(ctx, &query.PageRequest{Limit: 2, CountTotal: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(first) != 2 || pageResp.Total != 3 || pageResp.NextKey == nil {
		t.Fatalf("unexpected first page: %+v %+v", first, pageResp)
	}

	last, pageResp, err := k.ListBalances(ctx, &query.PageRequest{Key: pageResp.NextKey, Limit: 2})
	if err != nil {
		t.Fatal(err)
	}
	if len(last) != 1 || last[0].Address != addr21.String() || pageResp.NextKey != nil {
		t.Fatalf("unexpected last page: %+v %+v", last, pageResp)
	}
}
