//go:build integration

// Package test is the service's integration tests: the service started alone as its own process, with its engine,
// through the harness, and called over certificates the run made for the test.
package test

import (
	"context"
	"net"
	"os"
	"syscall"
	"testing"
	"time"

	"github.com/zazzcode/VCX-go/internal/labconfig"
	"github.com/zazzcode/VCX-go/internal/labtest"
	"github.com/zazzcode/VCX-go/internal/labtls"
	"github.com/zazzcode/VCX-go/internal/launcher"
)

// The service's one setting of its own, as cmd/accounts reads it.
const engineVar = "MONGODB_ADDRESS"

// service is the service as its tests start it: its main package, given the address of its engine by its own setting.
func service() labtest.Service {
	return labtest.Service{
		Name: labtls.Accounts, Dir: "accounts", Main: "./cmd/accounts", Engine: launcher.MongoDB,
		Settings: func(address string) labconfig.Values { return labconfig.Values{engineVar: address} },
	}
}

// A running is the service under test: the harness, and the temporary folder of the test, which the run writes in.
type running struct {
	*labtest.Harness
	folder string
	open   bool
}

// start starts the service, in a temporary folder of the test's own: empty before the start, and proven empty after the
// close by closed. A test ends with closed; should it end before, the test's own end closes what it left.
func start(t *testing.T) *running {
	t.Helper()
	folder := ownFolder(t)
	holdsNothing(t, folder, "before the start")
	h, err := labtest.Start(t.Context(), service(), labtest.Options{})
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	r := &running{Harness: h, folder: folder, open: true}
	t.Cleanup(func() {
		if !r.open {
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if err := r.Close(ctx); err != nil {
			t.Errorf("the test's end closed the service and got %v", err)
		}
	})
	return r
}

// closed closes the harness and proves the clean stop, the lab's own: the service ends when it is told, within twenty
// seconds; its process is gone; the engine no longer listens; and the test's temporary folder is empty again, the run's
// directories and every certificate file gone.
func (r *running) closed(t *testing.T) {
	t.Helper()
	pid, engine := r.Pid(), r.Engine()
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	err := r.Close(ctx)
	r.open = false
	if err != nil {
		t.Fatalf("Close: %v", err)
	}
	if alive(pid) {
		t.Errorf("the service, pid %d, is running after the close", pid)
	}
	if listens(t, engine) {
		t.Errorf("the engine still listens on %s after the close", engine)
	}
	holdsNothing(t, r.folder, "after the close")
}

// ownFolder makes an empty temporary folder of the test's own and makes it the temporary folder of the test: TMPDIR is
// it from here to the test's end, and os.TempDir() reads TMPDIR at each call, in this process and in each one it
// starts. The run's directories are made there and nowhere else, so what the test reads at its close is its own, and no
// directory of another run on the same machine can make it red.
func ownFolder(t *testing.T) string {
	t.Helper()
	folder, err := os.MkdirTemp("", "lab-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(folder) })
	t.Setenv("TMPDIR", folder)
	if os.TempDir() != folder {
		t.Fatalf("the temporary folder is %s, not the test's folder %s", os.TempDir(), folder)
	}
	return folder
}

// holdsNothing fails the test when the folder holds an entry, naming what it holds.
func holdsNothing(t *testing.T, folder, when string) {
	t.Helper()
	entries, err := os.ReadDir(folder)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) == 0 {
		return
	}
	found := make([]string, len(entries))
	for i, one := range entries {
		found[i] = one.Name()
	}
	t.Errorf("%s the test's temporary folder holds %q", when, found)
}

// alive says whether a process is running.
func alive(pid int) bool {
	return syscall.Kill(pid, 0) == nil
}

// listens says whether something accepts a connection on the address.
func listens(t *testing.T, address string) bool {
	t.Helper()
	dialer := net.Dialer{Timeout: 2 * time.Second}
	conn, err := dialer.DialContext(t.Context(), "tcp", address)
	if err != nil {
		return false
	}
	return conn.Close() == nil
}

// reachedElsewhere tries the port on every address of this machine that is not the loopback's, and lists those that
// reach it.
func reachedElsewhere(t *testing.T, port string) []string {
	t.Helper()
	addresses, err := net.InterfaceAddrs()
	if err != nil {
		t.Fatal(err)
	}
	var reached []string
	for _, one := range addresses {
		ipnet, ok := one.(*net.IPNet)
		if !ok || ipnet.IP.IsLoopback() {
			continue
		}
		address := net.JoinHostPort(ipnet.IP.String(), port)
		dialer := net.Dialer{Timeout: 300 * time.Millisecond}
		if conn, err := dialer.Dial("tcp", address); err == nil {
			_ = conn.Close()
			reached = append(reached, address)
		}
	}
	return reached
}
