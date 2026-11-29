package types

import (
	"strings"
	"testing"
)

const (
	validCID   = "bafkreihdwdcefgh4dqkjv67uzcmw7ojee6xedzdetojuzjevtenxquvyku"
	validCID2  = "bafkreiftp4wu7rulkgmslelowim6nvtemykol4f2dahhf654eyhxj7dx7u"
	validHash  = "b37f2d4fc68b519925916eb219e6d6646614e5f0ba180e72fbbc260f74fc77fd"
	upperHash  = "B37F2D4FC68B519925916EB219E6D6646614E5F0BA180E72FBBC260F74FC77FD"
	shortHash  = "b37f2d4f"
	invalidCID = "QmYwAPJzv5CZsnA625s3Xf2nemtYgPpHdWEz79ojWnPbdG"
)

func TestValidateCIDv1(t *testing.T) {
	if err := ValidateCIDv1(validCID); err != nil {
		t.Fatalf("valid CID rejected: %v", err)
	}
	if err := ValidateCIDv1(validCID2); err != nil {
		t.Fatalf("valid CID rejected: %v", err)
	}
	cases := []struct {
		name string
		cid  string
	}{
		{"empty", ""},
		{"cidv0", invalidCID},
		{"uppercase multibase", "B" + validCID[1:]},
		{"truncated digest", validCID[:len(validCID)-4]},
		{"extra digest bytes", validCID + validCID[len(validCID)-4:]},
		{"wrong prefix", "z" + validCID[1:]},
		{"not base32", "b" + strings.Repeat("0", len(validCID)-1)},
		{"plain string", "hello"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := ValidateCIDv1(tc.cid); err == nil {
				t.Fatalf("invalid CID %q accepted", tc.cid)
			}
			if err := ValidateCIDv1(tc.cid); err != ErrInvalidCID {
				t.Fatalf("got %v, want ErrInvalidCID", err)
			}
		})
	}
}

func TestValidateHashHex(t *testing.T) {
	if err := ValidateHashHex(validHash); err != nil {
		t.Fatalf("valid hash rejected: %v", err)
	}
	for _, h := range []string{upperHash, shortHash, "", validHash[:63] + "g", "0x" + validHash[2:]} {
		if err := ValidateHashHex(h); err == nil {
			t.Fatalf("invalid hash %q accepted", h)
		}
	}
}

func TestValidateEvidenceType(t *testing.T) {
	for _, ok := range []string{"activity", "credential", "humanitarian", "a", "type-2_v3"} {
		if err := ValidateEvidenceType(ok); err != nil {
			t.Fatalf("valid type %q rejected: %v", ok, err)
		}
	}
	for _, bad := range []string{"", "Activity", "has space", strings.Repeat("a", 65), "type;drop"} {
		if err := ValidateEvidenceType(bad); err == nil {
			t.Fatalf("invalid type %q accepted", bad)
		}
	}
}

func TestIsEvidenceTypeAllowed(t *testing.T) {
	params := Params{AllowedEvidenceTypes: []string{"activity"}}
	if !IsEvidenceTypeAllowed(params, "activity") {
		t.Fatal("allowed type rejected")
	}
	if IsEvidenceTypeAllowed(params, "credential") {
		t.Fatal("unlisted type allowed")
	}
	open := Params{}
	if !IsEvidenceTypeAllowed(open, "anything") {
		t.Fatal("empty allow-list must permit all types")
	}
}
