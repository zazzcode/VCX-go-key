package launcher

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/zazzcode/VCX-go/internal/labconfig"
	"github.com/zazzcode/VCX-go/internal/labnet"
)

// StartTimeout is how long an engine is given from its start until it listens, and MySQL, before it is started, to
// initialize its directory. A variable for a test to shorten.
var StartTimeout = 60 * time.Second

// An Instance is an engine a run started: where it listens, on the loopback, and the directory it keeps its data in.
type Instance struct {
	Engine Engine
	Addr   string // 127.0.0.1:<port>, as a service is given it
	Dir    string // its data directory, in the run's directory
	proc   *Process
	// The outbound record of the probe that waited for the engine to listen: the addresses it dialed, to be read at
	// the stop, where they are that one address, as the outbound record of every process of the lab holds the loopback
	// alone.
	record *labnet.Recorder
}

// Pid is the engine's process id.
func (i *Instance) Pid() int {
	return i.proc.Pid()
}

// startEngine starts an engine from its executable, on a free port of the loopback, on a fresh directory of its own
// in the run's directory. MySQL is first told to initialize that directory, with an empty password for its root
// account: the account exists for minutes, on the loopback. Every listener of the engine is on 127.0.0.1: MySQL's X
// plugin is switched off, since with it on mysqld opens a second listener on every interface, and neither engine is
// given a socket or a pid file outside its directory. An engine that ends before it listens, or that does not listen in
// StartTimeout, is stopped and named, with the last of what it wrote.
func (r *Run) startEngine(ctx context.Context, release Release, bin string) (*Instance, error) {
	port, err := FreePort()
	if err != nil {
		return nil, err
	}
	data := filepath.Join(r.dir, string(release.Engine))
	if err := os.MkdirAll(data, 0o700); err != nil {
		return nil, err
	}
	var args []string
	switch release.Engine {
	case MongoDB:
		args = []string{"--dbpath", data, "--bind_ip", labconfig.Loopback, "--port", strconv.Itoa(port), "--nounixsocket"}
	case MySQL:
		if err := r.initialize(ctx, bin, data); err != nil {
			return nil, err
		}
		args = []string{
			"--no-defaults", "--datadir=" + data, "--bind-address=" + labconfig.Loopback, "--port=" + strconv.Itoa(port),
			"--socket=" + filepath.Join(data, "mysql.sock"), "--pid-file=" + filepath.Join(data, "mysqld.pid"),
			"--mysqlx=OFF", "--skip-log-bin",
		}
	default:
		return nil, fmt.Errorf("launcher: %q is not one of the lab's engines", release.Engine)
	}
	proc, err := start(ctx, string(release.Engine), bin, args, nil, r.out, nil)
	if err != nil {
		return nil, err
	}
	i := &Instance{Engine: release.Engine, Addr: net.JoinHostPort(labconfig.Loopback, strconv.Itoa(port)), Dir: data, proc: proc}
	if err := i.listen(ctx); err != nil {
		grace, cancel := context.WithTimeout(ctx, StartTimeout/4)
		notEnded := proc.Stop(grace)
		cancel()
		return nil, errors.Join(err, notEnded)
	}
	return i, nil
}

// initialize is `mysqld --initialize-insecure` into a fresh data directory. While it lasts the process is one of the
// run's, as the engine is once it is started: begun under the run's context, in a process group of its own, and among
// the processes the stop reaches. It is given StartTimeout. One that has not ended when the context ends or the
// timeout passes is told to end, given the run's grace, and killed if it has not ended then, as the stop does; the
// error names the engine, the context's error or how the process ended, a kill with ErrKilled, and the last of what it
// wrote. When this answers the process has ended and been waited for, and is out of the run's processes: the stop
// reports nothing of it.
func (r *Run) initialize(ctx context.Context, bin, data string) error {
	ctx, cancel := context.WithTimeout(ctx, StartTimeout)
	defer cancel()
	name := string(MySQL)
	proc, err := start(ctx, name, bin, []string{"--no-defaults", "--initialize-insecure", "--datadir=" + data}, nil, r.out, nil)
	if err != nil {
		return err
	}
	r.processes = append(r.processes, proc)
	defer r.forget(proc)
	select {
	case <-proc.done:
	case <-ctx.Done():
		// Its grace is its own: a context that has ended does not cut it, or the signal would be a kill at once.
		wait, free := context.WithTimeout(context.WithoutCancel(ctx), r.grace)
		notEnded := proc.Stop(wait)
		free()
		cause := fmt.Errorf("launcher: %s did not initialize its directory: %w", name, ctx.Err())
		if notEnded == nil {
			cause = fmt.Errorf("%w; it wrote:\n%s", cause, proc.Tail())
		}
		return errors.Join(cause, notEnded)
	}
	if _, how := proc.Exited(); how != nil {
		return fmt.Errorf("launcher: %s did not initialize its directory: %w; it wrote:\n%s", name, how, proc.Tail())
	}
	return nil
}

// listen waits until the engine accepts a connection on its address, until it ends, or until ctx is done. The
// connection is made with the lab's dialer, as every dial is, and reaches that one address; the probe's record of what
// it dialed is kept on the instance, to be read at the stop.
func (i *Instance) listen(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, StartTimeout)
	defer cancel()
	origin, err := labnet.OriginsOf(i.Addr)
	if err != nil {
		return err
	}
	i.record = labnet.NewRecorder()
	dialer := i.record.Dialer(origin...)
	for {
		conn, err := dialer.DialContext(ctx, "tcp", i.Addr)
		if err == nil {
			return conn.Close()
		}
		if ended, how := i.proc.Exited(); ended {
			return fmt.Errorf("launcher: %s ended before it listened on %s: %v; its last output:\n%s", i.Engine, i.Addr, how, i.proc.Tail())
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("launcher: %s did not listen on %s: %v; its last output:\n%s", i.Engine, i.Addr, ctx.Err(), i.proc.Tail())
		case <-time.After(100 * time.Millisecond):
		}
	}
}

// FreePort is a port nothing holds on the loopback: a listener is opened on 127.0.0.1:0 to learn it and closed at
// once, for an engine, or a service under test, to open its own listener on it.
func FreePort() (int, error) {
	listener, err := net.Listen("tcp", net.JoinHostPort(labconfig.Loopback, "0"))
	if err != nil {
		return 0, fmt.Errorf("launcher: no free port on the loopback: %w", err)
	}
	defer listener.Close()
	port := listener.Addr().(*net.TCPAddr).Port
	return port, nil
}
