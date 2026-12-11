package server

import (
	"net"
	"testing"

	"github.com/zazzcode/VCX-go/internal/labconfig"
)

// TestListenOpensTheLoopbackAlone: the listener Listen opens is on the loopback, at a free port, and it is closed by
// whoever opened it.
func TestListenOpensTheLoopbackAlone(t *testing.T) {
	listener, err := Listen(0)
	if err != nil {
		t.Fatalf("Listen: %v", err)
	}
	host, _, err := net.SplitHostPort(listener.Addr().String())
	if err != nil || host != labconfig.Loopback {
		t.Errorf("the listener is on %s, and not on the loopback, %s", listener.Addr(), labconfig.Loopback)
	}
	if err := listener.Close(); err != nil {
		t.Errorf("closing the listener: %v", err)
	}
}
