package app

import (
	"testing"

	dbm "github.com/cometbft/cometbft-db"
	cmtlog "github.com/cometbft/cometbft/libs/log"
	"github.com/cosmos/cosmos-sdk/store/rootmulti"
	storetypes "github.com/cosmos/cosmos-sdk/store/types"
	"github.com/stretchr/testify/require"
)

func newCompatTestDB(t *testing.T) dbm.DB {
	t.Helper()
	db, err := dbm.NewGoLevelDB(t.Name(), t.TempDir())
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func TestEmptyValueDBRawGoLevelDBQuirk(t *testing.T) {
	raw := newCompatTestDB(t)

	require.NoError(t, raw.Set([]byte("empty"), []byte{}))
	require.NoError(t, raw.Set([]byte("full"), []byte("payload")))

	rawValue, err := raw.Get([]byte("empty"))
	require.NoError(t, err)
	require.Nil(t, rawValue, "precondition: goleveldb reads zero-length values as nil")

	rawHas, err := raw.Has([]byte("empty"))
	require.NoError(t, err)
	require.False(t, rawHas, "precondition: goleveldb-backed Has reports empty-valued keys as missing")
}

func TestEmptyValueDBReadWrite(t *testing.T) {
	raw := newCompatTestDB(t)
	db := NewEmptyValueDB(raw)

	require.NoError(t, db.Set([]byte("empty"), []byte{}))
	require.NoError(t, db.Set([]byte("full"), []byte("payload")))

	value, err := db.Get([]byte("empty"))
	require.NoError(t, err)
	require.NotNil(t, value)
	require.Empty(t, value)

	has, err := db.Has([]byte("empty"))
	require.NoError(t, err)
	require.True(t, has, "empty-valued key must exist")

	value, err = db.Get([]byte("full"))
	require.NoError(t, err)
	require.Equal(t, []byte("payload"), value)

	has, err = db.Has([]byte("full"))
	require.NoError(t, err)
	require.True(t, has)

	value, err = db.Get([]byte("missing"))
	require.NoError(t, err)
	require.Nil(t, value)

	has, err = db.Has([]byte("missing"))
	require.NoError(t, err)
	require.False(t, has)
}

func TestEmptyValueDBRootmultiHistoricalQueries(t *testing.T) {
	dir := t.TempDir()
	raw, err := dbm.NewGoLevelDB("compat-rootmulti", dir)
	require.NoError(t, err)
	require.NoError(t, raw.Close())

	wrapped, err := dbm.NewGoLevelDB("compat-rootmulti", dir)
	require.NoError(t, err)
	t.Cleanup(func() { _ = wrapped.Close() })

	key := storetypes.NewKVStoreKey("empty-store")
	ms := rootmulti.NewStore(NewEmptyValueDB(wrapped), cmtlog.NewNopLogger())
	ms.MountStoreWithDB(key, storetypes.StoreTypeIAVL, nil)
	require.NoError(t, ms.LoadLatestVersion())

	for height := int64(1); height <= 3; height++ {
		cacheMS := ms.CacheMultiStore()
		cacheMS.GetKVStore(key).Set([]byte("untouched"), []byte{})
		_ = ms.Commit()
	}

	for version := int64(1); version <= 3; version++ {
		queryMS, err := ms.CacheMultiStoreWithVersion(version)
		require.NoError(t, err, "historical query at version %d must succeed even with empty stores", version)
		require.False(t, queryMS.GetKVStore(key).Has([]byte("anything")))
	}
}
