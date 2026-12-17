// key-only: trading/test/scenarios/helpers_test.go

//go:build integration

// Package scenarios holds the exploit tests of the service's rows: one a row, each starting the service alone in the
// mode its half names, by the variable the process reads. The package is the key's alone, and the publication removes
// it whole.
package scenarios

import (
	"context"
	"net"
	"syscall"
	"testing"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/zazzcode/VCX-go/internal/labconfig"
	"github.com/zazzcode/VCX-go/internal/labconfig/labmode"
	"github.com/zazzcode/VCX-go/internal/labdata"
	"github.com/zazzcode/VCX-go/internal/labtest"
	"github.com/zazzcode/VCX-go/internal/labtls"
	"github.com/zazzcode/VCX-go/internal/launcher"
)

// The service's one setting of its own, as cmd/trading reads it.
const engineVar = "MYSQL_ADDRESS"

// service is the service as its tests start it: its main package, given the address of its engine by its own setting.
func service() labtest.Service {
	return labtest.Service{
		Name: labtls.Trading, Dir: "trading", Main: "./cmd/trading", Engine: launcher.MySQL,
		Settings: func(address string) labconfig.Values { return labconfig.Values{engineVar: address} },
	}
}

// A running is the service under test: the harness, and the temporary folder of the test, which the run writes in.
type running struct {
	*labtest.Harness
	folder string
	open   bool
}

// start starts the service in the mode named, in a temporary folder of the test's own: empty before the start, and
// proven empty after the close by closed. The variable is set for this process and so for the process the harness
// starts, which reads it at its start. A test that sets it is never parallel.
func start(t *testing.T, mode string) *running {
	t.Helper()
	t.Setenv(labmode.Var, mode)
	folder := labtest.OwnFolder(t)
	labtest.HoldsNothing(t, folder, "before the start")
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
// seconds; its process is gone; the engine no longer listens; and the test's temporary folder is empty again.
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
	labtest.HoldsNothing(t, r.folder, "after the close")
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

// asUser is a context that carries one of the fake users' token, of the role named.
func asUser(t *testing.T, h *running, userID string) context.Context {
	t.Helper()
	user, ok := labdata.ByID(userID)
	if !ok {
		t.Fatalf("no fake user %s", userID)
	}
	ctx, err := h.AsUser(t.Context(), user.ID, string(user.Role))
	if err != nil {
		t.Fatalf("the token of %s: %v", userID, err)
	}
	return ctx
}

// asAdmin is a context that carries the administrator's token.
func asAdmin(t *testing.T, h *running) context.Context {
	t.Helper()
	ctx, err := h.AsUser(t.Context(), "u-admin", string(labdata.RoleAdmin))
	if err != nil {
		t.Fatalf("the token of the administrator: %v", err)
	}
	return ctx
}

// refused fails unless the error is the refusal named.
func refused(t *testing.T, err error, code codes.Code, where string) {
	t.Helper()
	if status.Code(err) != code {
		t.Fatalf("%s answered %v, and not %s", where, err, code)
	}
}
