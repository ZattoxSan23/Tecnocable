package password

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"strconv"
	"strings"

	"golang.org/x/crypto/argon2"
)

const (
	argon2Version = 19
	argon2Memory  = 64 * 1024
	argon2Time    = 3
	argon2Threads = 2
	argon2KeySize = 32
	argon2SaltLen = 16
)

type Argon2IDHasher struct{}

func NewArgon2IDHasher() Argon2IDHasher { return Argon2IDHasher{} }

func (Argon2IDHasher) Hash(pin string) (string, error) {
	salt := make([]byte, argon2SaltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("generate PIN salt: %w", err)
	}
	hash := argon2.IDKey([]byte(pin), salt, argon2Time, argon2Memory, argon2Threads, argon2KeySize)
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s", argon2Version, argon2Memory, argon2Time, argon2Threads, base64.RawStdEncoding.EncodeToString(salt), base64.RawStdEncoding.EncodeToString(hash)), nil
}

func (Argon2IDHasher) Verify(encoded, pin string) bool {
	version, memory, iterations, threads, salt, expected, ok := parse(encoded)
	if !ok || version != argon2Version || memory != argon2Memory || iterations != argon2Time || threads != argon2Threads || len(salt) != argon2SaltLen || len(expected) != argon2KeySize {
		return false
	}
	actual := argon2.IDKey([]byte(pin), salt, iterations, memory, threads, uint32(len(expected)))
	return subtle.ConstantTimeCompare(actual, expected) == 1
}

func parse(encoded string) (version int, memory, iterations uint32, threads uint8, salt, hash []byte, ok bool) {
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[0] != "" || parts[1] != "argon2id" {
		return
	}
	if !strings.HasPrefix(parts[2], "v=") {
		return
	}
	parsedVersion, err := strconv.ParseUint(strings.TrimPrefix(parts[2], "v="), 10, 32)
	if err != nil {
		return
	}
	version = int(parsedVersion)
	parameters := strings.Split(parts[3], ",")
	if len(parameters) != 3 || !strings.HasPrefix(parameters[0], "m=") || !strings.HasPrefix(parameters[1], "t=") || !strings.HasPrefix(parameters[2], "p=") {
		return
	}
	parsedMemory, memoryErr := strconv.ParseUint(strings.TrimPrefix(parameters[0], "m="), 10, 32)
	parsedIterations, iterationErr := strconv.ParseUint(strings.TrimPrefix(parameters[1], "t="), 10, 32)
	parsedThreads, threadErr := strconv.ParseUint(strings.TrimPrefix(parameters[2], "p="), 10, 8)
	if memoryErr != nil || iterationErr != nil || threadErr != nil {
		return
	}
	memory, iterations, threads = uint32(parsedMemory), uint32(parsedIterations), uint8(parsedThreads)
	if memory < 8*1024 || memory > 1024*1024 || iterations < 1 || iterations > 10 || threads < 1 || threads > 16 {
		return
	}
	if salt, err = base64.RawStdEncoding.Strict().DecodeString(parts[4]); err != nil || len(salt) < 16 || len(salt) > 64 {
		return
	}
	if hash, err = base64.RawStdEncoding.Strict().DecodeString(parts[5]); err != nil || len(hash) < 16 || len(hash) > 64 {
		return
	}
	ok = true
	return
}
