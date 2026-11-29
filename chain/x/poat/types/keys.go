// Package types defines the core types for the x/poat (Proof-of-Activity) module.
//
// PoAT is designed to accept abstract activity proofs that verify meaningful
// contribution without revealing identity.  The on-chain record contains
// ONLY a commitment reference (content hash / CID) — raw activity data is
// NEVER stored here.
package types

const (
	// ModuleName is the canonical name used for store keys, router keys, etc.
	ModuleName = "poat"

	// StoreKey is the KV store key for the PoAT module.
	StoreKey = ModuleName

	// RouterKey is the message routing key.
	RouterKey = ModuleName

	// QuerierRoute is the querier route key.
	QuerierRoute = ModuleName

	// TStoreKey is the transient store key holding per-block proof counters.
	// Transient stores are discarded at commit, so the counter never leaks
	// into persisted state and a failed DeliverTx rolls back its increment.
	TStoreKey = ModuleName + "-block"
)

var (
	// KeyPrefixProof is the prefix for activity proof records.
	KeyPrefixProof = []byte{0x01}

	// KeyPrefixProofBySubmitter is a secondary index (submitter → proof IDs).
	KeyPrefixProofBySubmitter = []byte{0x02}

	// KeyPrefixParams is the prefix under which module params are persisted.
	KeyPrefixParams = []byte{0x03}

	// KeyPrefixBlockCount is the transient-store key for the per-block counter.
	KeyPrefixBlockCount = []byte{0x04}
)

// ActivityProofKey returns the store key for a given proof ID.
func ActivityProofKey(proofID string) []byte {
	return append(KeyPrefixProof, []byte(proofID)...)
}

// ActivityProofBySubmitterKey builds the (submitter, proofID) index key. The
// submitter is length-prefixed so composite keys stay unambiguous.
func ActivityProofBySubmitterKey(submitter, proofID string) []byte {
	key := KeyPrefixProofBySubmitter
	key = append(key, byte(len(submitter)))
	key = append(key, []byte(submitter)...)
	return append(key, []byte(proofID)...)
}

// ParamsKey returns the store key under which module params are persisted.
func ParamsKey() []byte {
	return KeyPrefixParams
}

// BlockCountKey returns the transient-store key for the per-block counter.
func BlockCountKey() []byte {
	return KeyPrefixBlockCount
}
