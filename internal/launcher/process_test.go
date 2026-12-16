package launcher

import (
	"context"
	"errors"
	"io"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/zazzcode/VCX-go/internal/labconfig"
	"github.com/zazzcode/VCX-go/internal/labtls"
)

// TestStopWaitsForTheEndOfAProcessThatEndedAsItWasTold: a process can end between the reading of done and the signal,
// which is refused then, since the process has been waited for, while done is closed only once the wait for it has
// returned. Stop is asked while the process is gone and done is open: it answers nothing before the end is seen, and
// nothing after, as little as for a process that had ended before it was asked.
func TestStopWaitsForTheEndOfAProcessThatEndedAsItWasTold(t *testing.T) {
	r, proc, held := endedUnseen(t)
	stopped := make(chan error, 1)
	go func() { stopped <- proc.Stop(t.Context()) }()
	select {
	case err := <-stopped:
		t.Fatalf("Stop answered %v while the process had ended and its end was not seen yet", err)
	case <-time.After(300 * time.Millisecond):
	}
	held.letGo()
	select {
	case err := <-stopped:
		if err != nil {
			t.Errorf("Stop answered %v once the end was seen, and nothing was looked for", err)
		}
	case <-time.After(30 * time.Second):
		t.Fatal("Stop did not answer once the end was seen")
	}
	if ended, how := proc.Exited(); !ended || how == nil {
		t.Errorf("after Stop answered the process's end reads %t, %v; it was ended, and not by an exit of 0", ended, how)
	}
	if err := r.Stop(t.Context()); err != nil {
		t.Errorf("the run's Stop answered %v", err)
	}
	noStandInLeft(t)
}

// TestStopNamesAContextThatEndsBeforeAnEndIsSeen: the same stand-in, whose output stays held. The context ends before
// the end is seen, and Stop answers the context's cause, naming the process; nothing is killed. Once the end is seen, a
// second Stop has nothing to report.
func TestStopNamesAContextThatEndsBeforeAnEndIsSeen(t *testing.T) {
	r, proc, held := endedUnseen(t)
	ctx, cancel := context.WithTimeout(t.Context(), 300*time.Millisecond)
	defer cancel()
	err := proc.Stop(ctx)
	if !errors.Is(err, context.DeadlineExceeded) || errors.Is(err, ErrKilled) || !strings.Contains(err.Error(), "notifications") {
		t.Errorf("Stop answered %v, and was looked for to name the process and the context's end, with no kill", err)
	}
	if ended, _ := proc.Exited(); ended {
		t.Error("done is closed while the stand-in's output is held")
	}
	held.letGo()
	soon(t, "the end being seen", func() bool { ended, _ := proc.Exited(); return ended })
	if err := proc.Stop(t.Context()); err != nil {
		t.Errorf("a second Stop answered %v, and nothing was looked for", err)
	}
	if err := r.Stop(t.Context()); err != nil {
		t.Errorf("the run's Stop answered %v", err)
	}
	noStandInLeft(t)
}

// endedUnseen starts, in a run whose writer is the test's, a stand-in that says one line and ends at once. The line is
// held: the launcher has waited for the stand-in, its pid answering no more, while done is still open, for the wait
// returns only once its output is written on. It answers the run, the stand-in and the writer, held. The test's end
// lets the writer go before it stops the run.
func endedUnseen(t *testing.T) (*Run, *Process, *heldWriter) {
	t.Helper()
	held := &heldWriter{reached: make(chan struct{}), release: make(chan struct{})}
	r := aBareRun(t, held)
	t.Cleanup(held.letGo)
	proc, err := r.Start(t.Context(), labtls.Notifications, processOf(t), labconfig.Values{"VCX_TEST_EXIT": "now-saying"})
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	soon(t, "the stand-in's line reaching the run's writer", func() bool { return held.came() })
	soon(t, "the stand-in ending and being waited for", func() bool { return !alive(proc.Pid()) })
	if ended, _ := proc.Exited(); ended {
		t.Fatal("done is closed while the stand-in's output is held")
	}
	return r, proc, held
}

// aBareRun is a run with no engine started, out, when not nil, receiving what its processes write: a process of the
// lab alone is what a test asks of it. The test's end stops the run.
func aBareRun(t *testing.T, out io.Writer) *Run {
	t.Helper()
	journaled(t)
	r, err := Begin(t.Context(), Options{Dir: t.TempDir(), Cache: t.TempDir(), Out: out})
	if err != nil {
		t.Fatalf("Begin: %v", err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := r.Stop(ctx); err != nil {
			t.Errorf("the test's end stopped the run and got %v", err)
		}
	})
	return r
}

// A heldWriter is what a run is given to receive what its processes write, for a test to hold: the first write is
// noted, and every write is held until the test lets them go. A write is made by the draining of a process's output,
// which the launcher's wait for the process returns after.
type heldWriter struct {
	reached chan struct{} // closed when the first write came
	release chan struct{} // closed when the test lets the writes go
	once    sync.Once
	let     sync.Once
}

// came says whether a write came.
func (h *heldWriter) came() bool {
	select {
	case <-h.reached:
		return true
	default:
		return false
	}
}

// letGo lets the writes go, once is enough.
func (h *heldWriter) letGo() {
	h.let.Do(func() { close(h.release) })
}

// Write notes the first write, and is held until the test lets the writes go.
func (h *heldWriter) Write(p []byte) (int, error) {
	h.once.Do(func() { close(h.reached) })
	<-h.release
	return len(p), nil
}
