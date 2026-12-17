//go:build integration

package test

import (
	"context"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/zazzcode/VCX-go/internal/labconfig"
	"github.com/zazzcode/VCX-go/internal/labtest"
	"github.com/zazzcode/VCX-go/internal/labtls"
)

// A receiver is the lab's webhook receiver as the tests run it: a loopback HTTP server on a free port, which takes
// every delivery it is sent and remembers each one, the body and the signature it came with.
type receiver struct {
	url    string
	mu     sync.Mutex
	taken  []delivery0
	server *http.Server
}

// A delivery0 is one delivery a receiver took: where it went, what it said and how it was signed.
type delivery0 struct {
	path      string
	body      string
	signature string
}

// newReceiver starts the receiver on a free port of the loopback. It is closed when the test ends.
func newReceiver(t *testing.T) *receiver {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listening for the receiver: %v", err)
	}
	r := &receiver{url: "http://" + listener.Addr().String()}
	mux := http.NewServeMux()
	mux.HandleFunc("/feed", func(w http.ResponseWriter, request *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`[{"symbol":"SOL-USD","direction":"ABOVE","threshold":"200.00"}]`))
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, request *http.Request) {
		body, _ := io.ReadAll(io.LimitReader(request.Body, 1<<20))
		r.mu.Lock()
		r.taken = append(r.taken, delivery0{path: request.URL.Path, body: string(body), signature: request.Header.Get("X-VCX-Signature")})
		r.mu.Unlock()
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"taken":true}`))
	})
	r.server = &http.Server{Handler: mux}
	served := make(chan struct{})
	go func() {
		defer close(served)
		_ = r.server.Serve(listener)
	}()
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = r.server.Shutdown(ctx)
		<-served
	})
	return r
}

// took is the deliveries the receiver took at a path, in the order they came.
func (r *receiver) took(path string) []delivery0 {
	r.mu.Lock()
	defer r.mu.Unlock()
	var taken []delivery0
	for _, one := range r.taken {
		if one.path == path {
			taken = append(taken, one)
		}
	}
	return taken
}

// serviceAt is the service as its tests start it, its webhook receiver at the origin given.
func serviceAt(receiver string) labtest.Service {
	return labtest.Service{
		Name: labtls.Notifications, Dir: "notifications", Main: "./cmd/notifications",
		Settings: func(string) labconfig.Values { return labconfig.Values{"NOTIFICATIONS_RECEIVER": receiver} },
	}
}

// startAt starts the service with its webhook receiver at the origin given, in a temporary folder of the test's own.
func startAt(t *testing.T, receiver string) *running {
	t.Helper()
	folder := labtest.OwnFolder(t)
	labtest.HoldsNothing(t, folder, "before the start")
	h, err := labtest.Start(t.Context(), serviceAt(receiver), labtest.Options{})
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

// notifyOf puts a notify command of the test's own first on the path of every process the test starts: it takes the
// same arguments the lab's own takes and writes each call to the log named. It answers how many calls were made.
func notifyOf(t *testing.T, name string) *notifyLog {
	t.Helper()
	dir := t.TempDir()
	log := filepath.Join(dir, name+".log")
	script := filepath.Join(dir, "notify")
	if err := os.WriteFile(script, []byte("#!/bin/sh\nprintf '%s\\n' \"$*\" >> "+shellQuote(log)+"\n"), 0o755); err != nil {
		t.Fatalf("writing the notify command: %v", err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	return &notifyLog{path: log}
}

// A notifyLog is what the test's own notify command wrote.
type notifyLog struct {
	path string
}

// calls is what the command was called with, once a call.
func (n *notifyLog) calls(t *testing.T) []string {
	t.Helper()
	data, err := os.ReadFile(n.path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		t.Fatalf("reading the notify log: %v", err)
	}
	var calls []string
	for _, line := range strings.Split(strings.TrimRight(string(data), "\n"), "\n") {
		if line != "" {
			calls = append(calls, line)
		}
	}
	return calls
}

// shellQuote is a word as the shell reads it.
func shellQuote(word string) string {
	return "'" + strings.ReplaceAll(word, "'", `''`) + "'"
}
