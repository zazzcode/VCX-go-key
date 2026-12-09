package launcher

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/zazzcode/VCX-go/internal/labconfig"
	"github.com/zazzcode/VCX-go/internal/labnet"
	"github.com/zazzcode/VCX-go/internal/labtls"
)

// TestTheStopReadsWhatEachProcessOfTheLabHandedBack: a process of the lab is given a second pipe beside its settings,
// and hands its outbound record back on it when it stops; the stop reads each pipe to its end and keeps the last line.
// A process that gave no record is named with ErrRecord; one whose record holds a name looked up or an address off the
// loopback is named with what it holds; of two lines the last is the record read, whichever way round they are written;
// and a process the caller stopped itself is not named for a record it did not give.
func TestTheStopReadsWhatEachProcessOfTheLabHandedBack(t *testing.T) {
	journaled(t)
	dir := t.TempDir()
	r, err := Begin(t.Context(), Options{Dir: dir})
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
	command := processOf(t)
	started := []struct {
		name   labtls.Name
		record string
	}{
		{labtls.Accounts, "withheld"},
		{labtls.Trading, "elsewhere"},
		{labtls.Notifications, "twice"},
		{labtls.Gateway, "twice-elsewhere"},
	}
	for _, one := range started {
		t.Setenv("VCX_TEST_RECORD", one.record)
		if _, err := r.Start(t.Context(), one.name, command, nil); err != nil {
			t.Fatalf("Start %s: %v", one.name, err)
		}
	}
	// Each is serving when it is stopped: a process told to end before it waits for the signal ends at once. The last
	// withheld its record and was stopped by the test's own hand: a process the caller stopped owes none.
	t.Setenv("VCX_TEST_RECORD", "withheld")
	own, err := r.Start(t.Context(), labtls.Tool, command, nil)
	if err != nil {
		t.Fatalf("Start %s: %v", labtls.Tool, err)
	}
	soon(t, "the five processes listening", func() bool { return len(of(t, "standin", "listening")) == len(started)+1 })
	if err := own.Stop(t.Context()); err != nil {
		t.Fatalf("the test's own stop of the process that withheld its record: %v", err)
	}
	err = r.Stop(t.Context())
	if !errors.Is(err, ErrRecord) {
		t.Fatalf("Stop answered %v, and was expected to name the records with ErrRecord", err)
	}
	// What localhost answers is the machine's: where ::1 comes first, that dial is in the record and in the line too.
	for name, want := range map[string][]string{
		"accounts": {"gave no record"},
		"trading":  {"looked up localhost:80", "dialed 203.0.113.1:80"},
		"gateway":  {"dialed 203.0.113.1:80"},
	} {
		line := ""
		for _, one := range strings.Split(err.Error(), "\n") {
			if strings.HasSuffix(strings.Fields(one)[0], ":") && strings.Contains(one, ": "+name+" ") {
				line = one
			}
		}
		if line == "" {
			t.Errorf("the error has no line for %s:\n%v", name, err)
			continue
		}
		for _, text := range want {
			if !strings.Contains(line, text) {
				t.Errorf("the error's line for %s does not name %q: %s", name, text, line)
			}
		}
	}
	if strings.Contains(err.Error(), ": notifications ") || strings.Contains(err.Error(), ": tool ") {
		t.Errorf("the error names notifications, whose last line holds nothing off the loopback, or tool, which the test stopped itself:\n%v", err)
	}
	if err := r.Stop(t.Context()); err != nil {
		t.Errorf("a second Stop answered %v, and the records were read", err)
	}
	if have := names(t, dir); !equal(have, []string{"."}) {
		t.Errorf("after the stop the run's directory holds %q", have)
	}
	noStandInLeft(t)
}

// offTheLoopback is a record that holds one address off the loopback: the dial was refused by a dialer that reaches no
// origin, before a connection was made, and recorded all the same.
func offTheLoopback(t *testing.T) *labnet.Recorder {
	t.Helper()
	record := labnet.NewRecorder()
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()
	if _, err := record.Dialer().DialContext(ctx, "tcp", "203.0.113.1:80"); !errors.Is(err, labnet.ErrBlocked) {
		t.Fatalf("a dial to 203.0.113.1:80 through a dialer that reaches no origin answered %v, not ErrBlocked", err)
	}
	return record
}

// TestTheStopReadsTheRecordOfEachProbeAndOfTheRun: with the records the processes hand back, the stop reads the record
// of the probe that waited for each engine and those the run keeps, as the probe of the lab's services is; a record
// that is not the loopback's alone is named. They are read once: a second stop reads none again.
func TestTheStopReadsTheRecordOfEachProbeAndOfTheRun(t *testing.T) {
	r, dir := aRun(t)
	engine := r.engines[0].proc.Name
	r.engines[0].record = offTheLoopback(t)
	r.Keeps(offTheLoopback(t))
	err := r.Stop(t.Context())
	if !errors.Is(err, ErrRecord) {
		t.Fatalf("Stop answered %v, and was expected to name the records with ErrRecord", err)
	}
	for _, want := range []string{"the probe of " + engine + " dialed 203.0.113.1:80", "a record the run keeps dialed 203.0.113.1:80"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the error does not name %q:\n%v", want, err)
		}
	}
	if err := r.Stop(t.Context()); err != nil {
		t.Errorf("a second Stop answered %v, and the records were read", err)
	}
	if have := names(t, dir); !equal(have, []string{"."}) {
		t.Errorf("after the stop the run's directory holds %q", have)
	}
	noStandInLeft(t)
}

// TestOffLoopbackListsWhatARecordHoldsOffTheLoopback: each name looked up is listed first, then each address dialed whose
// host is not 127.0.0.1, ::1 and what is not an address at all among them; an address on the loopback is not.
func TestOffLoopbackListsWhatARecordHoldsOffTheLoopback(t *testing.T) {
	dialed := []string{"127.0.0.1:3101", "[::1]:3102", "203.0.113.1:80", "not an address", "127.0.0.1:3103"}
	lookedUp := []string{"localhost:80"}
	want := []string{"looked up localhost:80", "dialed [::1]:3102", "dialed 203.0.113.1:80", "dialed not an address"}
	if got := OffLoopback(dialed, lookedUp); !slices.Equal(got, want) {
		t.Errorf("OffLoopback answers %q, not %q", got, want)
	}
	if got := OffLoopback([]string{labconfig.Loopback + ":3101"}, nil); len(got) != 0 {
		t.Errorf("a record that holds the loopback alone is read as holding %q", got)
	}
}
