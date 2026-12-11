// Command each runs a command in every module of the repository, with GOWORK=off and from the module's directory: it is
// how format, lint and the tests run from the root (ADR-001).
//
//	go tool each -- go test ./...
//	go tool each -- gofmt -l .
//
// The root module runs first and the others follow by path; each is named on standard error before it runs. Any command
// passes when it exits 0 in every module, and the first module where it fails ends the run. One is read by its output
// instead: `gofmt -l` names the files that are not formatted, so it passes when it prints nothing in every module, and a
// file it names ends the run. The command's first word is the go command, a tool of the root module (staticcheck, for
// one), which runs as the binary `go tool -n` names with the module as its working directory, or a program on the path.
package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/zazzcode/VCX-go/tools/modules"
)

func main() {
	if err := run(context.Background(), os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "each:", err)
		os.Exit(1)
	}
}

// run runs the command that follows "--" in args, in every module under the root module's directory.
func run(ctx context.Context, args []string, stdout, stderr io.Writer) error {
	if len(args) < 2 || args[0] != "--" {
		return errors.New("usage: go tool each -- <command> [argument...]")
	}
	root, err := modules.RootDirectory(ctx)
	if err != nil {
		return err
	}
	list, err := modules.Find(ctx, root)
	if err != nil {
		return err
	}
	program, err := resolve(ctx, root, args[1], args[2:])
	if err != nil {
		return err
	}
	// `gofmt -l` names the files that are not formatted: the run passes when none is named. Any other command passes when
	// it exits 0. The root's `gofmt -l .` walks the other modules' directories too, so a file is named once.
	listing := program.name == "gofmt" && len(program.args) > 0 && program.args[0] == "-l"
	named := map[string]bool{}
	for _, module := range list {
		fmt.Fprintln(stderr, "== "+module.Path)
		cmd := exec.CommandContext(ctx, program.path, program.args...)
		cmd.Dir = module.Dir(root)
		cmd.Env = append(os.Environ(), "GOWORK=off")
		if !listing {
			cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, stdout, stderr
			if err := cmd.Run(); err != nil {
				return fmt.Errorf("%s: %w", module.Path, err)
			}
			continue
		}
		cmd.Stderr = stderr
		out, err := cmd.Output()
		if err != nil {
			return fmt.Errorf("%s: %w", module.Path, err)
		}
		for _, file := range bytes.Fields(out) {
			named[filepath.ToSlash(filepath.Join(module.Path, string(file)))] = true
		}
	}
	unformatted := slices.Sorted(maps.Keys(named))
	for _, path := range unformatted {
		fmt.Fprintln(stdout, path)
	}
	if len(unformatted) > 0 {
		return fmt.Errorf("%d files are not formatted: %s", len(unformatted), strings.Join(unformatted, ", "))
	}
	return nil
}

// A program is a command resolved to what runs in every module.
type program struct {
	name string // the command's first word, as it was given
	path string // what runs
	args []string
}

// resolve finds what runs: the go command as `go`; a tool of the root module as the binary `go tool -n` names, asked by
// a command that is the context's; anything else on the path. A context that has ended is answered with its error, and
// nothing is looked for on the path.
func resolve(ctx context.Context, root, name string, args []string) (program, error) {
	p := program{name: name, args: args}
	if name == "go" {
		p.path = name
		return p, nil
	}
	tool := exec.CommandContext(ctx, "go", "tool", "-n", name)
	tool.Dir, tool.Env = root, append(os.Environ(), "GOWORK=off")
	if out, err := tool.Output(); err == nil && len(bytes.Fields(out)) == 1 {
		p.path = string(bytes.Fields(out)[0])
		return p, nil
	}
	if err := ctx.Err(); err != nil {
		return p, err
	}
	if path, err := exec.LookPath(name); err == nil {
		p.path = path
		return p, nil
	}
	return p, fmt.Errorf("each: %s is not the go command, a tool of the root module or a program on the path", name)
}
