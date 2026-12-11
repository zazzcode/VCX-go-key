// key-only: tools/publish/suites.go

package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/zazzcode/VCX-go/tools/modules"
)

// A step is one command the application's own workflow runs. The publication runs each it says so in the staged tree
// before it writes anything (000a D-12 step 8); the others are named with why it runs them not. One list serves both, and
// a test holds it to the workflow, so the two cannot drift apart.
type step struct {
	Name  string   // how the publication names the command
	Where string   // "each": every module of the tree, from its own directory; "services": each service's; or the path of one, "." being the root
	Args  []string // the command and its arguments, as it runs: a subcommand of go with go before it, a tool by its name
	Into  string   // the name of a file of the folder of the run where what the command writes is kept for a step that reads it
	Keeps bool     // the workflow's job goes on when the command fails: its findings are information there
	Runs  bool     // whether the publication runs it
	Why   string   // why not, where it does not
}

const (
	each     = "each"
	services = "services"

	// runFolder is how the list names the folder of the run, where a step keeps what another reads: the name GitHub's
	// runner gives it, so that the workflow's steps hand it from one to the other as the list does.
	runFolder = "$RUNNER_TEMP"
	// routesName and routesFile are where the routes of the gateway are kept for the parity check, which reads a file.
	routesName = "gateway-routes.json"
	routesFile = runFolder + "/" + routesName
)

// serviceModules are the directories of the modules whose integration suite the workflow runs, one job each: the three
// services, then the gateway.
var serviceModules = []string{"accounts", "trading", "notifications", "gateway"}

// steps is the list: every command of go, of gofmt and of the root module's tools that
// application/.github/workflows/ci.yml runs, in the order of the workflow's jobs.
var steps = []step{
	{Name: "format", Where: each, Args: []string{"gofmt", "-l", "."}, Runs: true},
	{Name: "build", Where: each, Args: []string{"go", "build", "./..."}, Runs: true},
	{Name: "vet", Where: each, Args: []string{"go", "vet", "./..."}, Runs: true},
	{Name: "unit tests", Where: each, Args: []string{"go", "test", "-race", "-count=1", "./..."}, Runs: true},
	{Name: "integration tests", Where: services, Args: []string{"go", "test", "-race", "-count=1", "-tags", "integration", "./..."}, Runs: true},
	{Name: "end to end", Where: ".", Args: []string{"go", "test", "-race", "-count=1", "-tags", "e2e", "./tests/e2e/..."}, Runs: true},
	{Name: "the API collections", Where: ".", Args: []string{"go", "test", "-count=1", "-tags", "collections", "./tests/collections/..."}, Runs: true},
	{Name: "the gateway's routes", Where: "gateway", Args: []string{"go", "run", "./cmd/gateway", "-print-routes"}, Into: routesName, Runs: true},
	{Name: "parity", Where: ".", Args: []string{"parity", "check", "-dir", "gql", "-schema", "gql/schema.graphql", "-schema", "gql/go-only.graphql", "-routes", routesFile}, Runs: true},
	{Name: "staticcheck", Where: each, Args: []string{"staticcheck", "./..."}, Keeps: true, Why: "informational in the workflow: its findings do not fail it, and nothing silences the linter in the published tree"},
	{Name: "proto lint", Where: ".", Args: []string{"buf", "lint", "proto"}, Why: "buf's own check of the protos, which the publication does not run"},
}

// A place is where a step runs: a module of the tree by its path from the root, and the module's directory.
type place struct{ Module, Dir string }

// places are the places of a tree a step runs in, by the modules the tree holds: each, the services, or the one module
// its Where names, which a tree that does not hold it leaves with none.
func (s step) places(root string, mods []modules.Module) []place {
	var out []place
	for _, m := range mods {
		if s.Where == each || s.Where == m.Path || (s.Where == services && slices.Contains(serviceModules, m.Path)) {
			out = append(out, place{m.Path, m.Dir(root)})
		}
	}
	return out
}

// named is how an error names a module of the staged tree.
func (p place) named() string {
	if p.Module == "." {
		return "the root module"
	}
	return p.Module
}

// A runner runs one command in a directory of the tree, with GOWORK=off, and gives what it wrote to its output stream. A
// command that fails is an error naming the command with the last of what it wrote. Make takes it as a value, as
// tools/audit takes the runner of govulncheck: no test runs a real suite. Make asks it in the folder of the run where the
// list names the folder by its token, and with the token as the list holds it when a caller gives no folder.
type runner func(ctx context.Context, dir, name string, args ...string) (string, error)

// runCommand is the runner of a real run: the go command as it is, gofmt beside the go command, and a tool of the root
// module by its name, as `go tool` runs it from the root module.
func runCommand(ctx context.Context, dir, name string, args ...string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if name == "gofmt" {
		name = gofmtPath(ctx, dir)
	} else if name != "go" {
		args = append([]string{"tool", name}, args...)
		name = "go"
	}
	out, _, err := goStreams(ctx, dir, name, args...)
	return out, err
}

// inFolder is the runner of a real run: the one given, asked in the folder of the run where the list names the folder by
// its token.
func inFolder(run runner, dir string) runner {
	return func(ctx context.Context, at, name string, args ...string) (string, error) {
		args = slices.Clone(args)
		for i, a := range args {
			args[i] = strings.ReplaceAll(a, runFolder, dir)
		}
		return run(ctx, at, name, args...)
	}
}

// gofmtPath is the gofmt the publication runs: the one beside the go command that builds the tree, wherever it is
// installed, so that the run asks nothing of the path; the name alone where go does not say.
func gofmtPath(ctx context.Context, dir string) string {
	const name = "gofmt"
	if err := ctx.Err(); err != nil {
		return name
	}
	out, err := goOutput(ctx, dir, "go", "env", "GOROOT")
	if err != nil {
		return name
	}
	if goroot := strings.TrimSpace(out); goroot != "" {
		return filepath.Join(goroot, "bin", name)
	}
	return name
}

// goOutput runs a command in dir with GOWORK=off and gives what it wrote to both of its streams; a command that fails
// is an error naming itself with the last of what it wrote.
func goOutput(ctx context.Context, dir, name string, args ...string) (string, error) {
	out, problems, err := goStreams(ctx, dir, name, args...)
	return out + problems, err
}

// goStreams runs a command in dir with GOWORK=off and gives what it wrote to each of its streams, apart: what a step
// keeps for another is what the command wrote to its output stream alone. A command that fails is an error naming
// itself with the last of what it wrote to both.
func goStreams(ctx context.Context, dir, name string, args ...string) (out, problems string, err error) {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOWORK=off")
	var outBuffer, problemBuffer bytes.Buffer
	cmd.Stdout, cmd.Stderr = &outBuffer, &problemBuffer
	err = cmd.Run()
	if err != nil {
		if ctx.Err() != nil {
			return "", "", ctx.Err()
		}
		return "", "", fmt.Errorf("%s %s failed: %w:\n%s", filepath.Base(name), strings.Join(args, " "), err, lastLines(outBuffer.String()+problemBuffer.String(), tail))
	}
	return outBuffer.String(), problemBuffer.String(), nil
}

// tail is how many lines of what a command wrote an error carries: enough for the lines a failing suite ends with.
const tail = 30

// lastLines gives the last n lines of what a command wrote.
func lastLines(out string, n int) string {
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return strings.Join(lines, "\n")
}

// A ran is what the summary says of one step: where it ran and for how long.
type ran struct {
	Step   string
	Places int
	Took   time.Duration
}

// prove runs in the staged tree what the workflow runs, from each module with GOWORK=off, and then the check with all its
// rules (000a D-12 steps 8 and 9). What a step writes for another is kept in runDir, the folder of the run, when there is
// one; the runner is asked in it where the list names the folder by its token. Any failure is one error naming the
// command and the last of what it wrote, or the finding; nothing is then written anywhere.
func prove(ctx context.Context, stageDir, runDir string, key Key, mods []modules.Module, run runner) ([]ran, error) {
	var summary []ran
	for _, s := range steps {
		if !s.Runs {
			continue
		}
		began, one := time.Now(), ran{Step: s.Name}
		for _, p := range s.places(stageDir, mods) {
			out, err := run(ctx, p.Dir, s.Args[0], s.Args[1:]...)
			if err != nil {
				return summary, fmt.Errorf("make: %s in %s: %w", s.Name, p.named(), err)
			}
			if s.Args[0] == "gofmt" && strings.TrimSpace(out) != "" {
				return summary, fmt.Errorf("make: %s in %s: gofmt -l names:\n%s", s.Name, p.named(), lastLines(out, tail))
			}
			if s.Into != "" && runDir != "" {
				if err := os.WriteFile(filepath.Join(runDir, s.Into), []byte(out), 0o644); err != nil {
					return summary, fmt.Errorf("make: %s in %s: keeping what it wrote for the step that reads it: %w", s.Name, p.named(), err)
				}
			}
			one.Places++
		}
		one.Took = time.Since(began).Round(time.Second)
		summary = append(summary, one)
	}
	findings, err := Check(ctx, stageDir, key)
	if err != nil {
		return summary, fmt.Errorf("make: the check of the staged tree: %w", err)
	}
	if len(findings) > 0 {
		lines := make([]string, len(findings))
		for i, f := range findings {
			lines[i] = f.String()
		}
		return summary, fmt.Errorf("make: the check of the staged tree refuses the publication, %d finding(s):\n%s", len(findings), strings.Join(lines, "\n"))
	}
	return summary, nil
}

// sameModuleFiles says whether every module but the root holds in the staged tree the two files it holds in the key's,
// and whether the two trees hold the same modules. The publication rewrites the root's two files; no other module's may
// differ, and none may be gained or gone (000a D-12 step 7). It gives the modules of the staged tree.
func sameModuleFiles(ctx context.Context, srcDir, stageDir string) ([]modules.Module, error) {
	keyMods, err := modules.Find(ctx, srcDir)
	if err != nil {
		return nil, fmt.Errorf("make: the modules of the key: %w", err)
	}
	stagedMods, err := modules.Find(ctx, stageDir)
	if err != nil {
		return nil, fmt.Errorf("make: the modules of the staged tree: %w", err)
	}
	staged := map[string]modules.Module{}
	for _, m := range stagedMods {
		staged[m.Path] = m
	}
	for _, m := range keyMods {
		if _, there := staged[m.Path]; !there {
			return nil, fmt.Errorf("make: the module %s is not in the staged tree", m.Path)
		}
		delete(staged, m.Path)
		if m.Path == "." {
			continue // the root's two files are the publication's to rewrite
		}
		for _, name := range []string{"go.mod", "go.sum"} {
			keyFile, errKey := os.ReadFile(filepath.Join(m.Dir(srcDir), name))
			stagedFile, errStaged := os.ReadFile(filepath.Join(m.Dir(stageDir), name))
			switch {
			case errors.Is(errKey, os.ErrNotExist) && errors.Is(errStaged, os.ErrNotExist):
			case errKey != nil:
				return nil, fmt.Errorf("make: the module %s: its %s cannot be read in the key: %w", m.Path, name, errKey)
			case errStaged != nil:
				return nil, fmt.Errorf("make: the module %s: its %s is not in the staged tree: %w", m.Path, name, errStaged)
			case !bytes.Equal(keyFile, stagedFile):
				return nil, fmt.Errorf("make: the module %s: its %s differs from the key's", m.Path, name)
			}
		}
	}
	for path := range staged {
		return nil, fmt.Errorf("make: the staged tree holds a module the key does not: %s", path)
	}
	return stagedMods, nil
}
