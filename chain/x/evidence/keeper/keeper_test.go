package keeper

import (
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

	"github.com/decentralized-rights-protocol/drp/chain/x/evidence/types"
)

// govAuthority is a fixed bech32 address used as the governance module
// account in keeper-level tests.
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
	cdc := codec.NewProtoCodec(codectypes.NewInterfaceRegistry())
	k := NewKeeper(cdc, key, tkey, govAuthority)
	ctx := sdk.NewContext(ms, cmtproto.Header{ChainID: "evidence-test", Height: height, Time: time.Unix(int64(height), 0).UTC()}, false, log.NewNopLogger())
	return ctx, k
}

func anchorMsg(addr, cid string) *types.MsgAnchorEvidence {
	return types.NewMsgAnchorEvidence(addr, cid, validHash, validHash, "activity")
}

var (
	validHash  = "b37f2d4fc68b519925916eb219e6d6646614e5f0ba180e72fbbc260f74fc77fd"
	validCID   = "bafkreihdwdcefgh4dqkjv67uzcmw7ojee6xedzdetojuzjevtenxquvyku"
	validCID2  = "bafkreiftp4wu7rulkgmslelowim6nvtemykol4f2dahhf654eyhxj7dx7u"
	validAddr  = sdk.AccAddress(make([]byte, 20)).String()
	secondAddr = sdk.AccAddress(make([]byte, 19)).String()
)
