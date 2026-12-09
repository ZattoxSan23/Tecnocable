package password

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

const (
	timeCost    uint32 = 1
	memoryCost  uint32 = 64 * 1024
	parallelism uint8  = 2
	keyLength   uint32 = 32
)

func Hash(raw string) (string, error) {
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("generate password salt: %w", err)
	}
	key := argon2.IDKey([]byte(raw), salt, timeCost, memoryCost, parallelism, keyLength)
	return "$argon2id$v=19$m=65536,t=1,p=2$" + base64.RawStdEncoding.EncodeToString(salt) + "$" + base64.RawStdEncoding.EncodeToString(key), nil
}

func Verify(encoded, raw string) bool {
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[1] != "argon2id" || parts[2] != "v=19" || parts[3] != "m=65536,t=1,p=2" {
		return false
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return false
	}
	want, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil || len(want) != int(keyLength) {
		return false
	}
	got := argon2.IDKey([]byte(raw), salt, timeCost, memoryCost, parallelism, keyLength)
	return subtle.ConstantTimeCompare(got, want) == 1
}

type Verifier struct{}

func (Verifier) VerifyPassword(encoded, raw string) bool { return Verify(encoded, raw) }

type Hasher struct{}

func (Hasher) HashPassword(raw string) (string, error) { return Hash(raw) }
