// Package labtest is the harness of a service's integration tests. It starts one service of the lab as its own
// process: built from its own module, with GOWORK=off; on a free port of the loopback; with its engine, the run's
// fresh authority and the run's secrets, as the lab starts it, through internal/launcher. It hands the test the ways a
// call is made to a service, and it stops everything it started. No other service runs: a service's tests start that
// service alone, with its own engine.
//
// The harness is proven on a stand-in that is not a service, in the standin directory: no store, no seeded data and no
// RPC of a specification is there. It does what every service does at its start, and nothing more.
package labtest

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/zazzcode/VCX-go/internal/labconfig"
	"github.com/zazzcode/VCX-go/internal/labnet"
	"github.com/zazzcode/VCX-go/internal/labtls"
	"github.com/zazzcode/VCX-go/internal/launcher"
	"google.golang.org/grpc"
)

// A Service is what the harness needs to start one service of the lab.
type Service struct {
	// Name is the service's name, on its certificate and in the registry: labtls.Accounts, Trading or Notifications.
	Name labtls.Name
	// Dir is the directory of the service's module, from the repository's root: "accounts".
	Dir string
	// Main is the service's main package, from Dir: "./cmd/accounts". It is built with GOWORK=off.
	Main string
	// Engine is the engine the service is given, launcher.MongoDB or launcher.MySQL; none when empty.
	Engine launcher.Engine
	// Args are given to the service's command.
	Args []string
	// Settings are the service's own: what it reads beyond what the launcher gives every process, and its port. It
	// receives the address of the service's engine, or "" when it has none.
	Settings func(engine string) labconfig.Values
}

// Options are what a harness is started with.
type Options struct {
	// Cache is the engines' cache directory: labconfig's when empty.
	Cache string
	// Out, when not nil, receives what the service's engine writes.
	Out io.Writer
}

// A Harness is one service under test, started, and what a test calls it with.
type Harness struct {
	service Service
	dir     string // short, and the harness's own: the service's binary and the run's directory are in it
	bin     string // the service's binary, built once: the restart starts it again
	port    int
	addr    string
	engine  string // where the service's engine listens; "" when it has none
	run     *launcher.Run
	proc    *launcher.Process
	// The harness's outbound record, made once and kept across a restart, and the dialer that writes it: every address
	// the harness's own clients and its probe dialed, and every name they looked up. It is read at the stop, where it
	// holds the loopback alone (AGENTS.md's invariant 5; AC14 of the foundation's specification): the harness's own
	// tests read it at their close, and the end-to-end suite's stop check is to read a service's.
	record *labnet.Recorder
	dialer *labnet.Dialer
	// What a test calls the service with, made once the service serves and again after a restart.
	gateway  *grpc.ClientConn
	tool     *grpc.ClientConn
	expected bool // the test declared that it expects the service to stop
}

// Start builds the service, starts its engine, starts the service and waits until it answers that it serves, over
// mutual TLS with the launcher's certificate, as the lab's launcher waits for each. What it started is stopped by
// Close. When the start fails nothing is left, and the error says what went wrong.
func Start(ctx context.Context, service Service, o Options) (*Harness, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if !service.Name.IsServer() {
		return nil, fmt.Errorf("labtest: %s is not a service of the lab", service.Name)
	}
	dir, err := os.MkdirTemp("", "vcx-")
	if err != nil {
		return nil, err
	}
	h := &Harness{service: service, dir: dir}
	if err = h.begin(ctx, o); err != nil {
		// What was started is stopped, whatever it takes, before the error is returned.
		if h.proc != nil {
			end, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			_ = h.proc.Stop(end)
			cancel()
		}
		end, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		return nil, errors.Join(err, h.Close(end))
	}
	return h, nil
}

// begin is the start in the lab's order: the service built, the run begun, the engine started, the service started.
func (h *Harness) begin(ctx context.Context, o Options) error {
	bin, err := build(ctx, h.service, h.dir)
	if err != nil {
		return err
	}
	if h.run, err = launcher.Begin(ctx, launcher.Options{Dir: h.dir, Cache: o.Cache, Out: o.Out}); err != nil {
		return err
	}
	if h.service.Engine != "" {
		engines, err := h.run.Engines(ctx, h.service.Engine)
		if err != nil {
			return err
		}
		h.engine = engines[0].Addr
	}
	h.bin = bin
	return h.launch(ctx, bin, -1)
}

// Addr is where the service listens: 127.0.0.1 and the port the harness chose for it.
func (h *Harness) Addr() string {
	return h.addr
}

// Engine is where the service's engine listens, or "" when it has none.
func (h *Harness) Engine() string {
	return h.engine
}

// Pid is the service's process id.
func (h *Harness) Pid() int {
	return h.proc.Pid()
}

// Close stops the service and its engine, in that order, and removes what the harness made: the run's directory and
// the service's binary. A service that ended before the close, whose stop the test did not declare, is named in the
// error with ErrEnded; a process that had to be killed, with ErrKilled. A second call has nothing left to do.
func (h *Harness) Close(ctx context.Context) error {
	var errs []error
	if h.expected && h.proc != nil {
		errs = append(errs, h.proc.Stop(ctx))
	}
	errs = append(errs, h.closeClients()...)
	if h.run != nil {
		errs = append(errs, h.run.Stop(ctx))
	}
	if h.dir != "" {
		errs = append(errs, os.RemoveAll(h.dir))
	}
	h.dir = ""
	return errors.Join(errs...)
}
