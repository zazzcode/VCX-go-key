package labconfig_test

import (
	"strings"
	"testing"

	"github.com/zazzcode/VCX-go/internal/labconfig"
)

// A secret of the least length a run accepts.
var longSecret = strings.Repeat("s", 32)

func TestLoadAcceptsValidSecrets(t *testing.T) {
	cfg, err := labconfig.Load(labconfig.Values{"JWT_SECRET": longSecret, "INTERNAL_SERVICE_TOKEN": longSecret})
	if err != nil {
		t.Fatalf("Load did not accept two secrets of 32 bytes: %v", err)
	}
	if string(cfg.JWTSecret) != longSecret || string(cfg.InternalToken) != longSecret {
		t.Errorf("the configuration does not hold the secrets it was given")
	}
}
