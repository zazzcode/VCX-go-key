package labconfig_test

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/VCX-go/internal/labconfig"
)

// helperVar makes the test binary the process TestHandBackWritesToTheRecordPipeAlone starts; its value names the case.
const helperVar = "LABCONFIG_RECORD_HELPER"

// TestWriteRecordWritesOneLineThatReadsBackInOrder: a record is one line, a JSON object of the addresses dialed, in
// order, and of the names looked up; a record of nothing holds two empty lists.
func TestWriteRecordWritesOneLineThatReadsBackInOrder(t *testing.T) {
	var out strings.Builder
	dialed := []string{"127.0.0.1:3102", "127.0.0.1:3101"}
	lookedUp := []string{"localhost:80"}
	if err := labconfig.WriteRecord(&out, dialed, lookedUp); err != nil {
		t.Fatalf("WriteRecord: %v", err)
	}
	written := out.String()
	if lines := strings.Count(written, "\n"); lines != 1 || !strings.HasSuffix(written, "\n") {
		t.Errorf("the record is written as %d line(s), the last not ending: %q", lines, written)
	}
	var record labconfig.Record
	if err := json.Unmarshal([]byte(written), &record); err != nil {
		t.Fatalf("the line written does not read back as a record: %v", err)
	}
	if !slices.Equal(record.Dialed, dialed) || !slices.Equal(record.LookedUp, lookedUp) {
		t.Errorf("the record reads back as %q and %q, not as written, in order", record.Dialed, record.LookedUp)
	}
	out.Reset()
	if err := labconfig.WriteRecord(&out, nil, nil); err != nil {
		t.Fatalf("WriteRecord of a record that holds nothing: %v", err)
	}
	if want := `{"dialed":[],"looked_up":[]}` + "\n"; out.String() != want {
		t.Errorf("a record that holds nothing is written as %q, not as %q", out.String(), want)
	}
}

// TestHandBackWritesToTheRecordPipeAlone: the record is written to the pipe the launcher gives on its descriptor and to
// nothing else. A process started without that pipe fails nothing and writes nothing, with the descriptor closed and
// with a file on it.
func TestHandBackWritesToTheRecordPipeAlone(t *testing.T) {
	helper := func(fds ...*os.File) ([]byte, error) {
		cmd := exec.Command(os.Args[0], "-test.run=^TestHelperHandBack$")
		cmd.Env = append(os.Environ(), helperVar+"=1")
		cmd.ExtraFiles = fds
		return cmd.CombinedOutput()
	}
	front, back, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer front.Close()
	out, err := helper(back)
	if closed := back.Close(); err == nil {
		err = closed
	}
	if err != nil {
		t.Fatalf("the helper, given the record pipe: %v\n%s", err, out)
	}
	line, err := io.ReadAll(front)
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"dialed":["127.0.0.1:1"],"looked_up":[]}` + "\n"; string(line) != want {
		t.Errorf("the record pipe was written %q, not %q", line, want)
	}

	if out, err := helper(); err != nil {
		t.Errorf("the helper, given no record pipe, answered %v\n%s", err, out)
	}
	name := filepath.Join(t.TempDir(), "not-a-pipe")
	if err := os.WriteFile(name, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	file, err := os.OpenFile(name, os.O_RDWR, 0)
	if err != nil {
		t.Fatal(err)
	}
	out, err = helper(file)
	if closed := file.Close(); err == nil {
		err = closed
	}
	if err != nil {
		t.Errorf("the helper, given a file for its record pipe, answered %v\n%s", err, out)
	}
	if kept, _ := os.ReadFile(name); len(kept) != 0 {
		t.Errorf("a file that is not a pipe was written %q", kept)
	}
}

// TestHelperHandBack is not a test: it is the process the test above starts. Started with the variable set, it hands a
// record back and ends by 0 when that failed nothing and by 1 otherwise; without the variable, it ends at once.
func TestHelperHandBack(t *testing.T) {
	if os.Getenv(helperVar) == "" {
		return
	}
	if err := labconfig.HandBack([]string{"127.0.0.1:1"}, nil); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	os.Exit(0)
}
