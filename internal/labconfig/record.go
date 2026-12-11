package labconfig

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"syscall"
)

// RecordFD is the descriptor the launcher gives a process of the lab beside its standard input: the write end of a
// second pipe, on which the process hands its outbound record back when it stops. It is 3, the one after the three
// standard streams.
const RecordFD = 3

// A Record is what a process of the lab asked for outside itself, as it hands it back at its stop: each address it
// dialed and each name it looked up, in order, whether or not the dial was allowed. The launcher reads it at the stop,
// where it is to hold the loopback alone.
type Record struct {
	Dialed   []string `json:"dialed"`
	LookedUp []string `json:"looked_up"`
}

// WriteRecord writes a record to w, the launcher's record pipe, as one line: a JSON object of the addresses dialed, in
// order, and of the names looked up.
func WriteRecord(w io.Writer, dialed, lookedUp []string) error {
	if dialed == nil {
		dialed = []string{}
	}
	if lookedUp == nil {
		lookedUp = []string{}
	}
	line, err := json.Marshal(Record{Dialed: dialed, LookedUp: lookedUp})
	if err != nil {
		return fmt.Errorf("labconfig: the record: %w", err)
	}
	if _, err := w.Write(append(line, '\n')); err != nil {
		return fmt.Errorf("labconfig: the record pipe: %w", err)
	}
	return nil
}

// HandBack writes this process's record to the launcher: what the process kept of its recorder, the addresses it dialed
// and the names it looked up. A process calls it once, at its stop. One started without the launcher has no record pipe
// and fails nothing: the descriptor names no pipe there, or names something else, and nothing is written.
func HandBack(dialed, lookedUp []string) error {
	var st syscall.Stat_t
	if err := syscall.Fstat(RecordFD, &st); err != nil || st.Mode&syscall.S_IFMT != syscall.S_IFIFO {
		return nil
	}
	pipe := os.NewFile(uintptr(RecordFD), "record")
	if pipe == nil {
		return nil
	}
	defer pipe.Close()
	return WriteRecord(pipe, dialed, lookedUp)
}
