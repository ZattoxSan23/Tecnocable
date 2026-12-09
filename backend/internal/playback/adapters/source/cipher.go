package source

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"fmt"
	"io"
)

type Cipher struct{ aead cipher.AEAD }

func NewCipher(secret string) Cipher {
	key := sha256.Sum256([]byte(secret))
	block, err := aes.NewCipher(key[:])
	if err != nil {
		panic(err)
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		panic(err)
	}
	return Cipher{aead: aead}
}

func (cipher Cipher) Encrypt(value string) ([]byte, error) {
	nonce := make([]byte, cipher.aead.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, fmt.Errorf("generate source nonce: %w", err)
	}
	return cipher.aead.Seal(nonce, nonce, []byte(value), nil), nil
}

func (cipher Cipher) Decrypt(payload []byte) (string, error) {
	if len(payload) < cipher.aead.NonceSize() {
		return "", fmt.Errorf("encrypted source is truncated")
	}
	nonce := payload[:cipher.aead.NonceSize()]
	plain, err := cipher.aead.Open(nil, nonce, payload[cipher.aead.NonceSize():], nil)
	if err != nil {
		return "", fmt.Errorf("decrypt playback source: %w", err)
	}
	return string(plain), nil
}
