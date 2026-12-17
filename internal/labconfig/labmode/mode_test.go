// key-only: internal/labconfig/labmode/mode_test.go

package labmode

import (
	"errors"
	"log/slog"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/zazzcode/VCX-go/internal/labconfig"
)

// TestParse: nothing in the variable and vulnerable run the process vulnerable, and safe runs it safe; any other
// value, in any other case or spelling, is an error naming the variable and the value, and is never read as a mode
// (001a AC2; the default is the owner's word of 2026-12-17).
func TestParse(t *testing.T) {
	for _, c := range []struct {
		name       string
		values     labconfig.Values
		vulnerable bool
		refused    string // the value the error is to name; empty when none is refused
	}{
		{"nothing in the variable", labconfig.Values{}, true, ""},
		{"safe", labconfig.Values{Var: Safe}, false, ""},
		{"vulnerable", labconfig.Values{Var: Vulnerable}, true, ""},
		{"Vulnerable, a capital", labconfig.Values{Var: "Vulnerable"}, false, "Vulnerable"},
		{"a space before vulnerable", labconfig.Values{Var: " vulnerable"}, false, " vulnerable"},
		{"a space after vulnerable", labconfig.Values{Var: "vulnerable "}, false, "vulnerable "},
		{"bogus", labconfig.Values{Var: "bogus"}, false, "bogus"},
	} {
		t.Run(c.name, func(t *testing.T) {
			vulnerable, err := Parse(c.values)
			if c.refused == "" {
				if err != nil || vulnerable != c.vulnerable {
					t.Errorf("Parse answered %t, %v; %t and no error were expected", vulnerable, err, c.vulnerable)
				}
				return
			}
			if err == nil || vulnerable {
				t.Fatalf("Parse answered %t, %v for %s; false and an error were expected", vulnerable, err, strconv.Quote(c.refused))
			}
			for _, named := range []string{Var, strconv.Quote(c.refused)} {
				if !strings.Contains(err.Error(), named) {
					t.Errorf("the error %q does not name %s", err, named)
				}
			}
		})
	}
}

// endsNow is set on the run of go test that the test below starts: it tells the test in that run that it is the process
// to be ended.
const endsNow = "LABMODE_TEST_ENDS_NOW"

// TestReadEndsTheProcess: Read, on a value that is neither, ends the process with the status 1 after one line that names
// the variable and the value (001a D-1). A process cannot be ended and its test go on, so it is proven on a process of its
// own: the test starts go test -run for itself with a variable set, and in that run Read is called here; the status of
// the command and the lines it wrote are read by the test that started it.
func TestReadEndsTheProcess(t *testing.T) {
	if os.Getenv(endsNow) != "" {
		// The process to be ended. The logger of the run is one whose line holds no moment, so that the line is one a test
		// can hold whole.
		slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, nil)))
		_ = Read(labconfig.Values{Var: "bogus"})
		os.Exit(0) // Read answered: the test that started this run reads a status that is not 1
	}
	goBin, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(goBin, "test", "-count=1", "-run", "^TestReadEndsTheProcess$", ".")
	cmd.Env = append(slices.DeleteFunc(slices.Clone(os.Environ()), func(one string) bool { return strings.HasPrefix(one, "GOWORK=") }),
		"GOWORK=off", endsNow+"=1")
	out, err := cmd.CombinedOutput()
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 1 {
		t.Fatalf("the run of go test answered %v, and its process was to end with the status 1; it wrote:\n%s", err, out)
	}
	if strings.Contains(string(out), "--- FAIL") {
		t.Fatalf("the test failed in the run instead of its process being ended; it wrote:\n%s", out)
	}
	// The line, once: what the process wrote of the refusal, naming the variable and the value.
	want := `level=ERROR msg="the lab cannot start" error="labmode: ` + Var + ` is \"bogus\"; ` + Safe + ` or ` + Vulnerable + `"`
	if n := strings.Count(string(out), want); n != 1 {
		t.Errorf("%d line(s) of the run hold %q, where exactly one was expected; it wrote:\n%s", n, want, out)
	}
	if n := strings.Count(string(out), "the lab cannot start"); n != 1 {
		t.Errorf("%d line(s) of the run name the refusal, where one was expected; it wrote:\n%s", n, out)
	}
}
