package labconfig

import (
	"fmt"
	"net"
)

// AssertLoopback refuses an address whose host is not the loopback address. Every listener of the lab binds 127.0.0.1
// and every client of it dials it; a process calls this on an address before it listens or dials on it, so that any
// other is refused there.
func AssertLoopback(address string) error {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return fmt.Errorf("labconfig: %q is not a host and a port: %w", address, err)
	}
	if host != Loopback {
		return fmt.Errorf("labconfig: %q is not the loopback address, %s", host, Loopback)
	}
	return nil
}
