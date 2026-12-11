package launcher

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"syscall"
	"testing"
	"time"
)

// TestAnEngineThatHangsAtItsInitializationIsEndedAndNothingIsLeft: mysqld is told to initialize its directory before it
// is started, and one that stalls there is reached by the run. Run.Engines answers when the caller's context ends and
// when StartTimeout passes, naming the engine and the context's error; one that ignores the signal is given the run's
// grace and is killed then, and the kill is named with ErrKilled. Each has ended and been waited for: no process of the
// stand-in is left, and nothing of the directory it was initializing.
func TestAnEngineThatHangsAtItsInitializationIsEndedAndNothingIsLeft(t *testing.T) {
	const timeout = 700 * time.Millisecond
	for _, c := range []struct {
		name   string
		mode   string
		cause  error // what ends the wait for it
		cancel bool  // the caller ends its context once the stand-in has noted that it hangs; else StartTimeout passes
		killed bool  // the stand-in ignores the signal, and is killed when the run's grace has gone by
	}{
		{"the context ends", "hang", context.Canceled, true, false},
		{"the timeout passes", "hang", context.DeadlineExceeded, false, false},
		{"it ignores the signal", "hang-stubborn", context.Canceled, true, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			o := standIns(t).options
			journaled(t)
			t.Setenv("VCX_TEST_ENGINE", c.mode)
			if !c.cancel {
				old := StartTimeout
				StartTimeout = timeout
				t.Cleanup(func() { StartTimeout = old })
			}
			if c.killed {
				o.grace = 300 * time.Millisecond
			}
			dir := t.TempDir()
			o.Dir, o.Cache = dir, t.TempDir()
			r, err := Begin(t.Context(), o)
			if err != nil {
				t.Fatalf("Begin: %v", err)
			}
			t.Cleanup(func() {
				// A test that fails midway leaves no process behind: the test's own end stops the run, and kills a stand-in
				// that the launcher left, saying so.
				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				defer cancel()
				if err := r.Stop(ctx); err != nil {
					t.Errorf("the test's end stopped the run and got %v", err)
				}
				for _, e := range notesOf(t) {
					if e.who != "source" && e.pid != 0 && alive(e.pid) {
						t.Errorf("the launcher left %s, pid %d, running (%s %s); the test's end kills it", e.who, e.pid, e.did, e.what)
						_ = syscall.Kill(e.pid, syscall.SIGKILL)
					}
				}
			})
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			type answered struct {
				got []*Instance
				err error
			}
			returned := make(chan answered, 1)
			began := time.Now()
			go func() {
				got, err := r.Engines(ctx, MySQL)
				returned <- answered{got, err}
			}()
			if c.cancel {
				soon(t, "mysqld to note that it hangs at its initialization", func() bool { return len(of(t, "mysqld", "hanging")) == 1 })
				cancel()
			}
			// From the moment its end was asked for: the context's end here, StartTimeout a moment before.
			asked := time.Now()
			var a answered
			select {
			case a = <-returned:
			case <-time.After(20 * time.Second):
				t.Fatalf("Engines has not answered 20 seconds after mysqld hung at its initialization")
			}
			took, waited := time.Since(began), time.Since(asked)
			if a.got != nil {
				t.Errorf("Engines answered %+v beside its error", a.got)
			}
			if !errors.Is(a.err, c.cause) || !strings.Contains(a.err.Error(), "mysql did not initialize its directory") {
				t.Errorf("Engines answered %v, and was expected to name mysql's initialization and %v", a.err, c.cause)
			}
			if errors.Is(a.err, ErrKilled) != c.killed {
				t.Errorf("ErrKilled is in the error %t of the time, and %t was expected: %v", errors.Is(a.err, ErrKilled), c.killed, a.err)
			}
			if !c.cancel && took < timeout {
				t.Errorf("Engines answered after %s, before StartTimeout had passed", took)
			}
			if c.killed && waited < o.grace {
				t.Errorf("Engines answered %s after the context ended: mysqld was killed before the run's grace of %s had gone by", waited, o.grace)
			}
			if c.killed {
				if pid := of(t, "mysqld", "hanging")[0].pid; !strings.Contains(a.err.Error(), fmt.Sprintf("pid %d", pid)) {
					t.Errorf("the error does not name the process it killed, pid %d: %v", pid, a.err)
				}
			}
			if n := len(of(t, "mysqld", "initialized")) + len(of(t, "mysqld", "listening")); n != 0 {
				t.Errorf("%d notes say that mysqld initialized its directory or listened", n)
			}
			if err := r.Stop(t.Context()); err != nil {
				t.Errorf("Stop: %v", err)
			}
			if have := names(t, dir); !equal(have, []string{"."}) {
				t.Errorf("after the stop the run's directory holds %q", have)
			}
			noStandInLeft(t)
		})
	}
}

// TestAnEngineThatDiesAtItsInitializationIsNamedWithItsLastWords: a mysqld that ends while it is told to initialize
// its directory is named, with how it ended and the last of what it wrote, and nothing of it is left.
func TestAnEngineThatDiesAtItsInitializationIsNamedWithItsLastWords(t *testing.T) {
	o := standIns(t).options
	journaled(t)
	t.Setenv("VCX_TEST_ENGINE", "die")
	dir := t.TempDir()
	o.Dir, o.Cache = dir, t.TempDir()
	r, err := Begin(t.Context(), o)
	if err != nil {
		t.Fatalf("Begin: %v", err)
	}
	got, err := r.Engines(t.Context(), MySQL)
	if got != nil {
		t.Errorf("Engines answered %+v beside its error", got)
	}
	for _, want := range []string{"mysql did not initialize its directory", "exit status 3", "the engine cannot start"} {
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("the error does not name %q: %v", want, err)
		}
	}
	if n := len(of(t, "mysqld", "initialized")) + len(of(t, "mysqld", "listening")); n != 0 {
		t.Errorf("%d notes say that mysqld initialized its directory or listened", n)
	}
	noStandInLeft(t)
	if err := r.Stop(t.Context()); err != nil {
		t.Errorf("Stop: %v", err)
	}
	if have := names(t, dir); !equal(have, []string{"."}) {
		t.Errorf("after the stop the run's directory holds %q", have)
	}
}
