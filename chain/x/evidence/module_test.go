package evidence

import (
	"encoding/json"
	"testing"
	"time"

	dbm "github.com/cometbft/cometbft-db"
	"github.com/cometbft/cometbft/libs/log"
	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
	"github.com/cosmos/cosmos-sdk/codec"
	codectypes "github.com/cosmos/cosmos-sdk/codec/types"
	"github.com/cosmos/cosmos-sdk/store/rootmulti"
	storetypes "github.com/cosmos/cosmos-sdk/store/types"
	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/decentralized-rights-protocol/drp/chain/x/evidence/keeper"
	"github.com/decentralized-rights-protocol/drp/chain/x/evidence/types"
)

func TestDefaultGenesisAndValidation(t *testing.T) {
	basic := AppModuleBasic{}
	cdc := codec.NewProtoCodec(codectypes.NewInterfaceRegistry())

	raw := basic.DefaultGenesis(cdc)
	if err := basic.ValidateGenesis(cdc, nil, raw); err != nil {
		t.Fatalf("default genesis invalid: %v", err)
	}

	var gs types.GenesisState
	if err := json.Unmarshal(raw, &gs); err != nil {
		t.Fatal(err)
	}
	gs.Commitments = []types.EvidenceCommitment{{ID: "x", CID: "not-a-cid"}}
	broken, err := json.Marshal(gs)
	if err != nil {
		t.Fatal(err)
	}
	if err := basic.ValidateGenesis(cdc, nil, broken); err == nil {
		t.Fatal("invalid commitment accepted by ValidateGenesis")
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
	cdc := codec.NewProtoCodec(codectypes.NewInterfaceRegistry())
	k := keeper.NewKeeper(cdc, key, tkey, sdk.AccAddress(make([]byte, 20)).String())
	am := NewAppModule(cdc, k)

	ctx := sdk.NewContext(ms, cmtproto.Header{ChainID: "module-test", Height: 1, Time: time.Unix(1, 0).UTC()}, false, log.NewNopLogger())

	raw := am.DefaultGenesis(cdc)
	if err := json.Unmarshal(raw, &types.GenesisState{}); err != nil {
		t.Fatal(err)
	}
	if len(am.InitGenesis(ctx, cdc, raw)) != 0 {
		t.Fatal("unexpected validator updates from evidence module")
	}

	submitter := sdk.AccAddress(make([]byte, 20)).String()
	cid := "bafkreihdwdcefgh4dqkjv67uzcmw7ojee6xedzdetojuzjevtenxquvyku"
	if _, err := keeper.NewMsgServerImpl(k).AnchorEvidence(ctx, types.NewMsgAnchorEvidence(
		submitter, cid,
		"b37f2d4fc68b519925916eb219e6d6646614e5f0ba180e72fbbc260f74fc77fd",
		"b37f2d4fc68b519925916eb219e6d6646614e5f0ba180e72fbbc260f74fc77fd",
		"activity")); err != nil {
		t.Fatal(err)
	}

	exported := am.ExportGenesis(ctx, cdc)
	var gs types.GenesisState
	if err := json.Unmarshal(exported, &gs); err != nil {
		t.Fatal(err)
	}
	if len(gs.Commitments) != 1 {
		t.Fatalf("expected 1 exported commitment, got %d", len(gs.Commitments))
	}
	if gs.Params.MaxCommitmentsPerBlock != types.DefaultParams().MaxCommitmentsPerBlock {
		t.Fatalf("params not exported: %+v", gs.Params)
	}
	if err := am.ValidateGenesis(cdc, nil, exported); err != nil {
		t.Fatalf("exported genesis failed validation: %v", err)
	}
}

func TestConsensusVersion(t *testing.T) {
	if (AppModule{}).ConsensusVersion() != 1 {
		t.Fatal("unexpected consensus version")
	}
}
