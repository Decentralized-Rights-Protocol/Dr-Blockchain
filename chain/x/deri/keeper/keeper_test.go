package keeper

import (
	"testing"
	"time"

	dbm "github.com/cometbft/cometbft-db"
	"github.com/cometbft/cometbft/libs/log"
	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
	"github.com/cosmos/cosmos-sdk/codec"
	cdctypes "github.com/cosmos/cosmos-sdk/codec/types"
	"github.com/cosmos/cosmos-sdk/store/rootmulti"
	storetypes "github.com/cosmos/cosmos-sdk/store/types"
	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/decentralized-rights-protocol/drp/chain/x/deri/types"
)

var govAuthority = sdk.AccAddress(make([]byte, 20)).String()

func newTestContext(t *testing.T, height int64) (sdk.Context, Keeper) {
	t.Helper()
	key := storetypes.NewKVStoreKey(types.StoreKey)
	tkey := storetypes.NewTransientStoreKey(types.TStoreKey)
	db := dbm.NewMemDB()
	ms := rootmulti.NewStore(db, log.NewNopLogger())
	ms.MountStoreWithDB(key, storetypes.StoreTypeIAVL, db)
	ms.MountStoreWithDB(tkey, storetypes.StoreTypeTransient, db)
	if err := ms.LoadLatestVersion(); err != nil {
		t.Fatal(err)
	}
	cdc := codec.NewProtoCodec(cdctypes.NewInterfaceRegistry())
	k := NewKeeper(cdc, key, tkey, govAuthority)
	ctx := sdk.NewContext(ms, cmtproto.Header{ChainID: "deri-test", Height: height, Time: time.Unix(height, 0).UTC()}, false, log.NewNopLogger())
	return ctx, k
}

func TestMintAuthorityPolicy(t *testing.T) {
	ctx, k := newTestContext(t, 1)

	govSigner, err := sdk.AccAddressFromBech32(govAuthority)
	if err != nil {
		t.Fatal(err)
	}
	otherSigner := sdk.AccAddress(make([]byte, 21))

	if !k.IsAuthorizedMinter(ctx, govSigner) {
		t.Fatal("governance authority should be authorized to mint")
	}
	if k.IsAuthorizedMinter(ctx, otherSigner) {
		t.Fatal("non-governance signer must not be authorized to mint")
	}

	var failClosed Keeper
	if failClosed.IsAuthorizedMinter(ctx, govSigner) {
		t.Fatal("zero-value keeper with unset authority must fail closed")
	}
}

func TestBlockMintLimitAccumulator(t *testing.T) {
	ctx, k := newTestContext(t, 1)

	to := sdk.AccAddress(make([]byte, 20))
	other := sdk.AccAddress(make([]byte, 21))
	params := types.DefaultParams()
	perMint := sdk.NewInt(params.MaxPerBlock / 2)

	if err := k.Mint(ctx, to, perMint, "first"); err != nil {
		t.Fatalf("first mint: %v", err)
	}
	if err := k.Mint(ctx, other, perMint, "second"); err != nil {
		t.Fatalf("second mint: %v", err)
	}
	if err := k.Mint(ctx, to, sdk.NewInt(1), "third"); err == nil {
		t.Fatal("mint exceeding the aggregate per-block limit must fail")
	}
	if got := k.GetTotalSupply(ctx); !got.Equal(perMint.MulRaw(2)) {
		t.Fatalf("unexpected total supply after failed third mint: %s", got)
	}
	if err := k.Mint(ctx, to, sdk.NewInt(params.MaxPerBlock+1), "single"); err == nil {
		t.Fatal("single mint above MaxPerBlock must fail")
	}
	if got := k.GetBalance(ctx, to); !got.Equal(perMint) {
		t.Fatalf("failed mints must not persist balances: %s", got)
	}
}

func TestBlockMintCounterResetsPerBlock(t *testing.T) {
	ctx, k := newTestContext(t, 1)

	to := sdk.AccAddress(make([]byte, 20))
	if err := k.Mint(ctx, to, sdk.NewInt(types.MaxPerBlock), "full block"); err != nil {
		t.Fatalf("mint: %v", err)
	}
	nextCtx, nextK := newTestContext(t, 2)
	if err := nextK.Mint(nextCtx, to, sdk.NewInt(1), "next block"); err != nil {
		t.Fatalf("mint in a new block must start from an empty accumulator: %v", err)
	}
}

func TestHistoryRecordsCoexistPerBlock(t *testing.T) {
	ctx, k := newTestContext(t, 1)

	to := sdk.AccAddress(make([]byte, 20))
	other := sdk.AccAddress(make([]byte, 21))
	if err := k.Mint(ctx, to, sdk.NewInt(100), "first"); err != nil {
		t.Fatal(err)
	}
	if err := k.Mint(ctx, other, sdk.NewInt(100), "second"); err != nil {
		t.Fatal(err)
	}
	if err := k.Burn(ctx, other, sdk.NewInt(50), "partial"); err != nil {
		t.Fatal(err)
	}

	count := 0
	k.IterateMintHistory(ctx, func(record types.MintRecord) bool {
		count++
		return false
	})
	burns := 0
	k.IterateBurnHistory(ctx, func(record types.BurnRecord) bool {
		burns++
		return false
	})
	if count != 2 {
		t.Fatalf("expected 2 mint records at the same height, got %d", count)
	}
	if burns != 1 {
		t.Fatalf("expected 1 burn record, got %d", burns)
	}
}

func TestTotalSupplyInvariant(t *testing.T) {
	ctx, k := newTestContext(t, 1)

	to := sdk.AccAddress(make([]byte, 20))
	if err := k.Mint(ctx, to, sdk.NewInt(1000), "seed"); err != nil {
		t.Fatal(err)
	}
	if _, broken := TotalSupplyInvariant(k)(ctx); broken {
		t.Fatal("invariant must hold after consistent mints and burns")
	}
	_ = k.SetTotalSupply(ctx, sdk.NewInt(999))
	if _, broken := TotalSupplyInvariant(k)(ctx); !broken {
		t.Fatal("invariant must detect a supply/balance mismatch")
	}
	_ = k.SetTotalSupply(ctx, sdk.NewInt(1000))
	if err := k.Burn(ctx, to, sdk.NewInt(1000), "drain"); err != nil {
		t.Fatal(err)
	}
	if _, broken := TotalSupplyInvariant(k)(ctx); broken {
		t.Fatal("invariant must hold when balance reaches zero")
	}
}
