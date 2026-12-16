// Package labharness is the lab under one test, for the suites of the root module that need the whole lab: the
// end-to-end suite under tests/e2e/ and the suite of the API collections under tests/collections/. It starts the lab on
// ports nothing holds, in a folder of the test's own; it signs a session token as a service of the lab signs one; and at
// the test's end it stops the lab and checks that nothing is left. A third suite that needs the lab imports it, and keeps
// in its own files what it alone needs: the recorder, the dialer and the client of the end-to-end suite are its own.
//
// No test runs in parallel with another: each has the lab.
package labharness

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"os"
	"syscall"
	"testing"
	"time"

	"github.com/zazzcode/VCX-go/internal/labdata"
	"github.com/zazzcode/VCX-go/tools/start/labstart"
)

// A Harness is the lab under one test: the lab as its start answers it, and what the stop check reads at the test's end.
type Harness struct {
	*labstart.Lab // the lab: its addresses, the run's material and secret, its processes and its probe

	folder  string // the test's own temporary folder, where the run's directory is made
	dir     string // the run's directory
	engines []int  // the process ids of the engines the run started
}

// Start starts the lab on ports nothing holds, and registers the stop check at the test's end. The run's directory is
// made in a folder of the test's own, short by its name and nowhere else: a socket of MySQL's is named under that
// directory, and its path is limited to 104 characters.
func Start(t *testing.T) *Harness {
	t.Helper()
	folder, err := os.MkdirTemp("", "lab-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(folder) })
	h := &Harness{folder: folder}
	// TMPDIR is that folder from here to the test's end, in this process and in each one it starts.
	t.Setenv("TMPDIR", folder)
	if os.TempDir() != folder {
		t.Fatalf("with TMPDIR %q os.TempDir() is %q, not the folder of the test", folder, os.TempDir())
	}
	ports, err := labstart.PortsNothingHolds()
	if err != nil {
		t.Fatal(err)
	}
	// What the processes write goes to the test's error stream, which the go command shows for a test that fails.
	if h.Lab, err = labstart.Start(t.Context(), labstart.Options{Ports: ports, Out: os.Stderr}); err != nil {
		t.Fatalf("the lab did not start: %v", err)
	}
	t.Cleanup(func() { h.StopCheck(t) })
	h.dir = h.Run.Dir()
	for _, instance := range h.Engines {
		h.engines = append(h.engines, instance.Pid())
	}
	return h
}

// StopCheck is the stop check, run at the end of the test by the cleanup Start registers. It fails the test when the
// stop of the lab answers an error (a process that had to be killed, one that ended by itself, a record missing or off
// the loopback); when an engine the run started is still alive, read by its process id and not by its name, since the
// engines of another lab may run on the machine; or when the run's directory or the folder of the test holds anything.
//
// The cleanups of a test run last registered first. A suite that adds a check of its own at the test's end, to be read
// after the lab has stopped, registers it before Start, and it runs after this check; registered after Start, it runs
// before the lab stops.
func (h *Harness) StopCheck(t *testing.T) {
	t.Helper()
	// A context of its own: the one of the test has ended by the time its cleanups run.
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	if err := h.Lab.Stop(ctx); err != nil {
		t.Errorf("the stop of the lab answered: %v", err)
	}
	for _, pid := range h.engines {
		if alive(pid) {
			t.Errorf("an engine the run started, pid %d, is alive after the stop", pid)
		}
	}
	for _, folder := range []string{h.dir, h.folder} {
		entries, _ := os.ReadDir(folder)
		if len(entries) > 0 {
			t.Errorf("after the stop %s holds %d entries, the first being %q", folder, len(entries), nameOf(entries[0]))
		}
	}
}

// Token is a session token for a user of the fake data, as a service of the lab signs one: HS256 over the caller's
// identifier, session and role, the moment it was made and the moment it ends, signed with the secret of the run. The
// header is the one the library a service signs with writes: the algorithm and the type. It is made in memory, and goes
// nowhere but where the test puts it.
func (h *Harness) Token(t *testing.T, user labdata.User) string {
	t.Helper()
	session := make([]byte, 16)
	if _, err := rand.Read(session); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	claims := fmt.Sprintf(`{"sub":%q,"sid":%q,"role":%q,"iat":%d,"exp":%d}`, user.ID, hex.EncodeToString(session), user.Role, now.Unix(), now.Add(12*time.Hour).Unix())
	signing := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"HS256","typ":"JWT"}`)) + "." + base64.RawURLEncoding.EncodeToString([]byte(claims))
	mac := hmac.New(sha256.New, h.Run.JWTSecret())
	_, _ = mac.Write([]byte(signing))
	return signing + "." + base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

// alive says whether a process is: its pid still answers.
func alive(pid int) bool {
	return syscall.Kill(pid, 0) == nil
}

// nameOf is an entry's name, with a slash when it is a directory.
func nameOf(entry os.DirEntry) string {
	if entry.IsDir() {
		return entry.Name() + "/"
	}
	return entry.Name()
}
