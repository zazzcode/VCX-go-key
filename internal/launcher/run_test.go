package launcher

import (
	"errors"
	"fmt"
	"maps"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/zazzcode/VCX-go/internal/labconfig"
)

// A standing is both engines as stand-ins: a source on the loopback that holds them, this executable packed into an
// archive of each engine's own and noting each time it is read, and the releases pinned against them as they are.
// Its options are Begin's, for a test to add its directory and its cache to.
type standing struct{ options Options }

func standIns(t *testing.T) standing {
	t.Helper()
	archives, pins := map[string][]byte{}, map[Engine]Release{}
	for _, f := range formats[:2] {
		fake := made(t, f.engine, f.name, self(t))
		maps.Copy(archives, fake.archives)
		pins[f.engine] = fake.Release
	}
	source, _ := serve(t, archives)
	return standing{Options{Source: source, release: func(engine Engine) (Release, error) { return pins[engine], nil }}}
}

// journaled gives a test its notes file, where its source and its stand-ins write what they did.
func journaled(t *testing.T) {
	t.Helper()
	t.Setenv("VCX_TEST_NOTES", filepath.Join(t.TempDir(), "notes"))
}

// of lists, in the order written, what the notes hold for a stand-in's one thing.
func of(t *testing.T, who, did string) []event {
	t.Helper()
	var found []event
	for _, e := range notesOf(t) {
		if e.who == who && e.did == did {
			found = append(found, e)
		}
	}
	return found
}

// alive says whether a process is: its pid still answers.
func alive(pid int) bool {
	return syscall.Kill(pid, 0) == nil
}

// noStandInLeft fails when a stand-in of the test is still a process.
func noStandInLeft(t *testing.T) {
	t.Helper()
	for _, e := range notesOf(t) {
		if e.who != "source" && e.pid != 0 && alive(e.pid) {
			t.Errorf("%s, pid %d, is still running (%s %s)", e.who, e.pid, e.did, e.what)
		}
	}
}

func TestBothEnginesAreFetchedBeforeEitherListensAndStoppedInReverseOrder(t *testing.T) {
	o := standIns(t).options
	journaled(t)
	dir := t.TempDir()
	o.Dir, o.Cache = dir, t.TempDir()
	r, err := Begin(t.Context(), o)
	if err != nil {
		t.Fatalf("Begin: %v", err)
	}
	got, err := r.Engines(t.Context())
	if err != nil {
		t.Fatalf("Engines: %v", err)
	}
	if len(got) != 2 || got[0].Engine != MongoDB || got[1].Engine != MySQL {
		t.Fatalf("Engines started %+v", got)
	}
	for _, in := range got {
		host, port, _ := net.SplitHostPort(in.Addr)
		if host != labconfig.Loopback || port == "" {
			t.Errorf("%s listens on %q, not on the loopback", in.Engine, in.Addr)
		}
		if in.Dir != filepath.Join(dir, string(in.Engine)) {
			t.Errorf("%s keeps its data in %s, not under the run's directory", in.Engine, in.Dir)
		}
		conn, err := net.DialTimeout("tcp", in.Addr, 2*time.Second)
		if err != nil {
			t.Errorf("%s does not answer on %s: %v", in.Engine, in.Addr, err)
			continue
		}
		conn.Close()
	}
	// The stand-ins refuse a listener anywhere else, MySQL's X plugin left on, a socket or a pid file outside
	// their directory: that both listened says the launcher gave them none of these.

	served, listening := of(t, "source", "served"), append(of(t, "mongod", "listening"), of(t, "mysqld", "listening")...)
	if len(served) != 2 || len(listening) != 2 {
		t.Fatalf("the source served %d archives and %d engines listened; 2 and 2 looked for", len(served), len(listening))
	}
	for _, s := range served {
		for _, l := range listening {
			if l.at < s.at {
				t.Errorf("%s listened at %d, before the source had served %s at %d", l.who, l.at, s.what, s.at)
			}
		}
	}
	if initialized := of(t, "mysqld", "initialized"); len(initialized) != 1 || initialized[0].at < served[len(served)-1].at {
		t.Errorf("mysqld was not initialized once, after both archives were served: %+v", initialized)
	}
	if have := names(t, dir); !equal(have, []string{".", "mongodb", "mysql", "mysql/initialized"}) {
		t.Errorf("the run's directory holds %q", have)
	}

	if err := r.Stop(t.Context()); err != nil {
		t.Fatalf("Stop: %v", err)
	}
	for _, in := range got {
		if alive(in.proc.Pid()) {
			t.Errorf("%s, pid %d, is still running after the stop", in.Engine, in.proc.Pid())
		}
	}
	// Read at the stop: each engine's probe dialed that engine's address on the loopback, and looked nothing up.
	for _, in := range got {
		if len(in.record.Dialed()) == 0 || len(in.record.LookedUp()) != 0 {
			t.Errorf("%s: the probe dialed %q and looked %q up", in.Engine, in.record.Dialed(), in.record.LookedUp())
		}
		for _, address := range in.record.Dialed() {
			if address != in.Addr {
				t.Errorf("%s: the probe dialed %s, and was looked for to dial %s alone", in.Engine, address, in.Addr)
			}
		}
	}
	if have := names(t, dir); !equal(have, []string{"."}) {
		t.Errorf("after the stop the caller's directory holds %q", have)
	}
	var ended []event
	for _, e := range notesOf(t) {
		if e.did == "ended" {
			ended = append(ended, e)
		}
	}
	if len(ended) != 2 || ended[0].who != "mysqld" || ended[1].who != "mongod" {
		t.Errorf("the engines did not end in the reverse of their order: %+v", ended)
	}
	noStandInLeft(t)
}

func TestARunThatMadeItsDirectoryRemovesItAtTheStop(t *testing.T) {
	o := standIns(t).options
	want := filepath.Join(os.TempDir(), "vcx-run-"+strconv.Itoa(os.Getpid()))
	t.Cleanup(func() { os.RemoveAll(want) })
	o.Cache = t.TempDir()
	r, err := Begin(t.Context(), o)
	if err != nil {
		t.Fatalf("Begin: %v", err)
	}
	if r.Dir() != want {
		t.Errorf("the run's directory is %s, not %s", r.Dir(), want)
	}
	if info, err := os.Stat(want); err != nil || info.Mode().Perm() != 0o700 {
		t.Errorf("the run's directory: %v, %v", info, err)
	}
	if _, err := r.Engines(t.Context()); err != nil {
		t.Fatalf("Engines: %v", err)
	}
	if err := r.Stop(t.Context()); err != nil {
		t.Fatalf("Stop: %v", err)
	}
	if _, err := os.Stat(want); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the run's directory is still there after the stop: %v", err)
	}
	if err := r.Stop(t.Context()); err != nil {
		t.Errorf("a second Stop answered %v", err)
	}
	noStandInLeft(t)
}

func TestAnEngineThatDoesNotListenIsNamedWithItsLastWordsAndNothingIsLeft(t *testing.T) {
	for mode, want := range map[string]string{"die": "the engine cannot start", "hang": "did not listen on 127.0.0.1:"} {
		t.Run(mode, func(t *testing.T) {
			o := standIns(t).options
			journaled(t)
			t.Setenv("VCX_TEST_ENGINE", mode)
			old := StartTimeout
			StartTimeout = 700 * time.Millisecond
			t.Cleanup(func() { StartTimeout = old })
			dir := t.TempDir()
			o.Dir, o.Cache = dir, t.TempDir()
			r, err := Begin(t.Context(), o)
			if err != nil {
				t.Fatalf("Begin: %v", err)
			}
			got, err := r.Engines(t.Context())
			if err == nil || !strings.Contains(err.Error(), want) {
				t.Fatalf("Engines answered %v, and was expected to name %q", err, want)
			}
			if got != nil {
				t.Errorf("Engines answered %+v beside its error", got)
			}
			if len(of(t, "mongod", "listening"))+len(of(t, "mysqld", "listening")) != 0 {
				t.Error("an engine listened")
			}
			noStandInLeft(t)
			if err := r.Stop(t.Context()); err != nil {
				t.Errorf("Stop: %v", err)
			}
			if have := names(t, dir); !equal(have, []string{"."}) {
				t.Errorf("after the stop the run's directory holds %q", have)
			}
		})
	}
}

func TestAProcessThatDoesNotEndIsKilledAndNamed(t *testing.T) {
	o := standIns(t).options
	journaled(t)
	t.Setenv("VCX_TEST_ENGINE", "stubborn")
	dir := t.TempDir()
	o.Dir, o.Cache = dir, t.TempDir()
	o.grace = 300 * time.Millisecond
	r, err := Begin(t.Context(), o)
	if err != nil {
		t.Fatalf("Begin: %v", err)
	}
	got, err := r.Engines(t.Context())
	if err != nil {
		t.Fatalf("Engines: %v", err)
	}
	began := time.Now()
	err = r.Stop(t.Context())
	took := time.Since(began)
	if !errors.Is(err, ErrKilled) {
		t.Fatalf("Stop answered %v, and was expected to name a kill with ErrKilled", err)
	}
	for _, in := range got {
		if !strings.Contains(err.Error(), fmt.Sprintf("pid %d", in.proc.Pid())) {
			t.Errorf("the error does not name %s by its pid: %v", in.Engine, err)
		}
		if alive(in.proc.Pid()) {
			t.Errorf("%s, pid %d, is still running after the stop", in.Engine, in.proc.Pid())
		}
	}
	if took < 300*time.Millisecond || took > 20*time.Second {
		t.Errorf("the stop took %s", took)
	}
	if n := len(of(t, "mongod", "ended")) + len(of(t, "mysqld", "ended")); n != 0 {
		t.Errorf("%d processes wrote that they ended: a killed process writes nothing", n)
	}
	if have := names(t, dir); !equal(have, []string{"."}) {
		t.Errorf("after the stop the run's directory holds %q", have)
	}
}
