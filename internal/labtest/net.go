package labtest

import (
	"context"
	"net"
	"testing"
	"time"

	"github.com/zazzcode/VCX-go/internal/labnet"
)

// probeTimeout bounds one attempt of the loopback probe.
const probeTimeout = 300 * time.Millisecond

// ReachedElsewhere tries the port on every address of this machine that is not the loopback's, and lists those that
// reach it: a listener of the lab answers on the loopback alone, and a test reads this to prove it. The probe goes
// through internal/labnet's dialer, as every dial of the lab does, under the record of a probe of its own.
func ReachedElsewhere(tb testing.TB, port string) []string {
	tb.Helper()
	addresses, err := net.InterfaceAddrs()
	if err != nil {
		tb.Fatal(err)
	}
	var origins []labnet.Origin
	for _, one := range addresses {
		if ipnet, ok := one.(*net.IPNet); ok && !ipnet.IP.IsLoopback() {
			address := net.JoinHostPort(ipnet.IP.String(), port)
			found, err := labnet.OriginsOf(address)
			if err != nil {
				tb.Fatalf("%s is not an address and a port: %v", address, err)
			}
			origins = append(origins, found...)
		}
	}
	probe := labnet.NewRecorder().Dialer(origins...)
	var reached []string
	for _, origin := range origins {
		ctx, cancel := context.WithTimeout(tb.Context(), probeTimeout)
		conn, err := probe.DialContext(ctx, "tcp", origin.String())
		cancel()
		if err == nil {
			_ = conn.Close()
			reached = append(reached, origin.String())
		}
	}
	return reached
}
