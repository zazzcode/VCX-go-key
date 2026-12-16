// key-only: internal/labconfig/refused_test.go

package labconfig_test

import (
	"strings"
	"testing"

	"github.com/zazzcode/VCX-go/internal/labconfig"
)

// shortSecret is shorter than the least length a run accepts, carrying the lab's harmless marker.
var shortSecret = "zazzles-lab-marker"

func TestLoadRefusesMissingSecret(t *testing.T) {
	// Loading without JWT_SECRET returns an error naming JWT_SECRET;
	// a JWT_SECRET shorter than 32 bytes returns an error naming its length.
	cases := []struct {
		name   string
		values labconfig.Values
		named  []string // each of these is in the error
		secret string   // and this value is not: an error carries no secret
	}{
		{"neither secret", labconfig.Values{}, []string{"JWT_SECRET", "INTERNAL_SERVICE_TOKEN"}, ""},
		{"no JWT_SECRET", labconfig.Values{"INTERNAL_SERVICE_TOKEN": longSecret}, []string{"JWT_SECRET"}, longSecret},
		{"no INTERNAL_SERVICE_TOKEN", labconfig.Values{"JWT_SECRET": longSecret}, []string{"INTERNAL_SERVICE_TOKEN"}, longSecret},
		{"a short JWT_SECRET", labconfig.Values{"JWT_SECRET": shortSecret, "INTERNAL_SERVICE_TOKEN": longSecret},
			[]string{"JWT_SECRET", "18"}, shortSecret},
		{"a short INTERNAL_SERVICE_TOKEN", labconfig.Values{"JWT_SECRET": longSecret, "INTERNAL_SERVICE_TOKEN": shortSecret},
			[]string{"INTERNAL_SERVICE_TOKEN", "18"}, shortSecret},
		{"both short", labconfig.Values{"JWT_SECRET": shortSecret, "INTERNAL_SERVICE_TOKEN": shortSecret},
			[]string{"JWT_SECRET", "INTERNAL_SERVICE_TOKEN", "18"}, shortSecret},
		{"an empty JWT_SECRET", labconfig.Values{"JWT_SECRET": "", "INTERNAL_SERVICE_TOKEN": longSecret}, []string{"JWT_SECRET"}, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			cfg, err := labconfig.Load(c.values)
			if err == nil {
				t.Fatalf("Load answered %#v and no error", cfg)
			}
			if cfg != nil {
				t.Errorf("a refused load answers a configuration")
			}
			for _, want := range c.named {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("the error does not name %s: %v", want, err)
				}
			}
			if c.secret != "" && strings.Contains(err.Error(), c.secret) {
				t.Errorf("the error carries a secret's value: %v", err)
			}
		})
	}

	cfg, err := labconfig.Load(labconfig.Values{"JWT_SECRET": longSecret, "INTERNAL_SERVICE_TOKEN": longSecret})
	if err != nil {
		t.Fatalf("Load refused two secrets of 32 bytes: %v", err)
	}
	if string(cfg.JWTSecret) != longSecret || string(cfg.InternalToken) != longSecret {
		t.Errorf("the configuration does not hold the secrets it was given")
	}
	// 32 bytes is the least: one byte fewer is refused, on either secret.
	for _, name := range []string{"JWT_SECRET", "INTERNAL_SERVICE_TOKEN"} {
		values := labconfig.Values{"JWT_SECRET": longSecret, "INTERNAL_SERVICE_TOKEN": longSecret}
		values[name] = strings.Repeat("s", 31)
		if _, err := labconfig.Load(values); err == nil || !strings.Contains(err.Error(), name) || !strings.Contains(err.Error(), "31") {
			t.Errorf("%s of 31 bytes: the error names neither it nor its length: %v", name, err)
		}
	}
}

func TestLoadRefusesABadPort(t *testing.T) {
	secrets := labconfig.Values{"JWT_SECRET": longSecret, "INTERNAL_SERVICE_TOKEN": longSecret, "TRADING_PORT": "0"}
	if cfg, err := labconfig.Load(secrets); err == nil || cfg != nil || !strings.Contains(err.Error(), "TRADING_PORT") {
		t.Errorf("Load answered %v and %v for a port that is not one", cfg, err)
	}
}
