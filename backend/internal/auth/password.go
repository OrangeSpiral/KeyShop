package auth

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

// Argon2id is slow and needs memory on purpose: that makes it expensive to try
// millions of passwords against a stolen table. These are the OWASP minimums,
// which also suit a small free server.
const (
	argonMemoryKiB = 19 * 1024
	argonPasses    = 2
	argonThreads   = 1
	saltBytes      = 16
	hashBytes      = 32
)

var b64 = base64.RawStdEncoding

// hashPassword returns what to store for a password, in the usual format:
//
//	$argon2id$v=19$m=19456,t=2,p=1$<salt>$<hash>
//
// The random salt makes the result different for two users with the same
// password. The settings are stored too, so changing the ones above later
// doesn't break old passwords.
func hashPassword(password string) string {
	salt := make([]byte, saltBytes)
	rand.Read(salt) // never fails: it stops the program if there is no randomness
	hash := argon2.IDKey([]byte(password), salt, argonPasses, argonMemoryKiB, argonThreads, hashBytes)
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s", argon2.Version,
		argonMemoryKiB, argonPasses, argonThreads, b64.EncodeToString(salt), b64.EncodeToString(hash))
}

// checkPassword hashes the password with the stored salt and settings, and
// reports whether the result is the same.
func checkPassword(password, stored string) (bool, error) {
	// "", "argon2id", "v=19", "m=19456,t=2,p=1", salt, hash
	parts := strings.Split(stored, "$")
	if len(parts) != 6 || parts[1] != "argon2id" || parts[2] != fmt.Sprintf("v=%d", argon2.Version) {
		return false, errors.New("stored password hash has an unknown format")
	}
	var memory, passes uint32
	var threads uint8
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &memory, &passes, &threads); err != nil {
		return false, fmt.Errorf("read hash settings: %w", err)
	}
	salt, err := b64.DecodeString(parts[4])
	if err != nil {
		return false, fmt.Errorf("read salt: %w", err)
	}
	want, err := b64.DecodeString(parts[5])
	if err != nil {
		return false, fmt.Errorf("read hash: %w", err)
	}

	got := argon2.IDKey([]byte(password), salt, passes, memory, threads, hashBytes)
	// Takes equally long wherever the first difference is, so timing says nothing.
	return subtle.ConstantTimeCompare(got, want) == 1, nil
}
