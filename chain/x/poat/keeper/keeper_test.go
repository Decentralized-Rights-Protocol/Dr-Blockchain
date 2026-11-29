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

	"github.com/decentralized-rights-protocol/drp/chain/x/poat/types"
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
	k := NewKeeper(nil, key, tkey, govAuthority)
	ctx := sdk.NewContext(ms, cmtproto.Header{ChainID: "poat-test", Height: height, Time: time.Unix(height, 0).UTC()}, false, log.NewNopLogger())
	return ctx, k
}

var (
	validHash  = "b37f2d4fc68b519925916eb219e6d6646614e5f0ba180e72fbbc260f74fc77fd"
	validCID   = "bafkreihdwdcefgh4dqkjv67uzcmw7ojee6xedzdetojuzjevtenxquvyku"
	validAddr  = sdk.AccAddress(make([]byte, 20)).String()
	secondAddr = sdk.AccAddress(make([]byte, 19)).String()
)

func sampleProof(id, submitter string) types.ActivityProof {
	return types.ActivityProof{
		ID:            id,
		Submitter:     submitter,
		CommitmentCID: validCID,
		ProofType:     "education",
		MetadataHash:  validHash,
		Status:        types.ProofStatusPending,
		SubmittedAt:   time.Unix(1, 0).UTC(),
		UpdatedAt:     time.Unix(1, 0).UTC(),
	}
}

func TestParamsRoundTripAndFallback(t *testing.T) {
	ctx, k := newTestContext(t, 1)

	params := k.GetParams(ctx)
	if params.MaxProofsPerBlock != 100 {
		t.Fatalf("expected default params, got %+v", params)
	}

	params.MaxProofsPerBlock = 7
	params.AllowedProofTypes = []string{"education"}
	if err := k.SetParams(ctx, params); err != nil {
		t.Fatal(err)
	}
	got := k.GetParams(ctx)
	if got.MaxProofsPerBlock != 7 || len(got.AllowedProofTypes) != 1 {
		t.Fatalf("params roundtrip mismatch: %+v", got)
	}

	if err := k.SetParams(ctx, types.Params{MaxProofsPerBlock: 0}); err == nil {
		t.Fatal("zero block limit accepted")
	}
}

func TestSubmitterIndex(t *testing.T) {
	ctx, k := newTestContext(t, 1)

	proofA := sampleProof("aa", validAddr)
	proofB := sampleProof("bb", validAddr)
	proofC := sampleProof("cc", secondAddr)
	k.SetActivityProof(ctx, proofA)
	k.SetActivityProof(ctx, proofB)
	k.SetActivityProof(ctx, proofC)

	bySubmitter := k.GetProofsBySubmitter(ctx, validAddr)
	if len(bySubmitter) != 2 {
		t.Fatalf("expected 2 proofs for submitter, got %d", len(bySubmitter))
	}

	k.DeleteActivityProof(ctx, "aa")
	if len(k.GetProofsBySubmitter(ctx, validAddr)) != 1 {
		t.Fatal("submitter index not cleaned up on delete")
	}
	if k.HasActivityProof(ctx, "aa") {
		t.Fatal("deleted proof still present")
	}
}

func TestBlockCounterIsTransient(t *testing.T) {
	ctx, k := newTestContext(t, 1)

	for i := 1; i <= 3; i++ {
		if count := k.CountProofsInBlock(ctx); count != uint64(i) {
			t.Fatalf("count = %d, want %d", count, i)
		}
	}
}
