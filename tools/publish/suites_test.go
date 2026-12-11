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

// aCommand is what the application's workflow runs of go: the command with its arguments, where, and whether the job
// goes on when it fails.
type aCommand struct {
	where string   // "each", the services of its matrix, or the working directory of its step
	args  []string // the command and its arguments, as it runs and as the list holds it
	keeps bool     // continue-on-error: the job goes on when the command fails
}

// goWords are the first words of a line of run that the reader reads without `go` before them: gofmt, and the two tools
// of the root module the workflow names by their own name.
var goWords = []string{"gofmt", "staticcheck", "buf"}

// workflowCommands reads what the workflow runs of go: each line of run that is a command of go, on a line of its own or
// among the lines of the block that follows one, by the working directory of its step and the service matrix of its job.
// A command is given as it runs, as the list holds it. A line of run of its own that is no command of go is given apart,
// unread; the other lines of a block are the runner's setup, and are not read.
func workflowCommands(text string) (commands []aCommand, unread []string) {
	var services []string
	for _, line := range strings.Split(text, "\n") {
		if list, is := strings.CutPrefix(strings.TrimSpace(line), "service: ["); is {
			services = strings.Split(strings.TrimSuffix(list, "]"), ", ")
		}
	}
	where, keeps, block := ".", false, -1
	read := func(line string, alone bool) {
		inEach := strings.HasPrefix(line, "go tool each ")
		args := strings.Fields(line)
		switch {
		case len(args) == 0:
			return
		case inEach: // what follows "--" is the command as it runs
			args = args[4:]
		case args[0] == "go" && len(args) > 2 && args[1] == "tool":
			args = args[2:]
		case args[0] != "go" && !slices.Contains(goWords, args[0]):
			if alone {
				unread = append(unread, line)
			}
			return
		}
		at := where
		if inEach {
			at = each
		} else if strings.Contains(where, "matrix.service") {
			at = strings.Join(services, ", ")
		}
		commands = append(commands, aCommand{where: at, args: args, keeps: keeps})
	}
	for _, line := range strings.Split(text, "\n") {
		indent := len(line) - len(strings.TrimLeft(line, " "))
		s := strings.TrimSpace(line)
		if s == "" || strings.HasPrefix(s, "#") {
			continue
		}
		if block >= 0 && indent > block {
			read(s, false)
			continue
		}
		block = -1
		if item, is := strings.CutPrefix(s, "- "); is {
			s, where, keeps = item, ".", false // a step begins: what the last one set is not this one's
		}
		run, is := strings.CutPrefix(s, "run:")
		switch run = strings.TrimSpace(run); {
		case is && (run == "" || strings.TrimRight(run, "-+") == "|" || strings.TrimRight(run, "-+") == ">"):
			block = indent
		case strings.HasPrefix(s, "service: ["):
		case strings.HasPrefix(s, "continue-on-error:"):
			keeps = strings.TrimSpace(strings.TrimPrefix(s, "continue-on-error:")) == "true"
		case strings.HasPrefix(s, "working-directory:"):
			where = strings.TrimSpace(strings.TrimPrefix(s, "working-directory:"))
		case is:
			read(run, true)
		}
	}
	return commands, unread
}

// TestTheWorkflowReaderReadsWhatTheWorkflowWrites: a command on a line of run of its own, with the step's dash before it
// or not, and one in a block of lines; after `go tool each --`; in the directory of a matrix; under continue-on-error;
// and a line of run of its own that is no command of go, given apart as unread.
func TestTheWorkflowReaderReadsWhatTheWorkflowWrites(t *testing.T) {
	text := "jobs:\n  a:\n    strategy:\n      matrix:\n        service: [accounts, trading]\n    steps:\n" +
		"      - name: Format check\n        run: go tool each -- gofmt -l .\n" +
		"      - continue-on-error: true\n        run: go tool each -- staticcheck ./...\n" +
		"      - working-directory: ${{ matrix.service }}\n        run: |\n          go test -race ./...\n" +
		"          go vet ./...\n" +
		"      - name: The system libraries\n        run: |\n          sudo apt-get install -y libaio1\n" +
		"      - run: go build ./...\n" +
		"      - run: newman run collection.json\n"
	want := []string{
		"each: gofmt -l . (the job stops)",
		"each: staticcheck ./... (the job goes on)",
		"accounts, trading: go test -race ./... (the job stops)",
		"accounts, trading: go vet ./... (the job stops)",
		".: go build ./... (the job stops)",
	}
	commands, unread := workflowCommands(text)
	var got []string
	for _, c := range commands {
		got = append(got, c.where+": "+strings.Join(c.args, " ")+" (the job "+map[bool]string{true: "goes on", false: "stops"}[c.keeps]+")")
	}
	if !slices.Equal(got, want) {
		t.Errorf("the reader read:\n%s\nand was to read:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if wanted := []string{"newman run collection.json"}; !slices.Equal(unread, wanted) {
		t.Errorf("the lines unread: %v; %v was expected", unread, wanted)
	}
}

// TestTheListIsWhatTheApplicationsWorkflowRuns: a command the workflow runs that the list does not hold, or one the list
// holds that the workflow does not run, fails here, so the two cannot drift apart (000a D-14).
func TestTheListIsWhatTheApplicationsWorkflowRuns(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "application", ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatalf("the workflow of the application: %v", err)
	}
	line := func(where string, args []string, keeps bool) string {
		return fmt.Sprintf("%s: %s (the job %s)", where, strings.Join(args, " "), map[bool]string{true: "goes on", false: "stops"}[keeps])
	}
	var got, want []string
	commands, unread := workflowCommands(string(data))
	for _, c := range commands {
		got = append(got, line(c.where, c.args, c.keeps))
	}
	for _, run := range unread {
		t.Errorf("the workflow runs a line of run that is no command of go, and this test does not read it: %s\nRead it here and put it on the list, or say on the list why the publication runs it not.", run)
	}
	for _, s := range steps {
		where := s.Where
		if where == services {
			where = strings.Join(serviceModules, ", ")
		}
		want = append(want, line(where, s.Args, s.Keeps))
	}
	slices.Sort(got)
	slices.Sort(want) // the order is each one's own: the workflow's is its jobs', the publication's fails first
	if !slices.Equal(got, want) {
		t.Errorf("the workflow and the list have drifted apart.\nthe workflow runs:\n%s\nthe list holds:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	for _, s := range steps {
		if !s.Runs && s.Why == "" {
			t.Errorf("%s: the publication runs it not and says not why", s.Name)
		}
	}
}

// TestMakeRunsWhatTheWorkflowRunsInTheStagedTreeBeforeItWrites: every step the list says the publication runs is asked of
// every module, from its own directory, and of the services alone for the integration suite; the tree is written after.
func TestMakeRunsWhatTheWorkflowRunsInTheStagedTreeBeforeItWrites(t *testing.T) {
	files := fixtureFiles()
	files["catalog/catalog.json"] = catalogJSON(t)
	maps.Copy(files, map[string]string{
		"accounts/go.mod": "module example.com/svc/accounts\n\ngo 1.27\n",
		"accounts/x.go":   "package accounts\n",
	})
	root, _ := aKey(t, files)
	f := &fake{}
	out := filepath.Join(t.TempDir(), "published")
	sum, err := Make(context.Background(), MakeOptions{Run: f.run, RepoDir: root, Commit: "HEAD", OutDir: out})
	if err != nil {
		t.Fatalf("Make: %v", err)
	}
	if want := askedFor("stage", "accounts", "svc"); !slices.Equal(f.calls, want) {
		t.Errorf("the publication asked:\n%s\nand was to ask:\n%s", strings.Join(f.calls, "\n"), strings.Join(want, "\n"))
	}
	if len(sum.Ran) != 5 || slices.IndexFunc(sum.Ran, func(r ran) bool { return r.Places != map[bool]int{true: 1, false: 3}[r.Step == "integration tests"] }) >= 0 {
		t.Errorf("the summary of what ran: %+v", sum.Ran)
	}
	if readme := readOut(t, out, "README.md"); !strings.Contains(readme, "- SQL injection, CWE-89: 3 scenarios") {
		t.Errorf("the tree was not written after the steps ran:\n%s", readme)
	}
}

// askedFor is what the publication asks its runner for the modules named, in the order of the list: every step it runs,
// in each of them and in the services alone for the integration suite. The staged tree's root is "stage".
func askedFor(modules ...string) []string {
	var want []string
	for _, s := range steps {
		if !s.Runs {
			continue
		}
		for _, m := range modules {
			if s.Where == services && m != "accounts" {
				continue
			}
			want = append(want, m+": "+strings.Join(s.Args, " "))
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

// TestACommandThatFailsIsNamedWithItsLastLines: the runner of a real run names the command and gives the last of what it
// wrote.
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
