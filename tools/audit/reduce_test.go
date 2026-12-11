// key-only: tools/audit/reduce_test.go

package main

import (
	"bytes"
	"context"
	"errors"
	"github.com/zazzcode/VCX-go/tools/groundtruth"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTheReductionGivesARowOfEachReachability(t *testing.T) {
	rows, err := reduce([]byte(answerThree))
	if err != nil {
		t.Fatalf("reduce: %v", err)
	}
	// By module and then by advisory, whatever order the tool wrote in; each with its version, its fix and the highest
	// reachability of its findings; no file and no position.
	want := []Row{rowRequired, rowImported, rowCalled}
	if text(t, rows) != text(t, want) {
		t.Fatalf("the rows are\n  %s\nand not\n  %s", text(t, rows), text(t, want))
	}
}

func TestOneAdvisoryAtThreeLevelsIsOneRowAndTheLibraryNamesTheGoVersion(t *testing.T) {
	rows, err := reduce([]byte(answerStandardLibrary))
	if err != nil {
		t.Fatalf("reduce: %v", err)
	}
	if text(t, rows) != text(t, []Row{rowLibrary}) {
		t.Fatalf("called in the module, the row is %s", text(t, rows))
	}
	rows, err = reduce([]byte(answerStandardLibraryAlone))
	if err != nil {
		t.Fatalf("reduce: %v", err)
	}
	alone := Row{Module: standard, Version: "go1.27.3", Advisory: "GO-2026-0004", Fixed: "go1.27.4", Reachability: required}
	if text(t, rows) != text(t, []Row{alone}) {
		t.Fatalf("required alone, the row is %s", text(t, rows))
	}
}

func TestTheRowsAreTheSameWhateverOrderTheToolWritesIn(t *testing.T) {
	one, err := reduce([]byte(answerThree))
	if err != nil {
		t.Fatalf("reduce: %v", err)
	}
	other, err := reduce([]byte(answerThreeOtherOrder))
	if err != nil {
		t.Fatalf("reduce the other: %v", err)
	}
	if text(t, one) != text(t, other) {
		t.Fatalf("the rows differ:\n  %s\n  %s", text(t, one), text(t, other))
	}
	none, err := reduce([]byte(answerNothing))
	if err != nil || len(none) != 0 {
		t.Fatalf("an answer without a finding gives %s and %v", text(t, none), err)
	}
}

func TestWhatIsNotTheToolsJSONIsRefused(t *testing.T) {
	for name, answer := range map[string][]byte{
		"nothing":           nil,
		"blank lines":       []byte("\n \n"),
		"not an object":     []byte(configuration + "\ngo: no such tool\n"),
		"cut in the middle": []byte(configuration + "\n{\"finding\":"),
		"an array":          []byte("[]"),
	} {
		if rows, err := reduce(answer); err == nil || rows != nil {
			t.Errorf("%s: reduce answers %s and %v, and is to refuse it", name, text(t, rows), err)
		}
	}
	if _, err := reduce(nil); err == nil || !strings.Contains(err.Error(), "wrote nothing") {
		t.Errorf("an empty answer: %v, and the error is to say the tool wrote nothing", err)
	}
}

func TestWhatTheRunnerAnswers(t *testing.T) {
	stopped := errors.New("exit status 1")
	for _, c := range []struct {
		name     string
		out      []byte
		err      error
		problem  string
		answered bool
		said     string
	}{
		{"a tool that found something ends with another status", []byte(answerThree), errors.New("exit status 3"), "", true, ""},
		{"a tool that found nothing ends with 0", []byte(answerNothing), nil, "", true, ""},
		{"a tool that stopped after its configuration", []byte(answerConfigurationAlone), stopped,
			"govulncheck: loading packages: \nThere are errors with the provided package patterns:\n", false,
			"govulncheck ended with exit status 1: govulncheck: loading packages: There are errors with the provided package patterns:"},
		{"a tool that wrote nothing", nil, stopped, "", false, "govulncheck ended with exit status 1, and govulncheck wrote nothing: "},
		{"a tool that wrote what is not its JSON", []byte("go: no such tool"), nil, "", false, "not its JSON"},
	} {
		out, err := answer(c.out, c.err, c.problem)
		if c.answered {
			if err != nil || !bytes.Equal(out, c.out) {
				t.Errorf("%s: answered %q and %v, and is to answer what the tool wrote", c.name, out, err)
			}
			continue
		}
		if err == nil || out != nil {
			t.Errorf("%s: answered %q and %v, and is to refuse it", c.name, out, err)
			continue
		}
		if !strings.Contains(err.Error(), c.said) || strings.Contains(err.Error(), "\n") {
			t.Errorf("%s: the error is %q, on one line, and is to say %q", c.name, err, c.said)
		}
	}
}

func TestNewReadsTheRootFirstAndThenTheOthersByPath(t *testing.T) {
	root := t.TempDir()
	for dir, module := range map[string]string{
		".":              "example.org/lab",
		"accounts":       "example.org/lab/accounts",
		"internal/one":   "example.org/lab/internal/one",
		"accounts/.venv": "not read: a folder whose name starts with a dot",
	} {
		if err := os.MkdirAll(filepath.Join(root, filepath.FromSlash(dir)), 0o755); err != nil {
			t.Fatalf("make %s: %v", dir, err)
		}
		goMod := "module " + module + "\n\ngo 1.27\n"
		if err := os.WriteFile(filepath.Join(root, filepath.FromSlash(dir), "go.mod"), []byte(goMod), 0o644); err != nil {
			t.Fatalf("write the go.mod of %s: %v", dir, err)
		}
	}
	tool, err := New(t.Context(), root)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if text(t, tool.modules) != text(t, []string{".", "accounts", "internal/one"}) {
		t.Fatalf("the modules are %s", text(t, tool.modules))
	}
	if tool.run == nil {
		t.Fatal("the command's tool has the runner of the command")
	}
	if _, err := New(t.Context(), t.TempDir()); err == nil {
		t.Fatal("a tree without a go.mod is refused")
	}
}

func TestAReaderWhoseContextHasEndedIsRefusedBeforeTheToolRuns(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if out, err := govulncheck(ctx, t.TempDir(), "."); out != nil || !errors.Is(err, context.Canceled) {
		t.Fatalf("the runner answered %q and %v, and is to answer the context's error", out, err)
	}
}

func TestTheToolRunsWithGOWORKOffWhateverTheEnvironmentSays(t *testing.T) {
	got := groundtruth.Environment([]string{"PATH=/bin", "GOWORK=/nowhere.work", "HOME=/nowhere"})
	if text(t, got) != text(t, []string{"PATH=/bin", "HOME=/nowhere", "GOWORK=off"}) {
		t.Fatalf("the environment of the command is %s", text(t, got))
	}
}
