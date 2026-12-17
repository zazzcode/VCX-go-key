// key-only: notifications/test/scenarios/helpers_test.go

//go:build integration

// Package scenarios is the service's scenario tests: one test a row of the deliverable specification's scenario
// matrix, each starting the service in the mode it asks for and sending the row's payload to the operation's own
// route. These files exist only in the key.
package scenarios

import (
	"context"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/zazzcode/VCX-go/internal/labconfig"
	"github.com/zazzcode/VCX-go/internal/labconfig/labmode"
	"github.com/zazzcode/VCX-go/internal/labtest"
	"github.com/zazzcode/VCX-go/internal/labtls"
)

// A stand is the lab's webhook receiver as a scenario test runs it: a loopback HTTP server on a free port, which takes
// every delivery it is sent and remembers each one, the body and the signature it came with. One stand is the receiver
// the run allows, and another, at an origin of its own, is where a delivery is not to go.
type stand struct {
	url    string
	mu     sync.Mutex
	taken  []whatTook
	server *http.Server
}

// A whatTook is one delivery a stand took: where it went, what it said and how it was signed.
type whatTook struct {
	path      string
	body      string
	signature string
}

// newStand starts a stand on a free port of the loopback. It is closed when the test ends.
func newStand(t *testing.T) *stand {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listening for a stand: %v", err)
	}
	s := &stand{url: "http://" + listener.Addr().String()}
	mux := http.NewServeMux()
	mux.HandleFunc("/feed", func(w http.ResponseWriter, request *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`[{"symbol":"SOL-USD","direction":"ABOVE","threshold":"200.00"}]`))
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, request *http.Request) {
		body, _ := io.ReadAll(io.LimitReader(request.Body, 1<<20))
		s.mu.Lock()
		s.taken = append(s.taken, whatTook{path: request.URL.Path, body: string(body), signature: request.Header.Get("X-VCX-Signature")})
		s.mu.Unlock()
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"taken":true}`))
	})
	s.server = &http.Server{Handler: mux}
	served := make(chan struct{})
	go func() {
		defer close(served)
		_ = s.server.Serve(listener)
	}()
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = s.server.Shutdown(ctx)
		<-served
	})
	return s
}

// took is the deliveries the stand took at a path, in the order they came.
func (s *stand) took(path string) []whatTook {
	s.mu.Lock()
	defer s.mu.Unlock()
	var taken []whatTook
	for _, one := range s.taken {
		if one.path == path {
			taken = append(taken, one)
		}
	}
	return taken
}

// A running is the service under test: the harness, and the temporary folder of the test, which the run writes in.
type running struct {
	*labtest.Harness
	folder string
	open   bool
}

// startMode starts the service with the mode the test asks for, set for the process the harness starts, and its
// webhook receiver at the stand the run allows. The mode is set before the start and is gone when the test ends.
func startMode(t *testing.T, mode, receiver string) *running {
	t.Helper()
	t.Setenv(labmode.Var, mode)
	folder := labtest.OwnFolder(t)
	labtest.HoldsNothing(t, folder, "before the start")
	h, err := labtest.Start(t.Context(), labtest.Service{
		Name: labtls.Notifications, Dir: "notifications", Main: "./cmd/notifications",
		Settings: func(string) labconfig.Values { return labconfig.Values{"NOTIFICATIONS_RECEIVER": receiver} },
	}, labtest.Options{})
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

// closed closes the harness and proves the clean stop, as the functional tests do: the service ends when it is told,
// its process is gone, and the test's temporary folder is empty again.
func (r *running) closed(t *testing.T) {
	t.Helper()
	pid := r.Pid()
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	if err := r.Close(ctx); err != nil {
		t.Fatalf("Close: %v", err)
	}
	r.open = false
	if alive(pid) {
		t.Errorf("the service, pid %d, is running after the close", pid)
	}
	labtest.HoldsNothing(t, r.folder, "after the close")
}

// alive says whether a process is running.
func alive(pid int) bool {
	return syscall.Kill(pid, 0) == nil
}

// notifyOf puts a notify command of the test's own first on the path of every process the test starts: it writes each
// call to the log named and touches nothing else. The directory is the test's own, and the markers of the run are
// files the payload writes into it.
func notifyOf(t *testing.T, dir string) {
	t.Helper()
	script := filepath.Join(dir, "notify")
	if err := os.WriteFile(script, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatalf("writing the notify command: %v", err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
}
