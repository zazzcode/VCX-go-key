// Package passwords writes and reads the hashes the users' records hold. A hash the service writes is scrypt, with a
// salt of its own; a hash the oldest records hold is the SHA-1 form, which a sign-in still reads, so a record the first
// lab wrote keeps working.
package passwords

import (
	"crypto/rand"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"

	"golang.org/x/crypto/scrypt"
)

// The parameters of the scrypt hash the service writes.
const (
	scryptN = 16384
	scryptR = 8
	scryptP = 1
	keyLen  = 32
	saltLen = 16
)

// theFixedSalt is what the salt of the fake data's hashes is made of: the run's own word before the user's identifier.
const theFixedSalt = "vcx-accounts:"

// Hash writes a scrypt hash of the password with the salt given: scrypt$N$r$p$salt$hash, each half as hex.
func Hash(password string, salt []byte) string {
	key, err := scrypt.Key([]byte(password), salt, scryptN, scryptR, scryptP, keyLen)
	if err != nil {
		// The parameters are the package's own and the salt is one the package made: there is no input to fail.
		panic(fmt.Sprintf("passwords: the hash: %v", err))
	}
	return fmt.Sprintf("scrypt$%d$%d$%d$%s$%s", scryptN, scryptR, scryptP, hex.EncodeToString(salt), hex.EncodeToString(key))
}

// NewSalt answers a fresh salt.
func NewSalt() []byte {
	salt := make([]byte, saltLen)
	if _, err := rand.Read(salt); err != nil {
		panic(fmt.Sprintf("passwords: a salt: %v", err))
	}
	return salt
}

// FixedSalt answers the salt the fake data hashes with: fixed per user, so every run seeds identical records.
func FixedSalt(user string) []byte {
	sum := sha256.Sum256([]byte(theFixedSalt + user))
	return sum[:saltLen]
}

// Verify says whether the password is the one the stored hash holds: a scrypt hash the service writes, or the SHA-1
// form the oldest records hold. A hash of neither form holds nothing.
func Verify(password, stored string) bool {
	if sum, ok := strings.CutPrefix(stored, "$sha1$"); ok {
		want := sha1.Sum([]byte(password))
		return subtle.ConstantTimeCompare([]byte(hex.EncodeToString(want[:])), []byte(sum)) == 1
	}
	parts := strings.Split(stored, "$")
	if len(parts) != 6 || parts[0] != "scrypt" {
		return false
	}
	n, errN := strconv.Atoi(parts[1])
	r, errR := strconv.Atoi(parts[2])
	p, errP := strconv.Atoi(parts[3])
	salt, errS := hex.DecodeString(parts[4])
	want, errW := hex.DecodeString(parts[5])
	if errN != nil || errR != nil || errP != nil || errS != nil || errW != nil {
		return false
	}
	key, err := scrypt.Key([]byte(password), salt, n, r, p, len(want))
	if err != nil {
		return false
	}
	return subtle.ConstantTimeCompare(key, want) == 1
}

// LegacyHash writes the hash of the password in the form the oldest records hold: $sha1$ and the sum as hex.
func LegacyHash(password string) string {
	sum := sha1.Sum([]byte(password))
	return "$sha1$" + hex.EncodeToString(sum[:])
}
