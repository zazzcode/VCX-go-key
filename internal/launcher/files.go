package launcher

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// fileSum is a file's SHA-256, as hex.
func fileSum(name string) (string, error) {
	file, err := os.Open(name)
	if err != nil {
		return "", err
	}
	defer file.Close()
	sum := sha256.New()
	if _, err := io.Copy(sum, file); err != nil {
		return "", err
	}
	return hex.EncodeToString(sum.Sum(nil)), nil
}

// matches says whether a file's SHA-256 is sum, and answers ErrDigest when it is not.
func matches(name, sum string) error {
	got, err := fileSum(name)
	if err != nil {
		return err
	}
	if got != sum {
		return fmt.Errorf("%w: %s hashes to %s, not %s", ErrDigest, filepath.Base(name), got, sum)
	}
	return nil
}

// theOne is the one entry of a directory an archive was unpacked into: every archive pinned holds a single directory
// at its top, whatever its name (MongoDB's for macOS are not named as their archives are).
func theOne(dir string) (string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", err
	}
	if len(entries) != 1 || !entries[0].IsDir() {
		return "", fmt.Errorf("the archive holds %d entries at its top, not one directory", len(entries))
	}
	return entries[0].Name(), nil
}
