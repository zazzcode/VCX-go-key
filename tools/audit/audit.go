// key-only: tools/audit/audit.go

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/zazzcode/VCX-go/tools/modules"
)

// snapshotFile is the snapshot, from the repository's root.
const snapshotFile = "tests/expected-audit.json"

// standard is how govulncheck names the standard library's module.
const standard = "stdlib"

// A Row is one advisory of one dependency of one module of the repository, as the snapshot holds it.
type Row struct {
	Module       string `json:"module"`          // the dependency's module path; the standard library is stdlib
	Version      string `json:"version"`         // the version the dependency is at: v4.5.0, and go1.27.3 for the standard library
	Advisory     string `json:"advisory"`        // the advisory's ID, as GO-2024-3250
	Fixed        string `json:"fixed,omitempty"` // the version that fixes it; nothing when none is known
	Reachability string `json:"reachability"`    // called, imported or required
}

// The three reachabilities a row has: the vulnerable symbol is called; the package is imported and the symbol is not
// called; the module is required and the package is not imported.
const (
	called   = "called"
	imported = "imported"
	required = "required"
)

// A Snapshot is tests/expected-audit.json: for each module of the repository, by its path from the root and with "." for
// the root itself, its rows in order; and the rows let go by name, in order.
type Snapshot struct {
	Modules map[string][]Row `json:"modules"`
	Retired []LetGo          `json:"retired"`
}

// A Runner is what runs govulncheck, with -json, over one module of the repository and answers what it wrote. The
// command takes it as a value, so that no test runs the real one. Its error names why the answer cannot be read.
type Runner func(ctx context.Context, module string) ([]byte, error)

// A Tool is the repository as the audit reads it: its root, its modules by path from the root ("." is the root), the
// runner of govulncheck, and after a reading the counts its summary line says.
type Tool struct {
	root    string
	modules []string
	run     Runner
	rows    int // after a reading: the rows the reduction holds
	letGo   int // after an update: the rows let go, which the snapshot keeps
}

// New finds the modules of the repository under root, the root first and then the others by path, and keeps the runner
// of the command.
func New(ctx context.Context, root string) (*Tool, error) {
	found, err := modules.Find(ctx, root)
	if err != nil {
		return nil, fmt.Errorf("audit: %w", err)
	}
	t := &Tool{root: root}
	for _, one := range found {
		t.modules = append(t.modules, one.Path) // "." for the root: the root's own tool is told where to read
	}
	t.run = func(ctx context.Context, module string) ([]byte, error) {
		return govulncheck(ctx, root, module)
	}
	return t, nil
}

// govulncheck is the runner of the command: the root's tool over a module of the repository, `go tool govulncheck -json
// -C <dir> ./...`, run from the root module with GOWORK=off, the tool changing directory by its own flag.
func govulncheck(ctx context.Context, root, module string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, "go", "tool", "govulncheck", "-json", "-C", module, "./...")
	cmd.Dir = root
	cmd.Env = environment(os.Environ())
	var out, problem bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &problem
	err := cmd.Run()
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	return answer(out.Bytes(), err, problem.String())
}

// environment is the environment of the runner's command: the one it runs in, with any GOWORK taken out and GOWORK=off
// put in, so that a workspace named by the environment is not read.
func environment(environ []string) []string {
	env := make([]string, 0, len(environ)+1)
	for _, one := range environ {
		if !strings.HasPrefix(one, "GOWORK=") {
			env = append(env, one)
		}
	}
	return append(env, "GOWORK=off")
}

// answer is what the runner answers for what the tool wrote: an answer when it reduces to rows, whatever status the tool
// ended with, for a tool that found something ends with another status than 0. Anything else is one error, on one line,
// that names the status, what the tool wrote on its error output, and what is wrong with what it wrote on the other.
func answer(out []byte, err error, problem string) ([]byte, error) {
	rows, read := reduce(out)
	if read == nil && (err == nil || len(rows) > 0) {
		return out, nil
	}
	switch {
	case err != nil && read != nil:
		err = fmt.Errorf("%w, and %v", err, read)
	case err == nil:
		err = read
	}
	return nil, fmt.Errorf("govulncheck ended with %v: %s", err, strings.Join(strings.Fields(problem), " "))
}

// gather makes the reduction over every module, in the order the modules are read: the snapshot as the tree gives it,
// with nothing let go. A module whose answer cannot be read is a problem; the others are read all the same, so that
// each problem is named.
func (t *Tool) gather(ctx context.Context) (fresh *Snapshot, problems []string) {
	fresh = &Snapshot{Modules: map[string][]Row{}, Retired: []LetGo{}}
	for _, module := range t.modules {
		answer, err := t.run(ctx, module)
		if err != nil {
			problems = append(problems, fmt.Sprintf("%s: %v", module, err))
			continue
		}
		rows, err := reduce(answer)
		if err != nil {
			problems = append(problems, fmt.Sprintf("%s: %v", module, err))
			continue
		}
		fresh.Modules[module] = rows
		t.rows += len(rows)
	}
	return fresh, problems
}

// Update runs govulncheck over every module and writes the snapshot. An advisory the snapshot holds that is no longer
// reported leaves only when retire names its ID; an ID named that is not gone is refused. Nothing is written when
// anything is refused or cannot be read.
func (t *Tool) Update(ctx context.Context, retire []string) (problems []string, err error) {
	t.rows = 0
	fresh, problems := t.gather(ctx)
	if len(problems) > 0 {
		return problems, nil
	}
	previous, there, err := readSnapshot(ctx, t.root)
	if err != nil {
		return []string{fmt.Sprintf("%s %v", snapshotFile, err)}, nil
	}
	if !there {
		previous = &Snapshot{Modules: map[string][]Row{}, Retired: []LetGo{}}
	}
	refused, kept := reconcile(previous, fresh, retire)
	if len(refused) > 0 {
		return refused, nil
	}
	fresh.Retired = kept
	if err := os.MkdirAll(filepath.Join(t.root, filepath.Dir(snapshotFile)), 0o755); err != nil {
		return nil, err
	}
	if err := os.WriteFile(filepath.Join(t.root, filepath.FromSlash(snapshotFile)), written(fresh), 0o644); err != nil {
		return nil, fmt.Errorf("write %s: %w", snapshotFile, err)
	}
	t.letGo = len(kept)
	return nil, nil
}

// Check runs govulncheck over every module and names each row that differs from the snapshot and each row of the
// snapshot that has no reachability.
func (t *Tool) Check(ctx context.Context) (problems []string, err error) {
	t.rows = 0
	fresh, problems := t.gather(ctx)
	if len(problems) > 0 {
		return problems, nil
	}
	previous, there, err := readSnapshot(ctx, t.root)
	if err != nil {
		return []string{fmt.Sprintf("%s %v", snapshotFile, err)}, nil
	}
	if !there {
		return []string{fmt.Sprintf("%s is not there: write it with go tool audit update", snapshotFile)}, nil
	}
	return compare(previous, fresh), nil
}

// readSnapshot is the snapshot under root, and whether the file is there. One that cannot be read is an error.
func readSnapshot(ctx context.Context, root string) (snapshot *Snapshot, there bool, err error) {
	if err := ctx.Err(); err != nil {
		return nil, false, err
	}
	data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(snapshotFile)))
	if errors.Is(err, os.ErrNotExist) {
		return nil, false, nil
	}
	if err != nil {
		return nil, true, fmt.Errorf("cannot be read: %w", err)
	}
	var read Snapshot
	if err := json.Unmarshal(data, &read); err != nil {
		return nil, true, fmt.Errorf("is not what update writes: %w", err)
	}
	if read.Modules == nil {
		read.Modules = map[string][]Row{}
	}
	if read.Retired == nil {
		read.Retired = []LetGo{}
	}
	for module, rows := range read.Modules {
		if rows == nil {
			read.Modules[module] = []Row{}
		}
	}
	return &read, true, nil
}

// modulesOf lists the modules of a snapshot and of a reduction, each once, in order.
func modulesOf(one, other *Snapshot) []string {
	seen := map[string]bool{}
	for _, module := range slices.Sorted(maps.Keys(one.Modules)) {
		seen[module] = true
	}
	for _, module := range slices.Sorted(maps.Keys(other.Modules)) {
		seen[module] = true
	}
	return slices.Sorted(maps.Keys(seen))
}
