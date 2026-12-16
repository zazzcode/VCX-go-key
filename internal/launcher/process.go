package launcher

import (
	"context"
	"fmt"
	"io"
	"os"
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
	killed  bool          // the stop had to kill it
	told    bool          // the run's stop told it to end, or found it ended undeclared: its record is looked for
	// What the process handed back on its record pipe, for a process of the lab alone: its last line, once the pipe has
	// been read to its end. An engine and MySQL's initialization are given no pipe.
	record *handedBack
}

// A handedBack is the read of one process's record pipe, the write end of which the launcher gives a process of the lab
// as an extra file descriptor: the process writes its outbound record there once, as one line, when it stops, and the
// launcher keeps the last line it wrote.
type handedBack struct {
	line string
	read chan struct{} // closed once the pipe has been read to its end
}

// start runs a command as a process of the lab, in its own process group: an interrupt sent to the group the
// launcher itself runs in, Ctrl-C in a terminal, reaches the launcher alone, and the stop is the launcher's, in the
// order of service-communication section 11. What the process writes is kept for an error, and copied to out when out
// is not nil. The process is waited for from the start, so one that ends by itself is seen. back, when not nil, is the
// write end of the record pipe, given to the process as its descriptor number labconfig.RecordFD; the launcher closes
// its own copy once the process is started, so that the pipe's end comes when the process has ended.
func start(ctx context.Context, name, bin string, args []string, stdin io.Reader, out io.Writer, back *os.File) (*Process, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	kept := &tail{out: out}
	cmd := exec.Command(bin, args...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = stdin, kept, kept
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	var record *handedBack
	if back != nil {
		cmd.ExtraFiles = []*os.File{back}
		record = &handedBack{read: make(chan struct{})}
	}
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("launcher: %s did not start: %w", name, err)
	}
	p := &Process{Name: name, cmd: cmd, tail: kept, done: make(chan struct{}), record: record}
	go func() {
		p.err = cmd.Wait()
		close(p.done)
	}()
	return p, nil
}

// keeps reads the record pipe to its end, which comes once the process has ended and nothing else holds the write end,
// and keeps its last line. front is closed when it has been read.
func (p *Process) keeps(front *os.File) {
	data, _ := io.ReadAll(front)
	_ = front.Close()
	p.record.line = lastLine(data)
	close(p.record.read)
}

// lastLine is the last line of what a record pipe was written, its end made even; a pipe that ends mid-line keeps that
// line, as a process that was cut short leaves it.
func lastLine(data []byte) string {
	lines := strings.Split(strings.Trim(string(data), "\n"), "\n")
	return strings.TrimSpace(lines[len(lines)-1])
}

// Pid is the process's.
func (p *Process) Pid() int {
	return p.cmd.Process.Pid
}

// Tail is the last of what the process wrote.
func (p *Process) Tail() string {
	return p.tail.String()
}

// Exited says whether the process has ended and been waited for, and when it has, how: nil for an exit of 0, its status
// or signal otherwise.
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
// names. A process that has already ended is left as it is, and nothing is reported here. One that ended after done was
// read and before the signal reached it is among them: the signal is refused, os.ErrProcessDone, and its end is waited
// for as after a signal that was taken, for done closes only once the wait for the process has returned. Only a context
// that ends before the end is seen is reported, with its cause.
func (p *Process) Stop(ctx context.Context) error {
	select {
	case <-p.done:
		p.stopped = true
		return nil
	default:
	}
	if err := p.cmd.Process.Signal(syscall.SIGTERM); err != nil {
		select {
		case <-p.done:
		case <-ctx.Done():
			// Nothing is read of the process's output here: the wait for it may be held by the writing of that output,
			// which is made under the lock its last bytes are kept under.
			return fmt.Errorf("launcher: %s, pid %d, could not be told to end: %w; its end was not seen before the context ended: %w", p.Name, p.Pid(), err, ctx.Err())
		}
		p.stopped = true
		return nil
	}
	select {
	case <-p.done:
	case <-ctx.Done():
		_ = p.cmd.Process.Kill()
		<-p.done
		p.stopped, p.killed = true, true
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
