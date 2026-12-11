// key-only: tools/publish/suites_test.go

package main

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/VCX-go/tools/modules"
)

// A fake is a runner that runs nothing: it keeps each command it was asked, by the name of the directory it was asked
// in, and fails those its fail names, writing what it is told it wrote.
type fake struct {
	calls []string
	fail  func(name string, args []string) bool // answers 1 to these
	print func(name string, args []string) bool // answers 0 to these, writing
}

// wrote is what a fake says a command wrote.
const wrote = "a line of what it wrote\nanother\nthe last line of what it wrote\n"

// nothing is the runner that answers 0 to everything.
var nothing = &fake{}

func (f *fake) run(ctx context.Context, dir, name string, args ...string) (string, error) {
	f.calls = append(f.calls, filepath.Base(dir)+": "+name+" "+strings.Join(args, " "))
	if (f.fail != nil && f.fail(name, args)) || (f.print != nil && f.print(name, args)) {
		out := wrote
		if f.print != nil && f.print(name, args) {
			return out, nil
		}
		return out, fmt.Errorf("%s %s failed: %w:\n%s", name, strings.Join(args, " "), errors.New("exit status 1"), lastLines(out, tail))
	}
	return "", nil
}

// TestMakeRunsWhatTheWorkflowRunsInTheStagedTreeBeforeItWrites: every step the list says the publication runs is asked of
// every module, from its own directory, of the services alone for the integration suite and of the root alone for the
// suites of the lab and the parity check; what a step keeps for another is kept in the folder of the run, and the step
// that reads it is asked with that folder; the list is as it was; and the tree is written after.
func TestMakeRunsWhatTheWorkflowRunsInTheStagedTreeBeforeItWrites(t *testing.T) {
	files := fixtureFiles()
	files["catalog/catalog.json"] = catalogJSON(t)
	maps.Copy(files, map[string]string{
		"accounts/go.mod":          "module example.com/svc/accounts\n\ngo 1.27\n",
		"accounts/x.go":            "package accounts\n",
		"gateway/go.mod":           "module example.com/svc/gateway\n\ngo 1.27\n",
		"gateway/cmd/gateway/x.go": "package main\n",
	})
	root, _ := aKey(t, files)
	f := &fake{print: func(name string, args []string) bool { return name == "go" && args[0] == "run" }}
	folder := t.TempDir() // the folder of the run, where the list's token is answered
	out := filepath.Join(t.TempDir(), "published")
	sum, err := Make(context.Background(), MakeOptions{Run: f.run, RunFolder: folder, RepoDir: root, Commit: "HEAD", OutDir: out})
	if err != nil {
		t.Fatalf("Make: %v", err)
	}
	if want := askedFor(folder, "stage", "accounts", "gateway", "svc"); !slices.Equal(f.calls, want) {
		t.Errorf("the publication asked:\n%s\nand was to ask:\n%s", strings.Join(f.calls, "\n"), strings.Join(want, "\n"))
	}
	if kept := readOut(t, folder, routesName); kept != wrote {
		t.Errorf("what was kept in the folder of the run for the step that reads it is %q; what the step wrote was expected", kept)
	}
	places := map[string]int{"format": 4, "build": 4, "vet": 4, "unit tests": 4, "integration tests": 2, "end to end": 1,
		"the API collections": 1, "the gateway's routes": 1, "parity": 1}
	if len(sum.Ran) != len(places) || slices.IndexFunc(sum.Ran, func(r ran) bool { return places[r.Step] != r.Places }) >= 0 {
		t.Errorf("the summary of what ran: %+v", sum.Ran)
	}
	parity := steps[slices.IndexFunc(steps, func(s step) bool { return s.Name == "parity" })]
	if last := parity.Args[len(parity.Args)-1]; last != routesFile {
		t.Errorf("the run changed the list: the parity step now ends with %s", last)
	}
	if readme := readOut(t, out, "README.md"); !strings.Contains(readme, "- SQL injection, CWE-89: 3 scenarios") {
		t.Errorf("the tree was not written after the steps ran:\n%s", readme)
	}
}

// askedFor is what the publication asks its runner for the modules named, in the order of the list: every step it runs,
// in each of them, in the services alone for the integration suite, and in the one module a step names alone. The staged
// tree's root is "stage". Where the list names the folder of the run by its token, the folder named stands in it.
func askedFor(folder string, modules ...string) []string {
	var want []string
	for _, s := range steps {
		if !s.Runs {
			continue
		}
		for _, m := range modules {
			at := m
			if m == "stage" {
				at = "."
			}
			if !(s.Where == each || s.Where == at || (s.Where == services && slices.Contains(serviceModules, at))) {
				continue
			}
			line := strings.Join(s.Args, " ")
			if folder != "" {
				line = strings.ReplaceAll(line, runFolder, folder)
			}
			want = append(want, m+": "+line)
		}
	}
	return want
}

// TestMakeRefusesWhenABuildOrASuiteFailsAndWritesNothing: one refusal per cause, each naming the command and the module,
// then nothing in the output directory and nothing in the repository (000a AC13; 001 AC25).
func TestMakeRefusesWhenABuildOrASuiteFailsAndWritesNothing(t *testing.T) {
	is := func(first string, tags bool) func(string, []string) bool {
		return func(name string, args []string) bool {
			return name == "go" && args[0] == first && slices.Contains(args, "-tags") == tags
		}
	}
	cases := []struct {
		name, errText string
		fail          func(string, []string) bool
		last          string // the last command asked before the refusal
	}{
		{"a build", "make: build in the root module: go build ./... failed", is("build", false), "stage: go build ./..."},
		{"a unit suite", "make: unit tests in the root module: go test -race -count=1 ./... failed", is("test", false), "stage: go test -race -count=1 ./..."},
		{"an integration suite", "make: integration tests in accounts: go test -race -count=1 -tags integration ./... failed", is("test", true), "accounts: go test -race -count=1 -tags integration ./..."},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			root, out, f := aKeyToPublish(t, c.fail)
			_, err := Make(context.Background(), MakeOptions{Run: f.run, RepoDir: root, Commit: "HEAD", OutDir: out})
			if err == nil || !strings.Contains(err.Error(), c.errText) || !strings.Contains(err.Error(), "the last line of what it wrote") {
				t.Fatalf("Make answered %v; a refusal naming %q and the last lines was expected", err, c.errText)
			}
			if f.calls[len(f.calls)-1] != c.last {
				t.Errorf("the last command asked was %q; %q", f.calls[len(f.calls)-1], c.last)
			}
			nothingWritten(t, root, out)
		})
	}
	// A file gofmt names is a failure too, and names it.
	root, out, f := aKeyToPublish(t, nil)
	f.print = func(name string, _ []string) bool { return name == "gofmt" }
	if _, err := Make(context.Background(), MakeOptions{Run: f.run, RepoDir: root, Commit: "HEAD", OutDir: out}); err == nil ||
		!strings.Contains(err.Error(), "make: format in the root module: gofmt -l names:\na line of what it wrote") {
		t.Errorf("a file gofmt names: %v; a refusal naming the file was expected", err)
	}
	nothingWritten(t, root, out)
}

// aKeyToPublish is the fixture key with a service's module in it, where its tree is to be written, and a fake that fails
// what fail names.
func aKeyToPublish(t *testing.T, fail func(string, []string) bool) (root, out string, f *fake) {
	t.Helper()
	files := fixtureFiles()
	files["catalog/catalog.json"] = catalogJSON(t)
	maps.Copy(files, map[string]string{
		"accounts/go.mod": "module example.com/svc/accounts\n\ngo 1.27\n",
		"accounts/x.go":   "package accounts\n",
	})
	root, _ = aKey(t, files)
	return root, filepath.Join(t.TempDir(), "published"), &fake{fail: fail}
}

func nothingWritten(t *testing.T, root, out string) {
	t.Helper()
	if status := git(t, root, "status", "--porcelain", "--ignored"); status != "" {
		t.Errorf("the repository holds what was staged in it:\n%s", status)
	}
	if entries, err := os.ReadDir(out); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("%s is there after the refusal (%v, %d entries); nothing was to be written", out, err, len(entries))
	}
}

// TestMakeRefusesWhenTheCheckOfTheStagedTreeFailsAndWritesNothing: the check runs in the staged tree with all its rules
// before anything is written, and its finding refuses the publication (000a AC13, AC25).
func TestMakeRefusesWhenTheCheckOfTheStagedTreeFailsAndWritesNothing(t *testing.T) {
	files := fixtureFiles()
	files["catalog/catalog.json"] = catalogJSON(t)
	files["application/AGENTS.md"] = "# The agent instructions of VCX-go\n\nThe marker is in `pkg/example/query.go`.\n"
	root, _ := aKey(t, files)
	out := filepath.Join(t.TempDir(), "published")
	_, err := Make(context.Background(), MakeOptions{Run: nothing.run, RepoDir: root, Commit: "HEAD", OutDir: out})
	if err == nil || !strings.Contains(err.Error(), "the check of the staged tree refuses the publication, 1 finding(s):\nAGENTS.md:3: [prose-sink-path]") {
		t.Fatalf("Make answered %v; the check's finding naming the file and the line was expected", err)
	}
	nothingWritten(t, root, out)
}

// TestNoOtherModulesTwoFilesDiffer: the root's two files may differ from the key's and no other module's may; a file
// that differs or is gone is named with its module, and so is a module that is gone and one the staged tree gains
// (000a AC17).
func TestNoOtherModulesTwoFilesDiffer(t *testing.T) {
	two := func(t *testing.T, sum string) string {
		t.Helper()
		dir := t.TempDir()
		writeOver(t, dir, map[string]string{
			"go.mod":          "module example.com/key\n\ngo 1.27\n",
			"svc/go.mod":      "module example.com/svc\n\ngo 1.27\n",
			"svc/go.sum":      sum,
			"accounts/go.mod": "module example.com/svc/accounts\n\ngo 1.27\n",
		})
		return dir
	}
	source := two(t, "example.com/a v1.0.0\n")
	mods, err := sameModuleFiles(context.Background(), source, two(t, "example.com/a v1.0.0\n"))
	if err != nil || len(mods) != 3 || mods[0].Path != "." || mods[1].Path != "accounts" || mods[2].Path != "svc" {
		t.Errorf("two trees alike: %d module(s), %v; the staged tree's three were expected", len(mods), err)
	}
	// The root's two files are the publication's to rewrite.
	staged := two(t, "example.com/a v1.0.0\n")
	writeOver(t, staged, map[string]string{"go.mod": "module example.com/key\n\ngo 1.27\n\ntool example.com/key/tools/x\n"})
	if _, err := sameModuleFiles(context.Background(), source, staged); err != nil {
		t.Errorf("a root go.mod that differs: %v; nothing was expected", err)
	}
	cases := map[string]struct{ edit, errText string }{
		"a go.sum that differs":          {"svc/go.sum: example.com/a v1.1.0\n", "make: the module svc: its go.sum differs from the key's"},
		"a go.sum that is gone":          {"rm svc/go.sum", "make: the module svc: its go.sum is not in the staged tree"},
		"a module that is gone":          {"rm accounts", "make: the module accounts is not in the staged tree"},
		"a go.mod that differs":          {"accounts/go.mod: module example.com/svc/other\n\ngo 1.27\n", "make: the module accounts: its go.mod differs from the key's"},
		"a module the staged tree gains": {"internal/new/go.mod: module example.com/new\n\ngo 1.27\n", "make: the staged tree holds a module the key does not: internal/new"},
	}
	for name, c := range cases {
		staged := two(t, "example.com/a v1.0.0\n")
		if file, text, is := strings.Cut(c.edit, ": "); is {
			writeOver(t, staged, map[string]string{file: text})
		} else if _, gone, is := strings.Cut(c.edit, "rm "); is {
			if err := os.RemoveAll(filepath.Join(staged, filepath.FromSlash(gone))); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := sameModuleFiles(context.Background(), source, staged); err == nil || !strings.Contains(err.Error(), c.errText) {
			t.Errorf("%s: %v; %q was expected", name, err, c.errText)
		}
	}
}

// TestTheGofmtThePublicationRunsIsTheOneBesideGo: the format step runs the gofmt beside the go command, found by its
// path and asked of nothing on the path, and what it names is what the step refuses.
func TestTheGofmtThePublicationRunsIsTheOneBesideGo(t *testing.T) {
	dir := t.TempDir()
	writeOver(t, dir, map[string]string{"a.go": "package a\n\nfunc   A() {}\n"})
	if path := gofmtPath(context.Background(), dir); !filepath.IsAbs(path) || filepath.Base(path) != "gofmt" {
		t.Fatalf("gofmtPath answered %q; the path of the gofmt beside the go command was expected", path)
	}
	if out, err := runCommand(context.Background(), dir, "gofmt", "-l", "."); err != nil || strings.TrimSpace(out) != "a.go" {
		t.Errorf("gofmt -l answered %q, %v; a.go was expected", out, err)
	}
}

// TestAToolOfTheRootModuleRunsAsGoToolRunsIt: the parity check is a tool of the root module, named by its name in the
// list, and the runner of a real run runs it as `go tool` does from the root module; what the runner gives is what the
// command wrote to its output stream alone, for a step that keeps it for another.
func TestAToolOfTheRootModuleRunsAsGoToolRunsIt(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	// `each` names each module on its error stream, and gives what the command wrote to its output stream.
	out, err := runCommand(context.Background(), root, "each", "--", "go", "version")
	mods, _ := modules.Find(context.Background(), root)
	lines := strings.Split(strings.TrimSuffix(out, "\n"), "\n")
	if err != nil || len(lines) != len(mods) {
		t.Errorf("each -- go version answered %d line(s), %v; one a module, %d, was expected", len(lines), err, len(mods))
	}
	for _, line := range lines {
		if !strings.HasPrefix(line, "go version ") {
			t.Errorf("each -- go version wrote %q among what it gave; the names of the modules stay on its error stream", line)
		}
	}
}

// TestACommandThatFailsIsNamedWithItsLastLines: the runner of a real run names the command and gives the last of what it
// wrote to both of its streams.
func TestACommandThatFailsIsNamedWithItsLastLines(t *testing.T) {
	dir := t.TempDir()
	if out, err := goOutput(context.Background(), dir, "go", "version"); err != nil || !strings.HasPrefix(out, "go version") {
		t.Errorf("go version: %q, %v", out, err)
	}
	_, err := goOutput(context.Background(), dir, "go", "no-such-command")
	if err == nil || !strings.Contains(err.Error(), "go no-such-command failed:") || !strings.Contains(err.Error(), "unknown command") {
		t.Errorf("a command that fails: %v; the command and what it wrote were expected", err)
	}
}
