// Package launcher fetches the lab's two engines and starts and stops the lab's processes, leaving nothing behind.
//
// A run of the lab is started, exercised and stopped, and nothing of it persists. The launcher fetches MongoDB and
// MySQL once per machine into a cache directory, checks each against digests pinned here, gives each a fresh data
// directory in the run's directory, starts every process of the lab and stops them in order, and removes the run's
// directory. It makes the run's authority, every certificate and the two secrets in memory, and hands each process its
// own on a pipe: a service's key and the secrets are never written.
//
// Every client of the lab dials the loopback but two, and both are here: the downloads of the engines. They finish
// before any listener opens and before any recorder exists, so they are made with this package's own client and not
// with internal/labnet's, which records what it is asked for and reaches the loopback alone (ADR-005's consequences).
package launcher

import "errors"

var (
	// ErrDigest says that a file is not the one its release pins: the archive a source served, or the executable the
	// cache held.
	ErrDigest = errors.New("launcher: a file is not the one pinned")
	// ErrOrder says that something was asked of a run at a point it no longer allows: an engine after a process of the
	// lab listens.
	ErrOrder = errors.New("launcher: asked of a run out of order")
	// ErrEnded says that a process ended before the launcher stopped it.
	ErrEnded = errors.New("launcher: a process ended before the stop")
	// ErrKilled says that a process did not end when it was told to and was killed. A kill is the last resort, and a
	// failure the test or the run names.
	ErrKilled = errors.New("launcher: a process did not end when it was told to, and was killed")
	// ErrRecord says that an outbound record is not what the lab leaves: a process of the lab gave none back at its stop,
	// or a record holds an address that is not on the loopback or a name that was looked up.
	ErrRecord = errors.New("launcher: an outbound record is not what the lab leaves")
)
