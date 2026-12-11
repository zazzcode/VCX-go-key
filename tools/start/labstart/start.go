package labstart

import (
	"context"
	"errors"
	"io"
	"sync"
	"time"

	"github.com/zazzcode/VCX-go/internal/labconfig"
	"github.com/zazzcode/VCX-go/internal/labnet"
	"github.com/zazzcode/VCX-go/internal/labtls"
	"github.com/zazzcode/VCX-go/internal/launcher"
)

// StartTimeout is how long a process of the lab is given from its start until it serves. A variable for a test to
// shorten.
var StartTimeout = 60 * time.Second

// Options are what the lab is started with.
type Options struct {
	// Ports are the lab's four addresses. When nil they are read from the environment, as labconfig reads them: each port
	// from its variable, and at the first lab's port when the variable is not set.
	Ports labconfig.Registry
	// PersonFiles asks for a person's files: the authority's certificate and the tool certificate with its key, under
	// tls/ of the run's directory, removed at the stop.
	PersonFiles bool
	// Cache is the engines' cache directory: labconfig's when empty.
	Cache string
	// Out, when not nil, receives what every process of the lab writes.
	Out io.Writer
	// build is how each binary is made: the launcher's, from the repository, when nil. A test gives its own.
	build func(ctx context.Context, p Process, dir string) (string, error)
	// noEngines says that no engine is started: a test of stand-ins gives none.
	noEngines bool
}

// A Lab is the lab started: its run, its four processes, its addresses, and the record of the probe that waited for the
// services. What was started is stopped by Stop.
type Lab struct {
	// Run is the lab's run: its directory, the engines and the processes.
	Run *launcher.Run
	// Ports are the lab's four addresses.
	Ports labconfig.Registry
	// Files is the directory of a person's files, when they were asked for.
	Files string
	// Engines are the engines the run started, each with its process id, for a caller to read at its stop that none is left.
	Engines []*launcher.Instance
	procs   map[labtls.Name]*launcher.Process
	record  *labnet.Recorder
	dialer  *labnet.Dialer
	origins []labnet.Origin
}

// Start starts the lab in its order: the run begun; the four binaries built by the launcher into the run's directory;
// the engines fetched, checked and started, before any listener of the lab opens; the three services started and each
// waited for over mutual TLS by the probe; the gateway started and waited for until GET /api/v1/health answers 200; and
// a person's files, when they are asked for. Every process is given the lab's four addresses, which each reads as its
// registry. A failure at any point stops what was started, in Stop's order, and names what went wrong with the last of
// what the process wrote.
func Start(ctx context.Context, o Options) (*Lab, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	ports, err := portsOf(o)
	if err != nil {
		return nil, err
	}
	l := &Lab{Ports: ports, procs: map[labtls.Name]*launcher.Process{}}
	if err := l.begin(ctx, o); err != nil {
		// What was started is stopped, whatever it takes, before the error is answered.
		end, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*launcher.Grace)
		defer cancel()
		return nil, errors.Join(err, l.Stop(end))
	}
	return l, nil
}

// portsOf is the lab's addresses: the option's, or the environment's.
func portsOf(o Options) (labconfig.Registry, error) {
	if o.Ports != nil {
		return o.Ports, nil
	}
	return labconfig.NewRegistry(labconfig.Environ())
}

// begin is the start in the lab's order.
func (l *Lab) begin(ctx context.Context, o Options) error {
	run, err := launcher.Begin(ctx, launcher.Options{Cache: o.Cache, Out: o.Out})
	if err != nil {
		return err
	}
	l.Run = run
	build := o.build
	if build == nil {
		build = func(ctx context.Context, p Process, dir string) (string, error) {
			return launcher.Build(ctx, p.Module, p.Main, dir, string(p.Name))
		}
	}
	bins := map[labtls.Name]string{}
	for _, p := range Processes {
		if bins[p.Name], err = build(ctx, p, run.Dir()); err != nil {
			return err
		}
	}
	// The engines, before any listener of the lab opens; each service is given the address of its own.
	stores := map[launcher.Engine]string{}
	if engines := Engines(); len(engines) > 0 && !o.noEngines {
		started, err := run.Engines(ctx, engines...)
		if err != nil {
			return err
		}
		for _, instance := range started {
			stores[instance.Engine] = instance.Addr
		}
		l.Engines = started
	}
	// One record and one dialer for the probe, allowed the lab's four addresses: the stop reads the record.
	addresses := make([]string, 0, len(Processes))
	for _, p := range Processes {
		addresses = append(addresses, l.Ports.Addr(labconfig.Service(p.Name)))
	}
	if l.origins, err = labnet.OriginsOf(addresses...); err != nil {
		return err
	}
	l.record = labnet.NewRecorder()
	l.dialer = l.record.Dialer(l.origins...)
	run.Keeps(l.record)
	// The three services are started, and each is waited for by the probe of its own, the three together.
	services := Services()
	for _, p := range services {
		proc, err := run.Start(ctx, p.Name, []string{bins[p.Name]}, settings(p, l.Ports, stores[p.Engine]))
		if err != nil {
			return err
		}
		l.procs[p.Name] = proc
	}
	failed := make([]error, len(services))
	var waiting sync.WaitGroup
	for i, p := range services {
		waiting.Add(1)
		go func() {
			defer waiting.Done()
			failed[i] = l.probe(ctx, p.Name)
		}()
	}
	waiting.Wait()
	if err := errors.Join(failed...); err != nil {
		return err
	}
	// The gateway, once the three services serve.
	gateway := Gateway()
	proc, err := run.Start(ctx, gateway.Name, []string{bins[gateway.Name]}, settings(gateway, l.Ports, ""))
	if err != nil {
		return err
	}
	l.procs[gateway.Name] = proc
	if err := l.serving(ctx); err != nil {
		return err
	}
	if o.PersonFiles {
		if l.Files, err = run.PersonFiles(ctx); err != nil {
			return err
		}
	}
	return nil
}

// Process is the lab's process of that name, the name on its certificate: the gateway, accounts, trading or
// notifications. A test stops one by its Stop and asks whether it ended by its Exited.
func (l *Lab) Process(name labtls.Name) *launcher.Process {
	return l.procs[name]
}

// Names are the names on the certificates of the lab's four processes, in the order they are started.
func Names() []labtls.Name {
	names := make([]labtls.Name, 0, len(Processes))
	for _, p := range Processes {
		names = append(names, p.Name)
	}
	return names
}

// Probe is the record of the probe that waited for the lab: every address it dialed and every name it looked up. The
// stop reads it with the records the processes hand back.
func (l *Lab) Probe() *labnet.Recorder {
	return l.record
}

// Addr is where a process of the lab listens: the gateway's or a service's.
func (l *Lab) Addr(service labconfig.Service) string {
	return l.Ports.Addr(service)
}

// URL is the gateway's, where a client of the lab calls: http://127.0.0.1:<port>.
func (l *Lab) URL() string {
	return "http://" + l.Ports.Addr(labconfig.Gateway)
}

// Stop stops the lab: the gateway, the services, the engines, then the run's directory with its binaries and a person's
// files, as the launcher's stop orders them. The stop's error is answered whole, so that a caller sees a process that
// had to be killed, one that ended by itself, and an outbound record that is missing or is not the loopback's alone. A
// second call has nothing left to do.
func (l *Lab) Stop(ctx context.Context) error {
	if l.Run == nil {
		return nil
	}
	return l.Run.Stop(ctx)
}
