package post

import (
	"encoding/json"
	"testing"
	"time"

	dbm "github.com/cometbft/cometbft-db"
	"github.com/cometbft/cometbft/libs/log"
	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
	"github.com/cosmos/cosmos-sdk/store/rootmulti"
	storetypes "github.com/cosmos/cosmos-sdk/store/types"
	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/decentralized-rights-protocol/drp/chain/x/post/keeper"
	"github.com/decentralized-rights-protocol/drp/chain/x/post/types"
)

func TestDefaultGenesisAndValidation(t *testing.T) {
	basic := AppModuleBasic{}

	raw := basic.DefaultGenesis(nil)
	if err := basic.ValidateGenesis(nil, nil, raw); err != nil {
		t.Fatalf("default genesis invalid: %v", err)
	}

	var gs types.GenesisState
	if err := json.Unmarshal(raw, &gs); err != nil {
		t.Fatal(err)
	}
	gs.Records = []types.StatusRecord{{ID: "x", Subject: "not-an-address", Issuer: "also-bad", StatusLevel: "invalid"}}
	broken, err := json.Marshal(gs)
	if err != nil {
		t.Fatal(err)
	}
	if err := basic.ValidateGenesis(nil, nil, broken); err == nil {
		t.Fatal("invalid record accepted by ValidateGenesis")
	}
}

func TestModuleInitExportGenesis(t *testing.T) {
	key := storetypes.NewKVStoreKey(types.StoreKey)
	db := dbm.NewMemDB()
	ms := rootmulti.NewStore(db, log.NewNopLogger())
	ms.MountStoreWithDB(key, storetypes.StoreTypeIAVL, db)
	if err := ms.LoadLatestVersion(); err != nil {
		t.Fatal(err)
	}
	k := keeper.NewKeeper(nil, key, sdk.AccAddress(make([]byte, 20)).String())
	am := NewAppModule(nil, k)

	ctx := sdk.NewContext(ms, cmtproto.Header{ChainID: "module-test", Height: 1, Time: time.Unix(1, 0).UTC()}, false, log.NewNopLogger())

	raw := am.DefaultGenesis(nil)
	am.InitGenesis(ctx, nil, raw)
	exported := am.ExportGenesis(ctx, nil)
	var gs types.GenesisState
	if err := json.Unmarshal(exported, &gs); err != nil {
		t.Fatal(err)
	}
	if len(gs.Records) != 0 {
		t.Fatalf("expected empty records, got %d", len(gs.Records))
	}

	subject := sdk.AccAddress(make([]byte, 19)).String()
	issuer := sdk.AccAddress(make([]byte, 20)).String()
	am.InitGenesis(ctx, nil, mustMarshal(t, &types.GenesisState{
		Params: types.DefaultParams(),
		Records: []types.StatusRecord{{
			ID: "aa", Subject: subject, StatusLevel: types.StatusLevelVerified,
			Issuer: issuer, IssuedAt: time.Unix(1, 0).UTC(),
		}},
	}))
	if got := k.GetAllRecords(ctx); len(got) != 1 {
		t.Fatalf("genesis record not loaded: %d", len(got))
	}

	defer func() {
		if recover() == nil {
			t.Fatal("duplicate genesis record did not panic")
		}
	}()
	am.InitGenesis(ctx, nil, mustMarshal(t, &types.GenesisState{
		Params: types.DefaultParams(),
		Records: []types.StatusRecord{
			{ID: "bb", Subject: subject, StatusLevel: types.StatusLevelVerified, Issuer: issuer, IssuedAt: time.Unix(1, 0).UTC()},
			{ID: "bb", Subject: subject, StatusLevel: types.StatusLevelVerified, Issuer: issuer, IssuedAt: time.Unix(1, 0).UTC()},
		},
	}))
}

func mustMarshal(t *testing.T, v interface{}) json.RawMessage {
	t.Helper()
	bz, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return bz
}
