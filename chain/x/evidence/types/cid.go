package types

import (
	"encoding/base32"
	"encoding/binary"
	"encoding/hex"
	"strings"
)

// base32Lower is the RFC 4648 base32 alphabet as used by multibase 'b'.
var base32Lower = base32.NewEncoding("abcdefghijklmnopqrstuvwxyz234567").WithPadding(base32.NoPadding)

// CIDv1 validation constants.
//
// Only a deliberately narrow CID profile is accepted so that commitment
// identifiers stay deterministic and uniformly verifiable:
//   - multibase: base32 lower ('b' prefix, RFC 4648 alphabet, no padding)
//   - version: 1
//   - codec: raw (0x55), dag-pb (0x70) or dag-cbor (0x71)
//   - multihash: sha2-256 (0x12) with a 32-byte digest
const (
	cidMultibaseBase32Lower = 'b'
	cidVersion1             = 0x01

	codecRaw     = 0x55
	codecDagPB   = 0x70
	codecDagCBOR = 0x71

	multihashSHA2256 = 0x12
	multihashLen32   = 0x20

	sha256HexLen = 64
)

var allowedCIDCodecs = map[uint64]struct{}{
	codecRaw:     {},
	codecDagPB:   {},
	codecDagCBOR: {},
}

// ValidateCIDv1 checks that cid is a well-formed CIDv1 string in the
// supported profile (base32 lower, sha2-256 multihash, 32-byte digest).
//
// No third-party multiformats dependency is introduced: the profile is
// small enough to parse deterministically with the standard library.
func ValidateCIDv1(cid string) error {
	if len(cid) < 2 || cid[0] != cidMultibaseBase32Lower {
		return ErrInvalidCID
	}
	// RFC 4648 base32 without padding; the multibase 'b' alphabet is lowercase.
	raw, err := decodeBase32NoPad(cid[1:])
	if err != nil {
		return ErrInvalidCID
	}
	version, n, err := readUvarint(raw, 0)
	if err != nil || version != cidVersion1 {
		return ErrInvalidCID
	}
	codec, n, err := readUvarint(raw, n)
	if err != nil {
		return ErrInvalidCID
	}
	if _, ok := allowedCIDCodecs[codec]; !ok {
		return ErrInvalidCID
	}
	hashCode, n, err := readUvarint(raw, n)
	if err != nil {
		return ErrInvalidCID
	}
	if hashCode != multihashSHA2256 {
		return ErrInvalidCID
	}
	digestLen, n, err := readUvarint(raw, n)
	if err != nil || digestLen != multihashLen32 {
		return ErrInvalidCID
	}
	if len(raw)-n != int(digestLen) {
		return ErrInvalidCID
	}
	return nil
}

// decodeBase32NoPad decodes an RFC 4648 base32 string (lowercase, no padding).
func decodeBase32NoPad(s string) ([]byte, error) {
	if s == "" {
		return nil, ErrInvalidCID
	}
	out := make([]byte, base32Lower.DecodedLen(len(s)))
	decoded, err := base32Lower.Decode(out, []byte(s))
	if err != nil {
		return nil, ErrInvalidCID
	}
	return out[:decoded], nil
}

// readUvarint reads an unsigned LEB128 varint from data starting at offset i.
func readUvarint(data []byte, i int) (uint64, int, error) {
	if i >= len(data) {
		return 0, i, ErrInvalidCID
	}
	v, n := binary.Uvarint(data[i:])
	if n <= 0 {
		return 0, i, ErrInvalidCID
	}
	return v, i + n, nil
}

// ValidateHashHex checks that s is a lowercase hex-encoded 32-byte value.
func ValidateHashHex(s string) error {
	if len(s) != sha256HexLen {
		return ErrInvalidHash
	}
	if _, err := hex.DecodeString(s); err != nil {
		return ErrInvalidHash
	}
	if s != strings.ToLower(s) {
		return ErrInvalidHash
	}
	return nil
}

// ValidateEvidenceType checks the allowed evidence-type identifier format.
// Identifiers are short lowercase tokens restricted to [a-z0-9_-] so that
// they remain stable index keys and cannot carry free text on-chain.
func ValidateEvidenceType(t string) error {
	if t == "" || len(t) > maxEvidenceTypeLen {
		return ErrInvalidEvidenceType
	}
	for _, r := range t {
		switch {
		case r >= 'a' && r <= 'z':
		case r >= '0' && r <= '9':
		case r == '-' || r == '_':
		default:
			return ErrInvalidEvidenceType
		}
	}
	return nil
}

// IsEvidenceTypeAllowed reports whether the evidence type is permitted by
// params. An empty allow-list permits every well-formed type.
func IsEvidenceTypeAllowed(params Params, evidenceType string) bool {
	if len(params.AllowedEvidenceTypes) == 0 {
		return true
	}
	for _, allowed := range params.AllowedEvidenceTypes {
		if allowed == evidenceType {
			return true
		}
	}
	return false
}

const maxEvidenceTypeLen = 64
