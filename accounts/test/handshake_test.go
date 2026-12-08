//go:build integration

package test

import (
	"testing"
	"time"

	"google.golang.org/grpc/health/grpc_health_v1"
)

// TestACallWithoutACertificateFailsTheHandshake: the service takes a caller's certificate. A connection without one
// ends the handshake at the service's answer, and a call on such a connection fails.
func TestACallWithoutACertificateFailsTheHandshake(t *testing.T) {
	h := start(t)
	bare, err := h.Anonymous()
	if err != nil {
		t.Fatal(err)
	}
	defer bare.Close()
	if _, err := grpc_health_v1.NewHealthClient(bare).Check(t.Context(), &grpc_health_v1.HealthCheckRequest{}); err == nil {
		t.Errorf("a call without a certificate was answered")
	}
	conn, err := h.Dial(t.Context())
	if err != nil {
		t.Fatalf("Dial without a certificate: %v", err)
	}
	_ = conn.SetDeadline(time.Now().Add(5 * time.Second))
	_, _ = conn.Write([]byte("PRI * HTTP/2.0\r\n\r\nSM\r\n\r\n"))
	began := time.Now()
	if size, err := conn.Read(make([]byte, 16)); err == nil {
		t.Errorf("a connection without a certificate was answered, with %d bytes", size)
	} else if took := time.Since(began); took > 2*time.Second {
		t.Errorf("the end of a connection without a certificate took %s: it is the deadline's, not the server's", took)
	}
	_ = conn.Close()
	h.closed(t)
}
