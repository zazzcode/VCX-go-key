package launcher

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"strings"

	"github.com/zazzcode/VCX-go/internal/labconfig"
	"github.com/zazzcode/VCX-go/internal/labnet"
)

// Keeps takes a record of the run's own, made by whoever holds the run in process, as the probe that waits for the lab's
// services does: the stop reads it with the records the processes hand back.
func (r *Run) Keeps(record *labnet.Recorder) {
	r.kept = append(r.kept, record)
}

// OffLoopback lists what an outbound record holds that is not the loopback's: each name looked up, a name being asked of
// a resolver the record cannot see, and each address dialed whose host is not 127.0.0.1, the lab's loopback address,
// which every listener of the lab binds and every client of it dials, ::1 not being it, as labconfig.AssertLoopback says
// of a dial. Each entry is written for an error.
func OffLoopback(dialed, lookedUp []string) []string {
	var off []string
	for _, name := range lookedUp {
		off = append(off, "looked up "+name)
	}
	for _, address := range dialed {
		if host, _, err := net.SplitHostPort(address); err != nil || host != labconfig.Loopback {
			off = append(off, "dialed "+address)
		}
	}
	return off
}

// readRecords reads, once every process has stopped, the outbound records of the run: those each process of the lab
// handed back on its record pipe, those of the probes that waited for the engines, and those the run keeps. A process
// the stop itself ended that gave no record is named, unless the stop had to kill it: a kill leaves none to give, and
// is named itself. A process the caller stopped, by Process.Stop, owes none: a kill by the caller's hand and an end at
// its start leave none to give. A record that holds an address that is not on the loopback or a name that was looked up
// is named with what it holds, each with ErrRecord. A pipe not read to its end when ctx is done is named with the
// context's error: something else holds its write end. The records are read once; a second stop has nothing left to
// read.
func (r *Run) readRecords(ctx context.Context) []error {
	if r.recordsRead {
		return nil
	}
	r.recordsRead = true
	var errs []error
	for _, p := range r.processes {
		if p.record == nil {
			continue
		}
		select {
		case <-p.record.read:
		case <-ctx.Done():
			errs = append(errs, fmt.Errorf("launcher: %s: its record pipe was not read to its end: %w", p.Name, ctx.Err()))
			continue
		}
		errs = append(errs, p.readRecord()...)
	}
	for _, instance := range r.engines {
		if instance.record == nil {
			continue
		}
		if off := OffLoopback(instance.record.Dialed(), instance.record.LookedUp()); len(off) > 0 {
			errs = append(errs, fmt.Errorf("%w: the probe of %s %s", ErrRecord, instance.proc.Name, strings.Join(off, "; ")))
		}
	}
	for _, own := range r.kept {
		if off := OffLoopback(own.Dialed(), own.LookedUp()); len(off) > 0 {
			errs = append(errs, fmt.Errorf("%w: a record the run keeps %s", ErrRecord, strings.Join(off, "; ")))
		}
	}
	return errs
}

// readRecord is the reading of what one process of the lab handed back: its last line, as a record that holds the
// loopback alone. Nothing written is a record not given, which a process the stop killed is excused and one the caller
// stopped owes not.
func (p *Process) readRecord() []error {
	if p.record.line == "" {
		if p.killed || !p.told {
			return nil
		}
		return []error{fmt.Errorf("%w: %s gave no record", ErrRecord, p.Name)}
	}
	var record labconfig.Record
	if err := json.Unmarshal([]byte(p.record.line), &record); err != nil {
		return []error{fmt.Errorf("%w: %s wrote %q, which is not a record", ErrRecord, p.Name, p.record.line)}
	}
	if off := OffLoopback(record.Dialed, record.LookedUp); len(off) > 0 {
		return []error{fmt.Errorf("%w: %s %s", ErrRecord, p.Name, strings.Join(off, "; "))}
	}
	return nil
}
