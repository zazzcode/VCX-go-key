package launcher

import (
	"context"
	"fmt"
	"io"
	"os/exec"
	"strings"
	"sync"
	"syscall"
)

// tailSize is how much of a process's output is kept, its last bytes, for an error.
const tailSize = 4096

// A Process is one the launcher started and will stop: an engine, MySQL's initialization of its directory, or a service
// of the lab.
type Process struct {
	Name    string // what an error calls it: its engine, or the name on its certificate
	cmd     *exec.Cmd
	tail    *tail
	done    chan struct{} // closed once the process has ended and been waited for
	err     error         // how Wait answered, once done is closed
	stopped bool          // the launcher has told it to stop, or found it ended
}

// start runs a command as a process of the lab, in its own process group: an interrupt sent to the group the
// launcher itself runs in, Ctrl-C in a terminal, reaches the launcher alone, and the stop is the launcher's, in the
// order of service-communication section 11. What the process writes is kept for an error, and copied to out when out
// is not nil. The process is waited for from the start, so one that ends by itself is seen.
func start(ctx context.Context, name, bin string, args []string, stdin io.Reader, out io.Writer) (*Process, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	kept := &tail{out: out}
	cmd := exec.Command(bin, args...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = stdin, kept, kept
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("launcher: %s did not start: %w", name, err)
	}
	p := &Process{Name: name, cmd: cmd, tail: kept, done: make(chan struct{})}
	go func() {
		p.err = cmd.Wait()
		close(p.done)
	}()
	return p, nil
}

// Pid is the process's.
func (p *Process) Pid() int {
	return p.cmd.Process.Pid
}

// Tail is the last of what the process wrote.
func (p *Process) Tail() string {
	return p.tail.String()
}

// Exited says whether the process has ended, and when it has, how: nil for an exit of 0, its status or signal
// otherwise.
func (p *Process) Exited() (ended bool, err error) {
	select {
	case <-p.done:
		return true, p.err
	default:
		return false, nil
	}
}

// Stop tells the process to end, with SIGTERM, and waits for it until ctx is done. A process that has not ended by
// then is killed, and the error says so with ErrKilled: a kill is the last resort, and a failure the test or the run
// names. A process that has already ended is left as it is, and nothing is reported here.
func (p *Process) Stop(ctx context.Context) error {
	select {
	case <-p.done:
		p.stopped = true
		return nil
	default:
	}
	if err := p.cmd.Process.Signal(syscall.SIGTERM); err != nil {
		if ended, _ := p.Exited(); ended {
			p.stopped = true
			return nil
		}
		return fmt.Errorf("launcher: %s, pid %d, could not be told to end: %w", p.Name, p.Pid(), err)
	}
	select {
	case <-p.done:
	case <-ctx.Done():
		_ = p.cmd.Process.Kill()
		<-p.done
		p.stopped = true
		return fmt.Errorf("%w: %s, pid %d, in %s; its last output:\n%s", ErrKilled, p.Name, p.Pid(), ctx.Err(), p.tail.String())
	}
	p.stopped = true
	return nil
}

// A tail keeps the last of what is written to it, and writes it on to out when there is one. A process's output and
// its error streams reach it from two goroutines of os/exec's, so every write is under the one lock.
type tail struct {
	mu  sync.Mutex
	b   []byte
	out io.Writer
}

func (t *tail) Write(p []byte) (int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.b = append(t.b, p...)
	if len(t.b) > tailSize {
		t.b = append(t.b[:0], t.b[len(t.b)-tailSize:]...)
	}
	if t.out != nil {
		return t.out.Write(p)
	}
	return len(p), nil
}

// String is what was kept, its end made even.
func (t *tail) String() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	return strings.Trim(string(t.b), "\n")
}
