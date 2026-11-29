package keeper

import (
	"testing"
	"time"

	dbm "github.com/cometbft/cometbft-db"
	"github.com/cometbft/cometbft/libs/log"
	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
	"github.com/cosmos/cosmos-sdk/store/rootmulti"
	storetypes "github.com/cosmos/cosmos-sdk/store/types"
	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/decentralized-rights-protocol/drp/chain/x/post/types"
)

// govAuthority is a fixed bech32 address used as the governance module
// account in keeper-level tests.
var govAuthority = sdk.AccAddress(make([]byte, 20)).String()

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
	ctx := sdk.NewContext(ms, cmtproto.Header{ChainID: "post-test", Height: height, Time: time.Unix(height, 0).UTC()}, false, log.NewNopLogger())
	return ctx, k
}

var (
	validCID   = "bafkreihdwdcefgh4dqkjv67uzcmw7ojee6xedzdetojuzjevtenxquvyku"
	issuerAddr = sdk.AccAddress(make([]byte, 21)).String()
	subjectA   = sdk.AccAddress(make([]byte, 19)).String()
	subjectB   = sdk.AccAddress(make([]byte, 18)).String()
)

func TestIssuerAuthorization(t *testing.T) {
	ctx, k := newTestContext(t, 1)

	if !k.IsAuthorizedIssuer(ctx, govAuthority) {
		t.Fatal("governance authority must be the default issuer")
	}
	if k.IsAuthorizedIssuer(ctx, issuerAddr) {
		t.Fatal("random address must not be an issuer by default")
	}

	params := k.GetParams(ctx)
	params.AllowedIssuers = []string{issuerAddr}
	if err := k.SetParams(ctx, params); err != nil {
		t.Fatal(err)
	}
	if !k.IsAuthorizedIssuer(ctx, issuerAddr) {
		t.Fatal("allow-listed issuer rejected")
	}
	if k.IsAuthorizedIssuer(ctx, govAuthority) {
		t.Fatal("governance authority must not bypass a configured allow-list")
	}
}

func TestSubjectIndexAndRecords(t *testing.T) {
	ctx, k := newTestContext(t, 1)

	recordA := types.StatusRecord{
		ID: "aa", Subject: subjectA, StatusLevel: types.StatusLevelContributor,
		Issuer: govAuthority, IssuedAt: time.Unix(1, 0).UTC(),
	}
	recordB := types.StatusRecord{
		ID: "bb", Subject: subjectB, StatusLevel: types.StatusLevelTrusted,
		Issuer: govAuthority, IssuedAt: time.Unix(1, 0).UTC(),
	}
	k.SetStatusRecord(ctx, recordA)
	k.SetStatusRecord(ctx, recordB)

	if len(k.GetRecordsBySubject(ctx, subjectA)) != 1 {
		t.Fatal("subject index missing recordA")
	}
	if len(k.GetRecordsBySubject(ctx, subjectB)) != 1 {
		t.Fatal("subject index missing recordB")
	}
	if k.HasStatusRecord(ctx, "cc") {
		t.Fatal("unknown record reported present")
	}
}

func TestRecordIDDeterministic(t *testing.T) {
	a := types.BuildRecordID(issuerAddr, subjectA, "trusted", 5)
	b := types.BuildRecordID(issuerAddr, subjectA, "trusted", 5)
	if a != b {
		t.Fatal("record ID not deterministic")
	}
	if a == types.BuildRecordID(issuerAddr, subjectA, "trusted", 6) {
		t.Fatal("different heights must produce different IDs")
	}
	if a == types.BuildRecordID(issuerAddr, subjectA, "verified", 5) {
		t.Fatal("different levels must produce different IDs")
	}
}
