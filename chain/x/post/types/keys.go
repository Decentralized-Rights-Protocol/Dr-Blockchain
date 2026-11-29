// Package types defines the x/post (Proof-of-Status) module types.
//
// PoST represents the trust/status evolution of a participant.
// Status records are non-transferable by design — they cannot be traded
// or assigned to another address; they must be earned through verifiable
// activity.
package types

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
)

const (
	ModuleName   = "post"
	StoreKey     = ModuleName
	RouterKey    = ModuleName
	QuerierRoute = ModuleName
)

var (
	KeyPrefixStatus          = []byte{0x01}
	KeyPrefixStatusBySubject = []byte{0x02}
	KeyPrefixParams          = []byte{0x03}
)

// StatusRecordKey returns the primary store key for a record ID.
func StatusRecordKey(id string) []byte {
	return append(KeyPrefixStatus, []byte(id)...)
}

// StatusRecordBySubjectKey builds the (subject, recordID) index key. The
// subject is length-prefixed so composite keys stay unambiguous.
func StatusRecordBySubjectKey(subject, recordID string) []byte {
	key := KeyPrefixStatusBySubject
	key = append(key, byte(len(subject)))
	key = append(key, []byte(subject)...)
	return append(key, []byte(recordID)...)
}

// ParamsKey returns the store key under which module params are persisted.
func ParamsKey() []byte {
	return KeyPrefixParams
}

// BuildRecordID derives a deterministic, domain-separated record identifier
// from the issuance fields and block height, so repeated issuance in the
// same block cannot collide.
func BuildRecordID(issuer, subject, level string, height int64) string {
	h := sha256.New()
	h.Write([]byte("drp/post/v1\x00"))
	writeLP := func(s string) {
		h.Write([]byte{byte(len(s))})
		h.Write([]byte(s))
	}
	writeLP(issuer)
	writeLP(subject)
	writeLP(level)
	var heightBz [8]byte
	binary.BigEndian.PutUint64(heightBz[:], uint64(height))
	h.Write(heightBz[:])
	return hex.EncodeToString(h.Sum(nil))
}
