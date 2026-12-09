package source

import "testing"

func TestCipherRoundTripDoesNotStorePlainURL(t *testing.T) {
	cipher := NewCipher("separate-development-secret")
	plain := "https://video.example/live.m3u8"
	encrypted, err := cipher.Encrypt(plain)
	if err != nil {
		t.Fatalf("Encrypt() error = %v", err)
	}
	if string(encrypted) == plain {
		t.Fatal("encrypted source equals plaintext")
	}
	decrypted, err := cipher.Decrypt(encrypted)
	if err != nil {
		t.Fatalf("Decrypt() error = %v", err)
	}
	if decrypted != plain {
		t.Fatalf("Decrypt() = %q", decrypted)
	}
}
