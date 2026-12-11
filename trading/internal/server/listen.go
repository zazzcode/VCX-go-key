package server

import (
	"fmt"
	"net"
	"strconv"

	"github.com/zazzcode/VCX-go/internal/labconfig"
)

// Listen opens the service's listener: the loopback alone, at the port given, and nowhere else. The TLS of what it
// accepts is the server's, which New builds from the run's material, so that the caller's certificate reaches every
// interceptor.
func Listen(port int) (net.Listener, error) {
	listener, err := net.Listen("tcp", net.JoinHostPort(labconfig.Loopback, strconv.Itoa(port)))
	if err != nil {
		return nil, fmt.Errorf("listening on %s, port %d: %w", labconfig.Loopback, port, err)
	}
	return listener, nil
}
