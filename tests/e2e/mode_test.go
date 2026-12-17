// key-only: tests/e2e/mode_test.go
//go:build e2e

package e2e

import (
	"bytes"
	"context"
	"errors"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/zazzcode/VCX-go/internal/labconfig"
	"github.com/zazzcode/VCX-go/internal/labconfig/labmode"
	"github.com/zazzcode/VCX-go/internal/labtls"
	"github.com/zazzcode/VCX-go/internal/launcher"
	"github.com/zazzcode/VCX-go/tools/start/labstart"
)

// TestTheLabNamesItsModeAtStart starts the lab three times, with nothing in the variable, with safe and with vulnerable,
// and reads in each start the line each of its four processes writes at its start: one line a process, naming it and the
// mode it runs in (001a AC1). The line is read from what the process wrote, which its start keeps. Each start is the
// suite's, and its stop check holds at the end of each.
func TestTheLabNamesItsModeAtStart(t *testing.T) {
	for _, c := range []struct {
		name  string
		value string // what the variable is to hold; nothing, when empty
		mode  string
	}{
		{"nothing in the variable", "", labmode.Vulnerable},
		{"safe", labmode.Safe, labmode.Safe},
		{"vulnerable", labmode.Vulnerable, labmode.Vulnerable},
	} {
		t.Run(c.name, func(t *testing.T) {
			if c.value == "" {
				// A suite may run with the variable set, as the other mode's does: it is taken out for this start, and put back after.
				if had, set := os.LookupEnv(labmode.Var); set {
					if err := os.Unsetenv(labmode.Var); err != nil {
						t.Fatal(err)
					}
					t.Cleanup(func() { _ = os.Setenv(labmode.Var, had) })
				}
			} else {
				t.Setenv(labmode.Var, c.value)
			}
			h := start(t)
			for _, name := range labstart.Names() {
				line := startLine(t, h.lab.Process(name), name)
				// The line is the default logger's: the moment, the level, the message, and the mode as its one attribute.
				want := "INFO " + string(name) + " runs mode=" + c.mode
				if !strings.HasSuffix(line, want) || strings.Count(line, "mode=") != 1 {
					t.Errorf("%s writes %q; a line ending %q, of one mode, was expected", name, line, want)
				}
			}
		})
	}
}

// startLine is the line a process of the lab wrote at its start, the one that names the process. It is waited for, for
// what a process writes reaches the test through the launcher. A process that wrote more than one, or none before the wait
// ended, ends the test with what it wrote.
func startLine(t *testing.T, proc *launcher.Process, name labtls.Name) string {
	t.Helper()
	until := time.Now().Add(5 * time.Second)
	for {
		var found []string
		for _, line := range strings.Split(proc.Tail(), "\n") {
			if strings.Contains(line, string(name)+" runs") {
				found = append(found, line)
			}
		}
		if len(found) > 0 {
			if len(found) != 1 {
				t.Fatalf("%s writes %d lines naming its start, where one was expected; it wrote:\n%s", name, len(found), proc.Tail())
			}
			return found[0]
		}
		if time.Now().After(until) {
			t.Fatalf("%s wrote no line naming its start; it wrote:\n%s", name, proc.Tail())
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// TestAValueThatIsNeitherEndsTheLab starts the lab with a value that is neither safe nor vulnerable, twice: each service
// ends at its start, with the status 1 after one line that names the variable and the value, before anything listens, and
// the gateway is not started. The lab is started here by labstart itself, with a writer of the test's own for what the
// processes write, for a start that fails ends the suite's start. After each start the stop check holds: no engine of the
// lab is left, the folder of the test holds nothing, so neither a run's directory nor a certificate file is there, and
// each of the four ports is free (001a AC2).
func TestAValueThatIsNeitherEndsTheLab(t *testing.T) {
	for _, c := range []struct {
		name  string
		value string
	}{
		{"bogus", "bogus"},
		{"Vulnerable, a capital", "Vulnerable"},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Setenv(labmode.Var, c.value)
			// As the harness of the lab begins: a folder of the test's own, short by its name, where the run's directory is made.
			folder, err := os.MkdirTemp("", "lab-")
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = os.RemoveAll(folder) })
			t.Setenv("TMPDIR", folder)
			ports, err := labstart.PortsNothingHolds()
			if err != nil {
				t.Fatal(err)
			}
			var written lockedBuffer
			lab, err := labstart.Start(t.Context(), labstart.Options{Ports: ports, Out: &written})
			if lab != nil {
				// The lab started: it is stopped before the test says so.
				end, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
				defer cancel()
				t.Fatalf("with %s=%q the lab started; a start that ends was expected (stopping it answered %v)", labmode.Var, c.value, lab.Stop(end))
			}
			refused(t, err, c.value, written.String())
			holdsAfterRefusal(t, folder, ports)
		})
	}
}

// refused reads what the start answered when the variable was refused, and what the lab's processes wrote: each service
// ended before it served, with the status 1, and wrote one line, the refusal, which names the variable and the value; the
// gateway is not named, for it is not started; no process was killed.
func refused(t *testing.T, err error, value, written string) {
	t.Helper()
	if err == nil {
		t.Fatal("the lab did not start, and the start answered no error")
	}
	if errors.Is(err, launcher.ErrKilled) {
		t.Errorf("a process of the lab was killed: %v", err)
	}
	text := err.Error()
	services := labstart.Services()
	if n := strings.Count(text, "the lab cannot start"); n != len(services) {
		t.Errorf("%d line(s) of the refusal are in what the start answered, where %d were expected, one a service; it answered:\n%s", n, len(services), text)
	}
	lines := strings.Split(text, "\n")
	// The refusal as the default logger writes it: the level, the message, and the error as its one attribute.
	refusal := `ERROR the lab cannot start error="labmode: ` + labmode.Var + ` is \"` + value + `\"; ` + labmode.Safe + ` or ` + labmode.Vulnerable + `"`
	for i, service := range services {
		name := string(service.Name)
		ended := name + " ended before it served on "
		at := slices.IndexFunc(lines, func(line string) bool { return strings.HasPrefix(line, ended) })
		if at < 0 {
			t.Errorf("the start does not name that %s ended before it served; it answered:\n%s", name, text)
			continue
		}
		if !strings.HasSuffix(lines[at], ": exit status 1; its last output:") {
			t.Errorf("of %s the start says %q; an end with the status 1 was expected", name, lines[at])
		}
		// What follows is the process's output, one line, and then the next service, or the stop's own words after the last.
		if at+2 >= len(lines) || !strings.HasSuffix(lines[at+1], refusal) || !nextIs(lines[at+2], services, i) {
			t.Errorf("the last output of %s is not the one line of the refusal; it answered:\n%s", name, text)
		}
	}
	if strings.Contains(text, string(labstart.Gateway().Name)+" ended") {
		t.Errorf("the gateway is named as started; the start answered:\n%s", text)
	}
	if n := strings.Count(written, "the lab cannot start"); n != len(services) {
		t.Errorf("%d line(s) of the refusal are in what the lab wrote, where %d were expected, one a service; it wrote:\n%s", n, len(services), written)
	}
	if n := strings.Count(written, " runs mode="); n != 0 {
		t.Errorf("%d line(s) of what the lab wrote name a start, where none was expected; it wrote:\n%s", n, written)
	}
}

// nextIs says whether the line is where the service after the one at index i is named, or, after the last, where the stop's
// own words begin: so the output of the service at index i was one line.
func nextIs(line string, services []labstart.Process, i int) bool {
	if i+1 < len(services) {
		return strings.HasPrefix(line, string(services[i+1].Name)+" ended before it served on ")
	}
	return strings.HasPrefix(line, "launcher: ")
}

// holdsAfterRefusal is the stop check after a start the variable refused: no engine of the lab is left, read by the data
// directory on its command line and never by its name, under the folder of the test; the folder holds nothing, so neither
// a run's directory nor a certificate file is there; and each of the four ports is free to listen on again.
func holdsAfterRefusal(t *testing.T, folder string, ports labconfig.Registry) {
	t.Helper()
	processes, err := exec.Command("ps", "-axo", "command=").Output()
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(string(processes), "\n") {
		for _, flag := range []string{"--dbpath ", "--datadir="} {
			if at := strings.Index(line, flag); at >= 0 {
				if dir, _, _ := strings.Cut(line[at+len(flag):], " "); strings.Contains(dir, filepath.Base(folder)) {
					t.Errorf("an engine of the lab is left running, by its data directory %s", dir)
				}
			}
		}
	}
	if entries, err := os.ReadDir(folder); err != nil || len(entries) > 0 {
		t.Errorf("after the start the folder of the test holds %d entries (%v); the first is %q", len(entries), err, firstOf(entries))
	}
	for _, service := range labconfig.Services() {
		address := ports.Addr(service)
		listener, err := net.Listen("tcp", address)
		if err != nil {
			t.Errorf("%s stays held: %v", address, err)
			continue
		}
		_ = listener.Close()
	}
}

// firstOf is the name of the first entry, or the empty string when there is none.
func firstOf(entries []os.DirEntry) string {
	if len(entries) == 0 {
		return ""
	}
	return entries[0].Name()
}

// A lockedBuffer is what the processes of the lab write under a test: a buffer that more than one may write to at once,
// for each process's output reaches the launcher's writer from a goroutine of its own.
type lockedBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (l *lockedBuffer) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.Write(p)
}

func (l *lockedBuffer) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.String()
}
