package rights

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

	"github.com/decentralized-rights-protocol/drp/chain/x/rights/keeper"
	"github.com/decentralized-rights-protocol/drp/chain/x/rights/types"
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
	gs.Proposals = []types.RightsProposal{{ID: 1, Proposer: "not-an-address", Title: "", RightsCategory: "bogus"}}
	broken, err := json.Marshal(gs)
	if err != nil {
		t.Fatal(err)
	}
	if err := basic.ValidateGenesis(nil, nil, broken); err == nil {
		t.Fatal("invalid proposal accepted by ValidateGenesis")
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
	k := keeper.NewKeeper(nil, key)
	am := NewAppModule(nil, k)

	ctx := sdk.NewContext(ms, cmtproto.Header{ChainID: "module-test", Height: 1, Time: time.Unix(1, 0).UTC()}, false, log.NewNopLogger())

	raw := am.DefaultGenesis(nil)
	am.InitGenesis(ctx, nil, raw)
	var gs types.GenesisState
	if err := json.Unmarshal(am.ExportGenesis(ctx, nil), &gs); err != nil {
		t.Fatal(err)
	}
	if gs.Params.VotingPeriodSeconds != 172800 || gs.NextID != 1 {
		t.Fatalf("exported genesis mismatch: %+v", gs)
	}

	proposer := sdk.AccAddress(make([]byte, 20)).String()
	am.InitGenesis(ctx, nil, mustMarshal(t, &types.GenesisState{
		Params: types.DefaultParams(),
		Proposals: []types.RightsProposal{{
			ID: 1, Proposer: proposer, Title: "T", RightsCategory: types.RightsCategoryEducation,
			SubmittedAt: time.Unix(1, 0).UTC(),
		}},
		NextID: 2,
	}))
	if got := k.GetAllProposals(ctx); len(got) != 1 {
		t.Fatalf("genesis proposal not loaded: %d", len(got))
	}
	if k.NextProposalID(ctx) != 2 {
		t.Fatal("next ID not loaded")
	}
}

func mustMarshal(t *testing.T, v interface{}) json.RawMessage {
	t.Helper()
	bz, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return bz
}
