// Package labconfig reads a process's settings: the run's two secrets and the four addresses of the lab.
//
// A process is given its settings by name, as an environment gives them or as the launcher's pipe does. The launcher
// makes both secrets at every start, in memory, and hands them to each child; a process started without them is refused
// here, before it listens. No value of a secret is written, and none is put in an error.
package labconfig

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// The two secrets of a run.
const (
	JWTSecretVar     = "JWT_SECRET"
	InternalTokenVar = "INTERNAL_SERVICE_TOKEN"
)

// EngineCacheVar names the directory the engines' binaries are cached in.
const EngineCacheVar = "VCX_ENGINE_CACHE"

// MinSecret is the least length of a secret of a run, in bytes.
const MinSecret = 32

// Values are a process's settings by name.
type Values map[string]string

// Environ is the process's environment as Values.
func Environ() Values {
	v := Values{}
	for _, pair := range os.Environ() {
		name, value, _ := strings.Cut(pair, "=")
		v[name] = value
	}
	return v
}

// Config is what a process of the lab needs to start: the run's secrets and the addresses.
type Config struct {
	// JWTSecret signs and verifies the session tokens, HS256.
	JWTSecret []byte
	// InternalToken marks a call as the system's, in the x-internal-token metadata.
	InternalToken []byte
	// Registry holds the lab's four addresses.
	Registry Registry
}

// Load reads a process's settings. It refuses a process that lacks a secret or holds one shorter than MinSecret, naming
// each secret that is missing and, for a short one, its length; and a port that is not one.
func Load(v Values) (*Config, error) {
	secret, errSecret := readSecret(v, JWTSecretVar)
	token, errToken := readSecret(v, InternalTokenVar)
	if errSecret != nil || errToken != nil {
		return nil, errors.Join(errSecret, errToken)
	}
	registry, err := NewRegistry(v)
	if err != nil {
		return nil, err
	}
	return &Config{JWTSecret: secret, InternalToken: token, Registry: registry}, nil
}

// readSecret reads one secret of v: it is there, and at least MinSecret bytes.
func readSecret(v Values, name string) ([]byte, error) {
	value, ok := v[name]
	if !ok || value == "" {
		return nil, fmt.Errorf("labconfig: %s is not set", name)
	}
	if len(value) < MinSecret {
		return nil, fmt.Errorf("labconfig: %s is %d bytes; the least is %d", name, len(value), MinSecret)
	}
	return []byte(value), nil
}

// EngineCache is the directory the engines' binaries are cached in: the variable's value, or a directory under the
// user's cache directory when the variable is not set.
func EngineCache(v Values) (string, error) {
	if dir := v[EngineCacheVar]; dir != "" {
		return dir, nil
	}
	base, err := os.UserCacheDir()
	if err != nil {
		return "", fmt.Errorf("labconfig: no cache directory for the engines: %w", err)
	}
	return filepath.Join(base, "VCX-go", "engines"), nil
}
