package app

import (
	"bytes"

	dbm "github.com/cometbft/cometbft-db"
	storetypes "github.com/cosmos/cosmos-sdk/store/types"
)

// emptyValueDB wraps a dbm.DB so keys persisted with a zero-length value read
// back as a non-nil empty slice.
//
// goleveldb returns nil for zero-length values, making a key written as an
// empty value indistinguishable from a missing key via Get/Has. IAVL persists
// the root of an empty tree as a zero-length value on its root key
// (`s/k:<store>/r<version>`); through goleveldb those versions are invisible
// to db.Has, so every store query at any height with an empty mounted IAVL
// store (authz, feegrant, params on a fresh DRP node) fails with
// "version does not exist" (cosmos-sdk#14446, #14620). C-backed backends
// return an empty non-nil slice, which iavl handles correctly; this wrapper
// restores that behavior on goleveldb. The write path is untouched, so this
// changes no state, hashes, or consensus behavior.
type emptyValueDB struct {
	dbm.DB
}

// NewEmptyValueDB wraps db so zero-length values read back as non-nil empty
// slices instead of nil.
func NewEmptyValueDB(db dbm.DB) dbm.DB {
	return emptyValueDB{DB: db}
}

func (d emptyValueDB) Get(key []byte) ([]byte, error) {
	value, err := d.DB.Get(key)
	if err != nil || value != nil {
		return value, err
	}
	exists, err := d.exists(key)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, nil
	}
	return []byte{}, nil
}

func (d emptyValueDB) Has(key []byte) (bool, error) {
	value, err := d.Get(key)
	if err != nil {
		return false, err
	}
	return value != nil, nil
}

func (d emptyValueDB) exists(key []byte) (bool, error) {
	if len(key) == 0 {
		return false, nil
	}
	iterator, err := d.DB.Iterator(key, storetypes.PrefixEndBytes(key))
	if err != nil {
		return false, err
	}
	defer iterator.Close()
	if !iterator.Valid() {
		return false, iterator.Error()
	}
	return bytes.Equal(iterator.Key(), key), nil
}
