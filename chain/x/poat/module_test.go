package poat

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

	"github.com/decentralized-rights-protocol/drp/chain/x/poat/keeper"
	"github.com/decentralized-rights-protocol/drp/chain/x/poat/types"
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
	gs.Proofs = []types.ActivityProof{{ID: "x", Submitter: "not-an-address", CommitmentCID: "not-a-cid", ProofType: "BAD TYPE", MetadataHash: "short", SubmittedAt: time.Unix(1, 0).UTC()}}
	broken, err := json.Marshal(gs)
	if err != nil {
		t.Fatal(err)
	}
	if err := basic.ValidateGenesis(nil, nil, broken); err == nil {
		t.Fatal("invalid proof accepted by ValidateGenesis")
	}

	gs.Proofs = nil
	gs.Params.MaxProofsPerBlock = 0
	broken, err = json.Marshal(gs)
	if err != nil {
		t.Fatal(err)
	}
	if err := basic.ValidateGenesis(nil, nil, broken); err == nil {
		t.Fatal("zero block limit accepted by ValidateGenesis")
	}
}

func TestModuleInitExportGenesis(t *testing.T) {
	key := storetypes.NewKVStoreKey(types.StoreKey)
	tkey := storetypes.NewTransientStoreKey(types.TStoreKey)
	db := dbm.NewMemDB()
	ms := rootmulti.NewStore(db, log.NewNopLogger())
	ms.MountStoreWithDB(key, storetypes.StoreTypeIAVL, db)
	ms.MountStoreWithDB(tkey, storetypes.StoreTypeTransient, db)
	if err := ms.LoadLatestVersion(); err != nil {
		t.Fatal(err)
	}
	k := keeper.NewKeeper(nil, key, tkey, sdk.AccAddress(make([]byte, 20)).String())
	am := NewAppModule(nil, k)

	ctx := sdk.NewContext(ms, cmtproto.Header{ChainID: "module-test", Height: 1, Time: time.Unix(1, 0).UTC()}, false, log.NewNopLogger())

	raw := am.DefaultGenesis(nil)
	am.InitGenesis(ctx, nil, raw)
	exported := am.ExportGenesis(ctx, nil)
	var gs types.GenesisState
	if err := json.Unmarshal(exported, &gs); err != nil {
		t.Fatal(err)
	}
	if gs.Params.MaxProofsPerBlock != 100 {
		t.Fatalf("exported params mismatch: %+v", gs.Params)
	}
	if len(gs.Proofs) != 0 {
		t.Fatalf("expected empty proofs, got %d", len(gs.Proofs))
	}

	submitter := sdk.AccAddress(make([]byte, 21)).String()
	am.InitGenesis(ctx, nil, mustMarshal(t, &types.GenesisState{
		Params: types.DefaultParams(),
		Proofs: []types.ActivityProof{{
			ID: "aa", Submitter: submitter, CommitmentCID: "bafkreihdwdcefgh4dqkjv67uzcmw7ojee6xedzdetojuzjevtenxquvyku",
			ProofType: "education", MetadataHash: "b37f2d4fc68b519925916eb219e6d6646614e5f0ba180e72fbbc260f74fc77fd",
			Status: types.ProofStatusPending, SubmittedAt: time.Unix(1, 0).UTC(), UpdatedAt: time.Unix(1, 0).UTC(),
		}},
	}))
	if got := k.GetAllProofs(ctx); len(got) != 1 {
		t.Fatalf("genesis proof not loaded: %d", len(got))
	}
	if _, err := json.Marshal(am.ExportGenesis(ctx, nil)); err != nil {
		t.Fatal(err)
	}
}

func TestDuplicateGenesisProofPanics(t *testing.T) {
	key := storetypes.NewKVStoreKey(types.StoreKey)
	tkey := storetypes.NewTransientStoreKey(types.TStoreKey)
	db := dbm.NewMemDB()
	ms := rootmulti.NewStore(db, log.NewNopLogger())
	ms.MountStoreWithDB(key, storetypes.StoreTypeIAVL, db)
	ms.MountStoreWithDB(tkey, storetypes.StoreTypeTransient, db)
	if err := ms.LoadLatestVersion(); err != nil {
		t.Fatal(err)
	}
	k := keeper.NewKeeper(nil, key, tkey, sdk.AccAddress(make([]byte, 20)).String())
	am := NewAppModule(nil, k)

	ctx := sdk.NewContext(ms, cmtproto.Header{ChainID: "module-test", Height: 1, Time: time.Unix(1, 0).UTC()}, false, log.NewNopLogger())
	proof := sampleGenesisProof()
	defer func() {
		if recover() == nil {
			t.Fatal("duplicate genesis proof did not panic")
		}
	}()
	am.InitGenesis(ctx, nil, mustMarshal(t, &types.GenesisState{
		Params: types.DefaultParams(),
		Proofs: []types.ActivityProof{proof, proof},
	}))
}

func sampleGenesisProof() types.ActivityProof {
	return types.ActivityProof{
		ID: "aa", Submitter: sdk.AccAddress(make([]byte, 21)).String(),
		CommitmentCID: "bafkreihdwdcefgh4dqkjv67uzcmw7ojee6xedzdetojuzjevtenxquvyku",
		ProofType:     "education",
		MetadataHash:  "b37f2d4fc68b519925916eb219e6d6646614e5f0ba180e72fbbc260f74fc77fd",
		Status:        types.ProofStatusPending,
		SubmittedAt:   time.Unix(1, 0).UTC(), UpdatedAt: time.Unix(1, 0).UTC(),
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
