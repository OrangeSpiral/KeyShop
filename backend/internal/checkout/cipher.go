package checkout

import (
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"errors"
	"fmt"
)

// KeyCipher encrypts the product keys, so that someone who can read the
// database still can't use them.
type KeyCipher struct{ aead cipher.AEAD }

// NewKeyCipher takes the secret from KEY_ENCRYPTION_KEY: 32 random bytes in base64.
func NewKeyCipher(secret string) (KeyCipher, error) {
	// The secret itself must never end up in the error, because errors are logged.
	raw, err := base64.StdEncoding.DecodeString(secret)
	if err != nil || len(raw) != 32 {
		return KeyCipher{}, errors.New("KEY_ENCRYPTION_KEY must be 32 bytes in base64, see .env.example")
	}
	block, err := aes.NewCipher(raw)
	if err != nil {
		return KeyCipher{}, fmt.Errorf("create cipher: %w", err)
	}
	// GCM needs a different random number (nonce) for every text. This version
	// makes it itself and puts it in front of the result.
	aead, err := cipher.NewGCMWithRandomNonce(block)
	if err != nil {
		return KeyCipher{}, fmt.Errorf("create cipher: %w", err)
	}
	return KeyCipher{aead}, nil
}

// Encrypt gives a different result every time, even for the same code.
func (c KeyCipher) Encrypt(code string) []byte {
	return c.aead.Seal(nil, nil, []byte(code), nil)
}

// Decrypt fails if the data was changed or encrypted with another secret.
func (c KeyCipher) Decrypt(encrypted []byte) (string, error) {
	code, err := c.aead.Open(nil, nil, encrypted, nil)
	if err != nil {
		return "", fmt.Errorf("decrypt key: %w", err)
	}
	return string(code), nil
}
