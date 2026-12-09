package password

import (
	"strings"
	"testing"
)

func TestArgon2IDHashAndVerify(t *testing.T) {
	hasher := NewArgon2IDHasher()
	hash, err := hasher.Hash("1234")
	if err != nil {
		t.Fatalf("Hash() error = %v", err)
	}
	if !strings.HasPrefix(hash, "$argon2id$") {
		t.Fatalf("hash = %q, want Argon2id PHC encoding", hash)
	}
	if !hasher.Verify(hash, "1234") {
		t.Fatal("Verify() rejected the original PIN")
	}
	if hasher.Verify(hash, "4321") {
		t.Fatal("Verify() accepted a different PIN")
	}
}

func TestArgon2IDRejectsMalformedEncodings(t *testing.T) {
	hasher := NewArgon2IDHasher()
	for _, hash := range []string{
		"",
		"$argon2i$v=19$m=1,t=1,p=1$c2FsdA$aGFzaA",
		"$argon2id$v=19$m=bad,t=1,p=1$c2FsdA$aGFzaA",
		"$argon2id$v=19x$m=65536,t=3,p=2$c2FsdHNhbHRzYWx0c2FsdA$aGFzaGhhc2hoYXNoaGFzaGhhc2hoYXNo",
		"$argon2id$v=19$m=65536,t=3,p=2,junk$c2FsdHNhbHRzYWx0c2FsdA$aGFzaGhhc2hoYXNoaGFzaGhhc2hoYXNo",
		"$argon2id$v=19$m=1,t=1,p=1$%%%$aGFzaA",
		"$argon2id$v=16$m=1,t=1,p=1$c2FsdA$aGFzaA",
	} {
		if hasher.Verify(hash, "1234") {
			t.Fatalf("Verify(%q) = true", hash)
		}
	}
}

func TestArgon2IDRejectsPolicyDowngradeAndResourceEscalation(t *testing.T) {
	hasher := NewArgon2IDHasher()
	for _, hash := range []string{
		"$argon2id$v=19$m=8192,t=1,p=1$c2FsdHNhbHRzYWx0c2FsdA$aGFzaGhhc2hoYXNoaGFzaGhhc2hoYXNo",
		"$argon2id$v=19$m=1048576,t=10,p=16$c2FsdHNhbHRzYWx0c2FsdA$aGFzaGhhc2hoYXNoaGFzaGhhc2hoYXNo",
	} {
		if hasher.Verify(hash, "1234") {
			t.Fatalf("Verify() accepted non-policy encoding %q", hash)
		}
	}
}
