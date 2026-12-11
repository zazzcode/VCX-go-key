package labconfig

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
)

// The three entries of the pipe that carry a process's key material, each PEM: its certificate, its key, and the
// authority's certificate. They are read by labtls.FromLauncher.
const (
	CertificateVar = "TLS_CERTIFICATE"
	KeyVar         = "TLS_KEY"
	AuthorityVar   = "TLS_AUTHORITY"
)

// MaxPipe is the most the launcher's pipe holds: the settings of one process, a few kilobytes.
const MaxPipe = 64 << 10

// Pipe reads the settings the launcher hands this process on its standard input, which is the launcher's pipe: the
// process's key material, the run's two secrets and its own settings, as one JSON object of names to values, read to
// the pipe's end. A process started without the launcher is refused here, before it listens, and is not left waiting
// on a terminal: the standard input is not a pipe, or the pipe is empty or holds no settings.
func Pipe() (Values, error) {
	info, err := os.Stdin.Stat()
	if err != nil {
		return nil, fmt.Errorf("labconfig: no pipe from the launcher: %w", err)
	}
	if info.Mode()&os.ModeCharDevice != 0 {
		return nil, errors.New("labconfig: no pipe from the launcher: the standard input is not a pipe")
	}
	return FromPipe(os.Stdin)
}

// FromPipe reads a pipe's settings from r, as Pipe reads them from the standard input. A test of a process hands it
// what the launcher would.
func FromPipe(r io.Reader) (Values, error) {
	data, err := io.ReadAll(io.LimitReader(r, MaxPipe+1))
	if err != nil {
		return nil, fmt.Errorf("labconfig: the pipe: %w", err)
	}
	if len(data) > MaxPipe {
		return nil, fmt.Errorf("labconfig: the pipe holds more than %d bytes", MaxPipe)
	}
	if len(data) == 0 {
		return nil, errors.New("labconfig: the pipe is empty: the process was not started by the launcher")
	}
	v := Values{}
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, fmt.Errorf("labconfig: the pipe does not hold settings: %w", err)
	}
	return v, nil
}

// ToPipe writes settings to w as the launcher hands them to a process: what FromPipe reads back.
func ToPipe(w io.Writer, v Values) error {
	data, err := json.Marshal(v)
	if err != nil {
		return fmt.Errorf("labconfig: the settings: %w", err)
	}
	if _, err := w.Write(data); err != nil {
		return fmt.Errorf("labconfig: the pipe: %w", err)
	}
	return nil
}
