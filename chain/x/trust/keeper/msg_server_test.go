package keeper

import (
	"strings"
	"testing"
	"time"

	dbm "github.com/cometbft/cometbft-db"
	"github.com/cometbft/cometbft/libs/log"
	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
	"github.com/cosmos/cosmos-sdk/store/rootmulti"
	storetypes "github.com/cosmos/cosmos-sdk/store/types"
	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/decentralized-rights-protocol/drp/chain/x/trust/types"
)

var (
	govAuthority = sdk.AccAddress(make([]byte, 20)).String()
	otherAddr    = sdk.AccAddress(make([]byte, 19)).String()
	participant  = sdk.AccAddress(make([]byte, 18)).String()
	proofRef     = "b37f2d4fc68b519925916eb219e6d6646614e5f0ba180e72fbbc260f74fc77fd"
)

func newTestContext(t *testing.T, height int64) (sdk.Context, Keeper) {
	t.Helper()
	key := storetypes.NewKVStoreKey(types.StoreKey)
	db := dbm.NewMemDB()
	ms := rootmulti.NewStore(db, log.NewNopLogger())
	ms.MountStoreWithDB(key, storetypes.StoreTypeIAVL, db)
	if err := ms.LoadLatestVersion(); err != nil {
		t.Fatal(err)
	}
	k := NewKeeper(nil, key, govAuthority)
	ctx := sdk.NewContext(ms, cmtproto.Header{ChainID: "trust-test", Height: height, Time: time.Unix(height, 0).UTC()}, false, log.NewNopLogger())
	return ctx, k
}

func TestUpdateTrustStateAuthorization(t *testing.T) {
	ctx, k := newTestContext(t, 1)
	server := NewMsgServerImpl(k)

	stranger := types.NewMsgUpdateTrustState(otherAddr, participant, 10, proofRef)
	if _, err := server.UpdateTrustState(sdk.WrapSDKContext(ctx), stranger); err == nil {
		t.Fatal("non-governance authority accepted")
	} else if !strings.Contains(err.Error(), "governance module account") {
		t.Fatalf("unexpected error: %v", err)
	}

	if _, err := server.UpdateTrustState(sdk.WrapSDKContext(ctx),
		types.NewMsgUpdateTrustState(govAuthority, participant, 10, proofRef)); err != nil {
		t.Fatalf("governance update: %v", err)
	}
	state, found := k.GetTrustState(ctx, participant)
	if !found || state.TrustScore != 10 {
		t.Fatalf("unexpected state: %+v", state)
	}
	if len(state.ActivityRefs) != 1 || state.ActivityRefs[0] != proofRef {
		t.Fatalf("activity ref not recorded: %+v", state)
	}
}

func TestUpdateTrustStateBounds(t *testing.T) {
	ctx, k := newTestContext(t, 1)
	server := NewMsgServerImpl(k)

	if _, err := server.UpdateTrustState(sdk.WrapSDKContext(ctx),
		types.NewMsgUpdateTrustState(govAuthority, participant, 5, "")); err != nil {
		t.Fatalf("positive update: %v", err)
	}
	if _, err := server.UpdateTrustState(sdk.WrapSDKContext(ctx),
		types.NewMsgUpdateTrustState(govAuthority, participant, -4, "")); err != nil {
		t.Fatalf("negative update: %v", err)
	}
	state, _ := k.GetTrustState(ctx, participant)
	if state.TrustScore != 1 {
		t.Fatalf("score = %d, want 1", state.TrustScore)
	}

	if _, err := server.UpdateTrustState(sdk.WrapSDKContext(ctx),
		types.NewMsgUpdateTrustState(govAuthority, participant, -2, "")); err == nil {
		t.Fatal("negative balance accepted")
	}
}

func TestUpdateTrustStateRefDedupAndCap(t *testing.T) {
	ctx, k := newTestContext(t, 1)
	server := NewMsgServerImpl(k)

	params := k.GetParams(ctx)
	params.MaxActivityRefs = 2
	if err := k.SetParams(ctx, params); err != nil {
		t.Fatal(err)
	}

	if _, err := server.UpdateTrustState(sdk.WrapSDKContext(ctx),
		types.NewMsgUpdateTrustState(govAuthority, participant, 1, proofRef)); err != nil {
		t.Fatalf("first update: %v", err)
	}
	if _, err := server.UpdateTrustState(sdk.WrapSDKContext(ctx),
		types.NewMsgUpdateTrustState(govAuthority, participant, 1, proofRef)); err != nil {
		t.Fatalf("duplicate ref rejected instead of deduplicated: %v", err)
	}
	state, _ := k.GetTrustState(ctx, participant)
	if len(state.ActivityRefs) != 1 || state.TrustScore != 2 {
		t.Fatalf("unexpected state: %+v", state)
	}

	second := strings.Repeat("ab", 32)
	if _, err := server.UpdateTrustState(sdk.WrapSDKContext(ctx),
		types.NewMsgUpdateTrustState(govAuthority, participant, 1, second)); err != nil {
		t.Fatalf("second distinct ref rejected: %v", err)
	}
	third := strings.Repeat("cd", 32)
	if _, err := server.UpdateTrustState(sdk.WrapSDKContext(ctx),
		types.NewMsgUpdateTrustState(govAuthority, participant, 1, third)); err == nil {
		t.Fatal("ref cap not enforced")
	}
}

func TestUpdateTrustStateValidation(t *testing.T) {
	ctx, k := newTestContext(t, 1)
	server := NewMsgServerImpl(k)

	zeroDelta := types.NewMsgUpdateTrustState(govAuthority, participant, 0, "")
	if _, err := server.UpdateTrustState(sdk.WrapSDKContext(ctx), zeroDelta); err == nil {
		t.Fatal("zero delta accepted")
	}

	badRef := types.NewMsgUpdateTrustState(govAuthority, participant, 1, "not-a-ref")
	if _, err := server.UpdateTrustState(sdk.WrapSDKContext(ctx), badRef); err == nil {
		t.Fatal("invalid activity ref accepted")
	}
}

func TestQueryServerParamsAndState(t *testing.T) {
	ctx, k := newTestContext(t, 1)
	server := NewMsgServerImpl(k)
	if _, err := server.UpdateTrustState(sdk.WrapSDKContext(ctx),
		types.NewMsgUpdateTrustState(govAuthority, participant, 7, "")); err != nil {
		t.Fatalf("update: %v", err)
	}

	queries := NewQueryServer(k)
	paramsRes, err := queries.Params(sdk.WrapSDKContext(ctx), &types.QueryParamsRequest{})
	if err != nil {
		t.Fatalf("query params: %v", err)
	}
	if len(paramsRes.ParamsJson) == 0 {
		t.Fatal("params json empty")
	}

	stateRes, err := queries.TrustState(sdk.WrapSDKContext(ctx), &types.QueryTrustStateRequest{Address: participant})
	if err != nil {
		t.Fatalf("query state: %v", err)
	}
	if len(stateRes.RecordJson) == 0 {
		t.Fatal("record json empty")
	}

	if _, err := queries.TrustState(sdk.WrapSDKContext(ctx), &types.QueryTrustStateRequest{Address: otherAddr}); err == nil {
		t.Fatal("unknown address query accepted")
	}
}
