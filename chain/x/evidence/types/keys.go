package types

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
)

const (
	ModuleName   = "drpevidence"
	StoreKey     = ModuleName
	RouterKey    = ModuleName
	QuerierRoute = ModuleName

	// TStoreKey is the transient store key holding per-block commitment
	// counters. Transient stores are discarded at commit, so the counter
	// never leaks into persisted state.
	TStoreKey = ModuleName + "-block"
)

var (
	KeyPrefixCommitment          = []byte{0x01}
	KeyPrefixCommitmentBySubject = []byte{0x02}
	KeyPrefixCommitmentByCID     = []byte{0x03}
	KeyPrefixParams              = []byte{0x04}
	KeyPrefixBlockCount          = []byte{0x05}
)

// CommitmentKey returns the primary store key for a commitment ID.
func CommitmentKey(id string) []byte {
	return append(KeyPrefixCommitment, []byte(id)...)
}

// CommitmentBySubjectKey builds the (subject, id) index key. The subject is
// length-prefixed so composite keys stay unambiguous.
func CommitmentBySubjectKey(subject, id string) []byte {
	key := KeyPrefixCommitmentBySubject
	key = append(key, byte(len(subject)))
	key = append(key, []byte(subject)...)
	return append(key, []byte(id)...)
}

// CommitmentByCIDKey builds the (cid, id) index key.
func CommitmentByCIDKey(cid, id string) []byte {
	key := KeyPrefixCommitmentByCID
	key = append(key, byte(len(cid)))
	key = append(key, []byte(cid)...)
	return append(key, []byte(id)...)
}

// ParamsKey returns the store key under which module params are persisted.
func ParamsKey() []byte {
	return KeyPrefixParams
}

// BlockCountKey returns the transient-store key for the per-block counter.
func BlockCountKey() []byte {
	return KeyPrefixBlockCount
}

// BuildCommitmentID derives the deterministic commitment identifier from the
// submitter address, CID and block height. Fields are length-prefixed before
// hashing so that no concatenation ambiguity exists.
func BuildCommitmentID(submitter, cid string, height int64) string {
	h := sha256.New()
	writeLPString(h, submitter)
	writeLPString(h, cid)
	var heightBz [8]byte
	binary.BigEndian.PutUint64(heightBz[:], uint64(height))
	h.Write(heightBz[:])
	return hex.EncodeToString(h.Sum(nil))
}

func writeLPString(h interface{ Write([]byte) (int, error) }, s string) {
	h.Write([]byte{byte(len(s))})
	h.Write([]byte(s))
}
