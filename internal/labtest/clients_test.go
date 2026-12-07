package labtest

import (
	"context"
	"errors"
	"os"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/zazzcode/VCX-go/internal/labtls"
	"github.com/zazzcode/VCX-go/internal/launcher"
	commonv1 "github.com/zazzcode/VCX-go/proto/common/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/status"
)

// TestTheHarnessHandsTheTestItsCallers proves the three ways a test calls a service, on the stand-in's caller table:
// the gateway's certificate with the run's token is answered, and without the token is refused; the tool's is refused
// PermissionDenied by the table, the token notwithstanding; and a caller without any certificate fails, since the
// handshake's refusal follows its first message.
func TestTheHarnessHandsTheTestItsCallers(t *testing.T) {
	h := started(t)
	lab := commonv1.NewLabClient(h.Gateway())
	answer, err := lab.Health(h.AsGateway(t.Context()), &commonv1.HealthRequest{})
	if err != nil {
		t.Fatalf("the gateway's call to Lab/Health: %v", err)
	}
	if len(answer.Entries) != 1 || answer.Entries[0].GetName() != "accounts" ||
		answer.Entries[0].GetStatus() != commonv1.ServingStatus_SERVING_STATUS_SERVING {
		t.Errorf("Lab/Health answers %v, not that the stand-in serves and holds no store", answer.Entries)
	}

	// The gateway's certificate alone does not make the call the gateway's: the method asks for the run's token.
	_, err = lab.Health(t.Context(), &commonv1.HealthRequest{})
	if code := status.Code(err); code != codes.PermissionDenied {
		t.Errorf("the gateway's call without the token is refused with %s, not PermissionDenied", code)
	}
	// The tool is a stranger with a valid certificate: the handshake admits it, the table refuses it, on both services;
	// and the run's token in its hand changes nothing, since the table reads the certificate.
	for name, call := range map[string]func() error{
		"Lab/Health": func() error {
			_, err := commonv1.NewLabClient(h.Tool()).Health(h.AsGateway(t.Context()), &commonv1.HealthRequest{})
			return err
		},
		"Health/Check": func() error {
			_, err := grpc_health_v1.NewHealthClient(h.Tool()).Check(t.Context(), &grpc_health_v1.HealthCheckRequest{})
			return err
		},
	} {
		if code := status.Code(call()); code != codes.PermissionDenied {
			t.Errorf("the tool's call to %s is refused with %s, not PermissionDenied", name, code)
		}
	}

	// Without a certificate a call fails; and the raw connection, whose handshake ends, is refused when it speaks:
	// the error is the server's, not a deadline's.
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
		t.Errorf("the refusal of a connection without a certificate took %s: it is the deadline's, not the server's", took)
	}
	_ = conn.Close()
}

// TestTheHarnessRestartsAServiceWhoseStopWasDeclared: the test declares that it expects the stop, ends the service as
// a scenario would, and the harness starts it again on the same address; the declaration is spent by the restart.
func TestTheHarnessRestartsAServiceWhoseStopWasDeclared(t *testing.T) {
	h := started(t)
	// The outbound record is the harness's and not the launch's: what was dialed before the restart is in it after.
	callsTheService(t, h)
	dialed := h.record.Dialed()
	addr, first := h.Addr(), h.Pid()
	h.ExpectStop()
	if err := syscall.Kill(first, syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	if err := h.Restart(t.Context()); err != nil {
		t.Fatalf("Restart: %v", err)
	}
	second := h.Pid()
	if second == first || !alive(second) {
		t.Fatalf("after the restart the service is pid %d, the first being %d: %t running", second, first, alive(second))
	}
	if alive(first) {
		t.Errorf("the service before the restart, pid %d, is still running", first)
	}
	if h.Addr() != addr {
		t.Errorf("after the restart the service listens on %s, not on %s", h.Addr(), addr)
	}
	// It serves again, to the probe and to a client made again.
	probe, err := h.connect(labtls.Launcher)
	if err != nil {
		t.Fatal(err)
	}
	defer probe.Close()
	answer, err := grpc_health_v1.NewHealthClient(probe).Check(t.Context(), &grpc_health_v1.HealthCheckRequest{})
	if err != nil || answer.Status != grpc_health_v1.HealthCheckResponse_SERVING {
		t.Errorf("after the restart the service does not answer SERVING: %v, %v", answer, err)
	}
	if _, err := commonv1.NewLabClient(h.Gateway()).Health(h.AsGateway(t.Context()), &commonv1.HealthRequest{}); err != nil {
		t.Errorf("after the restart the gateway's client, made again, is not answered: %v", err)
	}
	if err := h.Restart(t.Context()); err == nil || !strings.Contains(err.Error(), "declared no stop") {
		t.Errorf("a second restart, with no stop declared, answered %v", err)
	}
	if h.Pid() != second {
		t.Errorf("the refused restart changed the service: pid %d, not %d", h.Pid(), second)
	}
	if err := h.Close(t.Context()); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if got := h.record.Dialed(); len(got) <= len(dialed) || !slices.Equal(got[:len(dialed)], dialed) {
		t.Errorf("after the restart the outbound record holds %d dials and was looked for to begin with the %d made before it: %q, %q", len(got), len(dialed), got, dialed)
	}
	holdsTheLoopbackAlone(t, h)
}

// TestACloseNamesAServiceThatEndedAndWhoseStopWasNotDeclared: an end nobody declared is not taken quietly. The close
// says which service ended, with ErrEnded; and what it started is stopped and removed all the same.
func TestACloseNamesAServiceThatEndedAndWhoseStopWasNotDeclared(t *testing.T) {
	before := dirs(t)
	h := started(t)
	pid, dir := h.Pid(), h.dir
	if err := syscall.Kill(pid, syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	for range 500 {
		if !alive(pid) {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if err := h.Restart(t.Context()); err == nil || !strings.Contains(err.Error(), "declared no stop") {
		t.Errorf("a restart, with no stop declared, answered %v", err)
	}
	err := h.Close(t.Context())
	if !errors.Is(err, launcher.ErrEnded) || !strings.Contains(err.Error(), "accounts") {
		t.Errorf("the close does not name the service that ended with ErrEnded: %v", err)
	}
	if alive(pid) {
		t.Errorf("the service, pid %d, is running after the close", pid)
	}
	if _, err := os.Stat(dir); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the harness's directory %s is there after the close", dir)
	}
	if have := dirs(t); strings.Join(have, "\n") != strings.Join(before, "\n") {
		t.Errorf("after the close the temporary directory holds %q, and held %q before", have, before)
	}
}

// started is a harness on the stand-in, with no engine, closed at the test's end should the test not close it.
func started(t *testing.T) *Harness {
	t.Helper()
	h, err := Start(t.Context(), standIn(""), Options{})
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if err := h.Close(ctx); err != nil {
			t.Errorf("the test's end closed the harness and got %v", err)
		}
	})
	return h
}
