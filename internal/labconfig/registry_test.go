package labconfig_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zazzcode/VCX-go/internal/labconfig"
)

func TestRegistry(t *testing.T) {
	// With no variable set, the four addresses are the first lab's, on loopback.
	registry, err := labconfig.NewRegistry(labconfig.Values{})
	if err != nil {
		t.Fatalf("NewRegistry refused an empty environment: %v", err)
	}
	want := map[labconfig.Service]string{
		labconfig.Gateway:       "127.0.0.1:3000",
		labconfig.Accounts:      "127.0.0.1:3101",
		labconfig.Trading:       "127.0.0.1:3102",
		labconfig.Notifications: "127.0.0.1:3103",
	}
	if len(registry) != len(want) {
		t.Errorf("the registry holds %d addresses; %d are the lab's", len(registry), len(want))
	}
	services := labconfig.Services()
	if len(services) != len(want) {
		t.Errorf("Services lists %d services; %d are the lab's", len(services), len(want))
	}
	for _, service := range services {
		if _, ok := want[service]; !ok {
			t.Errorf("Services lists %q, which is not one of the lab's", service)
		}
	}
	for service, address := range want {
		if got := registry.Addr(service); got != address {
			t.Errorf("%s listens on %s; %s is the first lab's", service, got, address)
		}
	}

	// Each variable moves its own port and no other.
	registry, err = labconfig.NewRegistry(labconfig.Values{
		"GATEWAY_PORT": "4000", "ACCOUNTS_PORT": "1", "TRADING_PORT": "65535", "NOTIFICATIONS_PORT": "4103",
	})
	if err != nil {
		t.Fatalf("NewRegistry refused four ports: %v", err)
	}
	moved := map[labconfig.Service]string{
		labconfig.Gateway:       "127.0.0.1:4000",
		labconfig.Accounts:      "127.0.0.1:1",
		labconfig.Trading:       "127.0.0.1:65535",
		labconfig.Notifications: "127.0.0.1:4103",
	}
	for service, address := range moved {
		if got := registry.Addr(service); got != address {
			t.Errorf("%s listens on %s; %s was given", service, got, address)
		}
	}

	// A value that is not a port from 1 to 65535 is refused, by the variable that held it: another host most of all.
	for _, bad := range []string{"0", "-1", "65536", "3101 ", "x", "0.0.0.0:3101", "127.0.0.1:3101"} {
		if _, err := labconfig.NewRegistry(labconfig.Values{"ACCOUNTS_PORT": bad}); err == nil || !strings.Contains(err.Error(), "ACCOUNTS_PORT") {
			t.Errorf("ACCOUNTS_PORT %q: the error does not name the variable: %v", bad, err)
		}
	}
}

func TestEngineCache(t *testing.T) {
	// The variable's directory when it is set.
	dir, err := labconfig.EngineCache(labconfig.Values{labconfig.EngineCacheVar: "/tmp/vcx-engines-of-a-test"})
	if err != nil || dir != "/tmp/vcx-engines-of-a-test" {
		t.Errorf("EngineCache is %q, %v; the variable's directory was expected", dir, err)
	}
	// Under the user's cache directory when it is not.
	base, err := os.UserCacheDir()
	if err != nil {
		t.Skipf("no cache directory on this machine: %v", err)
	}
	if dir, err = labconfig.EngineCache(labconfig.Values{}); err != nil || dir != filepath.Join(base, "VCX-go", "engines") {
		t.Errorf("EngineCache is %q, %v; a directory under %s was expected", dir, err, base)
	}
}

func TestEnviron(t *testing.T) {
	// The process's environment, by name: a variable that is set is read, and one that is not is absent.
	t.Setenv("VCX_TEST_SETTING", "a value of a test")
	environ := labconfig.Environ()
	if got := environ["VCX_TEST_SETTING"]; got != "a value of a test" {
		t.Errorf("Environ reads VCX_TEST_SETTING as %q", got)
	}
	if got, ok := environ["VCX_TEST_SETTING_UNSET"]; ok {
		t.Errorf("Environ reads an unset variable as %q", got)
	}
}
