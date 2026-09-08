package password

import "testing"

func TestArgon2IDHashesAndVerifiesPassword(t *testing.T) {
	encoded, err := Hash("correct horse battery staple")
	if err != nil {
		t.Fatalf("Hash() error = %v", err)
	}
	if !Verify(encoded, "correct horse battery staple") {
		t.Fatal("Verify() rejected the original password")
	}
	if Verify(encoded, "incorrect") {
		t.Fatal("Verify() accepted a wrong password")
	}
}
