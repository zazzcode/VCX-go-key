//go:build integration

// Package test is the service's integration tests: the service started alone as its own process, with its engine,
// through the harness, and called over certificates the run made for the test.
package test

import (
	"context"
	"net"
	"os"
	"path/filepath"
	"slices"
	"sort"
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

// A running is the service under test: the harness, and what stood under the temporary folder before it started.
type running struct {
	*labtest.Harness
	before []string
	open   bool
}

// start starts the service. A test ends with closed; should it end before, the test's own end closes what it left.
func start(t *testing.T) *running {
	t.Helper()
	before := dirs(t)
	h, err := labtest.Start(t.Context(), service(), labtest.Options{})
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	r := &running{Harness: h, before: before, open: true}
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
// seconds; its process is gone; the engine no longer listens; the run's directory is removed; and no certificate file is
// under the temporary folder.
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
	if have := dirs(t); !slices.Equal(have, r.before) {
		t.Errorf("after the close the temporary folder holds %q, and held %q before", have, r.before)
	}
	if certificates, err := filepath.Glob(filepath.Join(os.TempDir(), "vcx-*", "tls", "*.pem")); err != nil || len(certificates) > 0 {
		t.Errorf("after the close a certificate file is under the temporary folder: %q, %v", certificates, err)
	}
}

// dirs lists what stands under the temporary folder and is named vcx-*, sorted.
func dirs(t *testing.T) []string {
	t.Helper()
	found, err := filepath.Glob(filepath.Join(os.TempDir(), "vcx-*"))
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(found)
	return found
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
