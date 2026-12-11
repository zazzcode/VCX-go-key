package labconfig_test

import (
	"testing"

	"github.com/zazzcode/VCX-go/internal/labconfig"
)

func TestAssertLoopback(t *testing.T) {
	// The loopback address, with any port, a free one included.
	for _, address := range []string{"127.0.0.1:3101", "127.0.0.1:0", "127.0.0.1:65535"} {
		if err := labconfig.AssertLoopback(address); err != nil {
			t.Errorf("AssertLoopback refused %s: %v", address, err)
		}
	}
	// Every other host: any interface, by name, by IPv6, another address; and what is not a host and a port at all.
	// (The port is not this assertion's: a listener refuses one that is not a port.)
	for _, address := range []string{"0.0.0.0:3101", ":3101", "[::]:3101", "[::1]:3101", "localhost:3101", "192.0.2.1:3101", "127.0.0.1", ""} {
		if err := labconfig.AssertLoopback(address); err == nil {
			t.Errorf("AssertLoopback accepted %q", address)
		}
	}
}
