package api

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"fmt"
)

// sealedLength is the least a sealed value holds: a nonce and one sealed byte.
const sealedLength = 12 + 16

// A sealingKey seals a webhook secret for the store and opens it again. The key is made at the start, in memory, and
// no sealed value leaves the process: what the store keeps is sealed under it, and what a delivery signs with is
// opened by it. A secret is sealed under the nonce named for it, and opens only under this key.
type sealingKey struct {
	aead cipher.AEAD
}

// newSealingKey makes the key of the run: AES-256-GCM under a random key no other run holds.
func newSealingKey() (*sealingKey, error) {
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		return nil, fmt.Errorf("notifications: the sealing key: %w", err)
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("notifications: the sealing key: %w", err)
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("notifications: the sealing key: %w", err)
	}
	return &sealingKey{aead: aead}, nil
}

// Seal seals the secret under the nonce given, and answers it as the store keeps it: the nonce and the sealed value
// together, as base64. The nonce is the caller's to choose, and the answer opens only under this key.
func (k *sealingKey) Seal(nonce []byte, secret string) (string, error) {
	if len(nonce) != k.aead.NonceSize() {
		return "", fmt.Errorf("notifications: a nonce of %d bytes, where the seal takes %d", len(nonce), k.aead.NonceSize())
	}
	sealed := k.aead.Seal(nil, nonce, []byte(secret), nil)
	return base64.StdEncoding.EncodeToString(append(append([]byte{}, nonce...), sealed...)), nil
}

// Open is the secret a sealed value holds, or nil when the value is absent or does not open: a delivery signs with
// what it reads and nothing more.
func (k *sealingKey) Open(sealed sql.NullString) []byte {
	if !sealed.Valid || sealed.String == "" {
		return nil
	}
	value, err := base64.StdEncoding.DecodeString(sealed.String)
	if err != nil || len(value) < sealedLength {
		return nil
	}
	at := len(value) - k.aead.Overhead()
	secret, err := k.aead.Open(nil, value[:12], value[at:], nil)
	if err != nil {
		return nil
	}
	return secret
}
