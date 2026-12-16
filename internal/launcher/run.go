package launcher

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/zazzcode/VCX-go/internal/labconfig"
	"github.com/zazzcode/VCX-go/internal/labnet"
	"github.com/zazzcode/VCX-go/internal/labtls"
)

// Grace is how long each process is given to end when a run is told to stop, before it is killed.
const Grace = 20 * time.Second

// Options are what a run is begun with.
type Options struct {
	// Dir is the run's directory, where the engines keep their data and a person's files are written. When empty it is
	// made as <tmp>/vcx-run-<pid> and removed by the stop. Given, it exists already and is the caller's to remove; the
	// stop removes what the run made in it.
	Dir string
	// Cache is the engines' cache directory: labconfig's when empty.
	Cache string
	// Source is where an engine's archive is read from: the publishers' when zero.
	Source Source
	// Out, when not nil, receives what every process of the run writes.
	Out io.Writer
	// release answers the release an engine is pinned by for the run: the one pinned for this platform when nil. A test
	// gives its own, pinned against archives of its own.
	release func(Engine) (Release, error)
	// grace is how long each process is given to end at the stop: Grace when zero.
	grace time.Duration
}

// A Run is one start of the lab: its directory, the run's authority and certificates, the engines and the processes.
// The launcher makes the authority and the two secrets at every start, in memory; a process is given its own on a
// pipe. The run's order is fixed: both engines are fetched and checked before one is started, and the processes of the
// lab come after them.
type Run struct {
	dir         string
	owned       bool // the run made its directory, and removes it
	cache       string
	source      Source
	release     func(Engine) (Release, error)
	out         io.Writer
	grace       time.Duration
	authority   *labtls.Authority
	materials   map[labtls.Name]*labtls.Material
	secrets     labconfig.Values
	processes   []*Process         // in the order started; stopped the other way round
	engines     []*Instance        // the engines the run started
	made        []string           // what the run made in its directory, in the order made
	kept        []*labnet.Recorder // the records of the run's own that the stop reads with those of the processes
	recordsRead bool               // the records were read: a second stop does not read them again
	listening   bool               // a process of the lab has been started: no engine is fetched or started after it
}

// Begin makes a run and nothing else: its directory, fresh; the run's authority; and the launcher's own certificate,
// the one its probe calls with. No engine is fetched and no process started here.
func Begin(ctx context.Context, o Options) (*Run, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	dir, owned := o.Dir, false
	if dir == "" {
		dir, owned = filepath.Join(os.TempDir(), "vcx-run-"+strconv.Itoa(os.Getpid())), true
		if err := os.RemoveAll(dir); err != nil {
			return nil, err
		}
		if err := os.Mkdir(dir, 0o700); err != nil {
			return nil, err
		}
	} else if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		return nil, fmt.Errorf("launcher: the run's directory %s is not a directory that is there", dir)
	}
	cache := o.Cache
	var err error
	if cache == "" {
		if cache, err = labconfig.EngineCache(labconfig.Environ()); err != nil {
			return nil, err
		}
	}
	source := o.Source
	if source == (Source{}) {
		source = Publishers()
	}
	release := o.release
	if release == nil {
		release = func(engine Engine) (Release, error) { return ReleaseOf(engine, Platform()) }
	}
	authority, err := labtls.NewAuthority()
	if err != nil {
		return nil, err
	}
	probe, err := authority.Issue(labtls.Launcher)
	if err != nil {
		return nil, err
	}
	secret, err := newSecret()
	if err != nil {
		return nil, err
	}
	token, err := newSecret()
	if err != nil {
		return nil, err
	}
	r := &Run{
		dir: dir, owned: owned, cache: cache, source: source, release: release, out: o.Out, grace: o.grace,
		authority: authority, materials: map[labtls.Name]*labtls.Material{labtls.Launcher: probe},
		secrets: labconfig.Values{labconfig.JWTSecretVar: secret, labconfig.InternalTokenVar: token},
	}
	if r.grace == 0 {
		r.grace = Grace
	}
	return r, nil
}

// Dir is the run's directory.
func (r *Run) Dir() string {
	return r.dir
}

// Engines starts the lab's engines for the run, all of them when none is named. Both are fetched and checked before
// one is started, since an engine listens and the downloads finish before any listener opens. After a process of the
// lab has been started none is, and the error says so with ErrOrder.
func (r *Run) Engines(ctx context.Context, engines ...Engine) ([]*Instance, error) {
	if len(engines) == 0 {
		engines = Engines()
	}
	if r.listening {
		return nil, fmt.Errorf("%w: the engines are fetched and started before any process of the lab", ErrOrder)
	}
	bins := make([]string, len(engines))
	for i, engine := range engines {
		release, err := r.release(engine)
		if err != nil {
			return nil, err
		}
		if bins[i], err = Fetch(ctx, release, r.cache, r.source); err != nil {
			return nil, err
		}
	}
	var started []*Instance
	for i, engine := range engines {
		release, _ := r.release(engine)
		instance, err := r.startEngine(ctx, release, bins[i])
		if err != nil {
			// The one that failed is stopped already; those before it are told to end, and a kill is named with the error.
			var leftovers []error
			for j := len(started) - 1; j >= 0; j-- {
				grace, cancel := context.WithTimeout(ctx, r.grace)
				notEnded := started[j].proc.Stop(grace)
				cancel()
				leftovers = append(leftovers, notEnded)
			}
			// The directories the engines were prepared on go with them.
			for _, engine := range engines[:i+1] {
				os.RemoveAll(filepath.Join(r.dir, string(engine)))
			}
			return nil, errors.Join(append([]error{err}, leftovers...)...)
		}
		started = append(started, instance)
		r.enginesOf(instance)
	}
	return started, nil
}

// enginesOf takes an engine the run started.
func (r *Run) enginesOf(instance *Instance) {
	r.engines = append(r.engines, instance)
	r.processes = append(r.processes, instance.proc)
	r.made = append(r.made, instance.Dir)
}

// forget takes out of the run's processes one that has ended and been waited for, MySQL's initialization: the stop
// has nothing left to do for it, and reports nothing of its end.
func (r *Run) forget(p *Process) {
	for i, one := range r.processes {
		if one == p {
			r.processes = append(r.processes[:i], r.processes[i+1:]...)
			return
		}
	}
}

// Material is what the run gives a process: its certificate and key, and the run's authority. It is issued at the
// first ask and the same after, so that a caller may call with the certificate a service was given, as a health
// probe does with the launcher's.
func (r *Run) Material(name labtls.Name) (*labtls.Material, error) {
	if material, ok := r.materials[name]; ok {
		return material, nil
	}
	material, err := r.authority.Issue(name)
	if err != nil {
		return nil, err
	}
	r.materials[name] = material
	return material, nil
}

// InternalToken is the run's token of the system, which a gateway sends in the x-internal-token metadata. It is for
// whoever holds the run in process, as the harness does to call as the gateway; it is never written anywhere.
func (r *Run) InternalToken() []byte {
	return []byte(r.secrets[labconfig.InternalTokenVar])
}

// JWTSecret is the run's secret the services sign and verify the session tokens with. It is for whoever holds the run in
// process, as the harness does to sign a caller's token for a test; it is never written anywhere.
func (r *Run) JWTSecret() []byte {
	return []byte(r.secrets[labconfig.JWTSecretVar])
}

// Stop ends the run. The processes are stopped in the reverse of the order they were started, each told to end and
// waited for, as service-communication section 11 orders them; then what the run made in its directory is removed,
// the engines' data and a person's files, and the directory itself when the run made it. Once every process has
// stopped, the outbound records are read: those the processes of the lab handed back on their record pipes, those of
// the probes that waited for the engines, and those the run keeps. The error joins what went wrong: a process that had
// to be killed, with ErrKilled; one that ended before the stop and whose own Stop was not called, with ErrEnded, so
// that a caller which expected the end says so by calling it; a record that is not the loopback's alone, or one that a
// process this stop ended did not give, with ErrRecord; a directory that would not go. A process the caller itself
// stopped, by Process.Stop, owes no record: a kill and an end at its start leave none to give, and one it gave is read
// all the same. A second call has nothing left to do.
func (r *Run) Stop(ctx context.Context) error {
	var errs []error
	for i := len(r.processes) - 1; i >= 0; i-- {
		p := r.processes[i]
		if p.stopped {
			continue
		}
		p.told = true
		if ended, how := p.Exited(); ended {
			p.stopped = true
			if how != nil {
				errs = append(errs, fmt.Errorf("%w: %s: %v", ErrEnded, p.Name, how))
			} else {
				errs = append(errs, fmt.Errorf("%w: %s", ErrEnded, p.Name))
			}
			continue
		}
		wait, cancel := context.WithTimeout(ctx, r.grace)
		err := p.Stop(wait)
		cancel()
		if err != nil {
			errs = append(errs, err)
		}
	}
	errs = append(errs, r.readRecords(ctx)...)
	for i := len(r.made) - 1; i >= 0; i-- {
		if err := os.RemoveAll(r.made[i]); err != nil {
			errs = append(errs, err)
		}
	}
	if r.owned {
		if err := os.RemoveAll(r.dir); err != nil {
			errs = append(errs, err)
		}
	}
	r.processes, r.made = nil, nil
	return errors.Join(errs...)
}

// newSecret is a secret of a run: random, MinSecret bytes at the least, as text.
func newSecret() (string, error) {
	raw := make([]byte, labconfig.MinSecret)
	if _, err := rand.Read(raw); err != nil {
		return "", fmt.Errorf("launcher: a secret of the run: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(raw), nil
}
