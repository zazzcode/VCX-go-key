// key-only: tests/e2e/transport_refused_test.go
//go:build e2e

package e2e

import (
	"crypto/tls"
	"testing"

	"github.com/zazzcode/VCX-go/internal/labconfig"
	"github.com/zazzcode/VCX-go/internal/labtls"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

// TestTheCertificateOfTheLauncherCallsHealthAlone: the certificate of the launcher, which the probe calls grpc.health.v1
// with, is refused PermissionDenied on each service by a method that is not of that service.
func TestTheCertificateOfTheLauncherCallsHealthAlone(t *testing.T) {
	h := start(t)
	for _, service := range []labconfig.Service{labconfig.Accounts, labconfig.Trading, labconfig.Notifications} {
		conn := h.connect(t, labtls.Launcher, service)
		err := conn.Invoke(h.asSystem(t.Context()), healthMethod, &emptypb.Empty{}, &emptypb.Empty{})
		if code := status.Code(err); code != codes.PermissionDenied {
			t.Errorf("the call of the launcher to Lab/Health on %s is refused with %s, not PermissionDenied", service, code)
		}
		_ = conn.Close()
	}
}

// TestAClientAtTLS12IsRefusedByEachListener: a client that offers TLS 1.2 at the most, under the authority of the run and
// asking for the service by name, is refused by the listener of each service: the handshake fails.
func TestAClientAtTLS12IsRefusedByEachListener(t *testing.T) {
	h := start(t)
	material, err := h.lab.Run.Material(labtls.Launcher)
	if err != nil {
		t.Fatal(err)
	}
	for _, service := range []labconfig.Service{labconfig.Accounts, labconfig.Trading, labconfig.Notifications} {
		config := labtls.ClientConfig(material, labtls.Name(service))
		config.MaxVersion = tls.VersionTLS12
		conn, err := h.dialer.DialContext(t.Context(), "tcp", h.lab.Addr(service))
		if err != nil {
			t.Fatalf("%s is not reached on %s: %v", service, h.lab.Addr(service), err)
		}
		secure := tls.Client(conn, config)
		err = secure.HandshakeContext(t.Context())
		_ = conn.Close()
		if err == nil {
			t.Errorf("a client at TLS 1.2 at the most completes the handshake with %s", service)
		}
	}
}
