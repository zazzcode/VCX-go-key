package seed

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"fmt"
)

// The size of the pair the service makes for itself each run.
const keyBits = 2048

// NewKey makes the service's own key pair for a run: RSA, fresh from the machine's chance, and kept in memory alone.
// Nothing of it is written anywhere; the public half is what PublicKey publishes.
func NewKey() (*rsa.PrivateKey, error) {
	key, err := rsa.GenerateKey(rand.Reader, keyBits)
	if err != nil {
		return nil, fmt.Errorf("seed: the key pair: %w", err)
	}
	return key, nil
}

// PublicPEM is the public half of a key pair as PEM text.
func PublicPEM(key *rsa.PrivateKey) ([]byte, error) {
	encoded, err := x509.MarshalPKIXPublicKey(&key.PublicKey)
	if err != nil {
		return nil, fmt.Errorf("seed: the public key: %w", err)
	}
	return pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: encoded}), nil
}
