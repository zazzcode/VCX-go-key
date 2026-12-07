package labtest

import (
	"context"
	"errors"
	"net"
	"slices"
	"testing"
	"time"

	"github.com/zazzcode/VCX-go/internal/labconfig"
	"github.com/zazzcode/VCX-go/internal/labnet"
	"github.com/zazzcode/VCX-go/internal/labtls"
	commonv1 "github.com/zazzcode/VCX-go/proto/common/v1"
	"google.golang.org/grpc/health/grpc_health_v1"
)

// offLoopback is what an outbound record holds that is not the loopback's: each address dialed whose host is not
// 127.0.0.1, the lab's loopback address, which every listener of the lab binds and every client of it dials, ::1 not
// being it, as labconfig.AssertLoopback says of a dial; and each name looked up, a name being asked of a resolver the
// record cannot see. It is how the harness's tests read a record for AC14 of the foundation's specification, whose stop
// check the end-to-end suite makes its own.
func offLoopback(record *labnet.Recorder) []string {
	var off []string
	for _, name := range record.LookedUp() {
		off = append(off, "looked up "+name)
	}
	for _, address := range record.Dialed() {
		if host, _, err := net.SplitHostPort(address); err != nil || host != labconfig.Loopback {
			off = append(off, "dialed "+address)
		}
	}
	return off
}

// holdsTheLoopbackAlone fails when the harness's outbound record holds anything off the loopback, or nothing at all: a
// harness dialed its service, to wait for it to serve. It is read at the stop.
func holdsTheLoopbackAlone(t *testing.T, h *Harness) {
	t.Helper()
	if len(h.record.Dialed()) == 0 {
		t.Error("the harness's outbound record is empty")
	}
	for _, off := range offLoopback(h.record) {
		t.Errorf("the harness's outbound record holds what is not the loopback's: %s", off)
	}
}

// callsTheService makes a call by every way a test has, allowed and refused alike: the dial is in the record whether
// or not the service answers, which is the caller table's business.
func callsTheService(t *testing.T, h *Harness) {
	t.Helper()
	lab := commonv1.NewLabClient(h.Gateway())
	if _, err := lab.Health(h.AsGateway(t.Context()), &commonv1.HealthRequest{}); err != nil {
		t.Fatalf("the gateway's call to Lab/Health: %v", err)
	}
	_, _ = lab.Health(t.Context(), &commonv1.HealthRequest{})
	_, _ = commonv1.NewLabClient(h.Tool()).Health(h.AsGateway(t.Context()), &commonv1.HealthRequest{})
	probe, err := h.connect(labtls.Launcher)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := grpc_health_v1.NewHealthClient(probe).Check(t.Context(), &grpc_health_v1.HealthCheckRequest{}); err != nil {
		t.Errorf("the launcher's probe is not answered: %v", err)
	}
	_ = probe.Close()
	bare, err := h.Anonymous()
	if err != nil {
		t.Fatal(err)
	}
	_, _ = grpc_health_v1.NewHealthClient(bare).Check(t.Context(), &grpc_health_v1.HealthCheckRequest{})
	_ = bare.Close()
	if conn, err := h.Dial(t.Context()); err != nil {
		t.Errorf("Dial: %v", err)
	} else {
		_ = conn.Close()
	}
}

// TestTheHarnessesOutboundRecordHoldsTheLoopbackAloneAtTheStop: every way a test calls the service, and the probe that
// waited for it, are in the harness's outbound record. After the close the record holds the service's address on the
// loopback, as many times as it was dialed, and nothing else. The reading is proven on a record that holds a name
// looked up and one address off the loopback, each put there by a dial the lab's dialer refused before it connected.
func TestTheHarnessesOutboundRecordHoldsTheLoopbackAloneAtTheStop(t *testing.T) {
	before := dirs(t)
	h := started(t)
	callsTheService(t, h)
	pid := h.Pid()
	if err := h.Close(t.Context()); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if alive(pid) {
		t.Errorf("the service, pid %d, is running after the close", pid)
	}
	holdsTheLoopbackAlone(t, h)
	for _, address := range h.record.Dialed() {
		if address != h.Addr() {
			t.Errorf("the harness dialed %s, which is not the service's address, %s", address, h.Addr())
		}
	}
	if have := dirs(t); slices.Compare(have, before) != 0 {
		t.Errorf("after the close the temporary directory holds %q, and held %q before", have, before)
	}

	// The reading on a record that is not what it should be. The dialer is given no origin, so each dial is refused
	// before it connects, and the record holds what was asked for all the same. "localhost" is answered from the
	// machine's own hosts file: nothing is asked of a resolver off the loopback, and the name is looked up all the same.
	// What it answers is the machine's: where ::1 comes first, the dial to it is named too, ::1 not being the lab's
	// loopback address; so the two entries put there by this test are looked for, and no third one.
	record := labnet.NewRecorder()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	for _, address := range []string{net.JoinHostPort(labconfig.Loopback, "1"), "localhost:80", "203.0.113.1:80"} {
		if _, err := record.Dialer().DialContext(ctx, "tcp", address); !errors.Is(err, labnet.ErrBlocked) {
			t.Errorf("%s was not refused with ErrBlocked: %v", address, err)
		}
	}
	off := offLoopback(record)
	for _, want := range []string{"looked up localhost:80", "dialed 203.0.113.1:80"} {
		if !slices.Contains(off, want) {
			t.Errorf("a record that looked a name up and dialed one address off the loopback is read as %q, and %q is not in it", off, want)
		}
	}
}
