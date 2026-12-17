// key-only: accounts/test/scenarios/harness_test.go

//go:build integration

// Package scenarios is the key's proof of each weakness of this service: one test a row of the scenario table, the
// exploit asserted with the lab told vulnerable and the refusal and the honest use with the lab told safe. Each test
// sets the mode itself, before the service starts; no test here is parallel, and none reads the variable's default.
package scenarios

import (
	"context"
	"net"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"github.com/zazzcode/VCX-go/internal/labconfig"
	"github.com/zazzcode/VCX-go/internal/labconfig/labmode"
	"github.com/zazzcode/VCX-go/internal/labtest"
	"github.com/zazzcode/VCX-go/internal/labtls"
	"github.com/zazzcode/VCX-go/internal/launcher"
)

// The service's own settings, as cmd/accounts reads them.
const (
	engineVar    = "MONGODB_ADDRESS"
	documentsVar = "DOCUMENTS_DIR"
)

// vulnerable starts the service with the lab told vulnerable; safe starts it with the lab told safe. The variable is
// in this process's environment, and so in the service's, which the launcher starts with no environment of its own.
func vulnerable(t *testing.T) *running {
	t.Helper()
	return start(t, labmode.Vulnerable)
}

func safe(t *testing.T) *running {
	t.Helper()
	return start(t, labmode.Safe)
}

// A running is the service under test: the harness, and the temporary folder of the test, which the run writes in.
type running struct {
	*labtest.Harness
	folder    string
	documents string
	open      bool
}

// start starts the service in the mode named, in a temporary folder of the test's own: empty before the start, and
// proven empty after the close by closed. The documents live under a directory of the folder, so what an escape writes
// lands where the test can read it. A test ends with closed; should it end before, the test's own end closes what it
// left.
func start(t *testing.T, mode string) *running {
	t.Helper()
	t.Setenv(labmode.Var, mode)
	folder := labtest.OwnFolder(t)
	labtest.HoldsNothing(t, folder, "before the start")
	documents := filepath.Join(folder, "documents")
	if err := os.Mkdir(documents, 0o700); err != nil {
		t.Fatalf("the documents' directory: %v", err)
	}
	h, err := labtest.Start(t.Context(), labtest.Service{
		Name: labtls.Accounts, Dir: "accounts", Main: "./cmd/accounts", Engine: launcher.MongoDB,
		Settings: func(address string) labconfig.Values {
			return labconfig.Values{engineVar: address, documentsVar: documents}
		},
	}, labtest.Options{})
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	r := &running{Harness: h, folder: folder, documents: documents, open: true}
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

// closed closes the harness and proves the clean stop: the service ends when it is told, within twenty seconds; its
// process is gone; the engine no longer listens; and the test's temporary folder is empty again, the run's directories,
// every certificate file and every document gone.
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
	if err := os.RemoveAll(r.documents); err != nil {
		t.Fatalf("the documents' directory: %v", err)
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
