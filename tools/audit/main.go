// key-only: tools/audit/main.go

// Command audit keeps the snapshot of the dependencies' advisories honest: it runs govulncheck over every module of the
// repository, reduces each answer to one row per dependency's module and advisory, and writes the snapshot or compares
// with it.
//
//	go tool audit update [-retire <id>]...
//	go tool audit check
//
// update writes tests/expected-audit.json, and adds advisories freely. It exits 1 and writes nothing when an advisory the
// snapshot holds is no longer reported and -retire did not name its ID, and when an ID named with -retire is not gone: a
// finding leaves the answer key only by name. What is let go is kept in the snapshot, under retired.
//
// check makes the same reduction and compares it with the snapshot: exit 0 when they are the same and every row has a
// reachability; else 1, naming each row that differs.
//
// Both run from the root module's directory, with GOWORK=off as every go command here, each module being read from its
// own directory. The reduction names no platform: it keeps no file and no position, and a row of the standard library
// names the Go version. Each command ends with one line naming the Go it ran under: the rows of the standard library are
// read at the version of the Go that runs the command, so a difference from the snapshot is read with that line and not
// guessed at. The command exists only for the key.
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"runtime"
	"strings"

	"github.com/zazzcode/VCX-go/tools/modules"
)

const usageText = `Usage:
  go tool audit update [-retire <id>]...
  go tool audit check

Commands:
  update  Run govulncheck -json over every module and write tests/expected-audit.json from it: one
          row per dependency's module and advisory, with the version, the version that fixes it and
          its reachability (called, imported or required). An advisory the snapshot holds that is no
          longer reported leaves only when its ID is named with -retire, which may be given more than
          once; an ID named that is not gone is refused. Nothing is written when anything is refused.
  check   Make the same reduction and exit 0 when it is the snapshot's and every row has a
          reachability (called, imported or required); else 1, naming each row that differs.

The last line of each command names the Go it ran under, as "audit check: ran under go1.27.3": the
rows of the standard library are read at the version of that Go, so a difference from the snapshot is
read with that line and not guessed at.

Exit status: 0 when all is right; 1 with each problem on its own line on the error output; 2 for a
command line that is not one of the two.
`

func main() {
	os.Exit(start(context.Background(), os.Args[1:], os.Stdout, os.Stderr))
}

// start reads the command line, finds the repository and its modules, and gives the command the runner of govulncheck.
func start(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	update, retire, exit := parse(args, stdout, stderr)
	if exit >= 0 {
		return exit
	}
	root, err := modules.RootDirectory(ctx)
	if err != nil {
		fmt.Fprintf(stderr, "audit: %v\n", err)
		return 1
	}
	tool, err := New(ctx, root)
	if err != nil {
		fmt.Fprintf(stderr, "audit: %v\n", err)
		return 1
	}
	return command(ctx, update, retire, tool, stdout, stderr)
}

// parse reads the command line: the subcommand and, for update, the IDs of the advisories to let go. The exit is 2,
// with the reason written on the error output, when the command line is not one of the two; it is -1 when it is.
func parse(args []string, stdout, stderr io.Writer) (update bool, retire []string, exit int) {
	if len(args) == 0 || args[0] == "-h" || args[0] == "--help" || args[0] == "help" {
		fmt.Fprint(stdout, usageText)
		if len(args) == 0 {
			return false, nil, 2
		}
		return false, nil, 0
	}
	switch args[0] {
	case "check":
	case "update":
		update = true
	default:
		fmt.Fprintf(stderr, "audit: unknown subcommand %q\n\n%s", args[0], usageText)
		return false, nil, 2
	}
	fs := flag.NewFlagSet("audit "+args[0], flag.ContinueOnError)
	fs.SetOutput(stderr)
	var ids multiFlag
	fs.Var(&ids, "retire", "ID of an advisory to let go; may be given more than once")
	if err := fs.Parse(args[1:]); err != nil {
		return false, nil, 2
	}
	if fs.NArg() != 0 {
		fmt.Fprintln(stderr, "audit: no positional argument is taken")
		fs.Usage()
		return false, nil, 2
	}
	if !update && len(ids) > 0 {
		fmt.Fprintln(stderr, "audit: -retire is taken by update alone")
		fs.Usage()
		return false, nil, 2
	}
	return update, ids, -1
}

// command is one subcommand over the repository as the tool reads it. The runner of govulncheck comes in with the
// tool, as a value, so that no test runs the real one. Each problem is one line on the error output. Wherever a command
// ends after the tool ran, its last line names the Go it ran under, on the stream its own last line went to: the rows
// of the standard library are read at the version of the toolchain that built this command and the govulncheck it runs.
func command(ctx context.Context, update bool, retire []string, tool *Tool, stdout, stderr io.Writer) int {
	name := "audit check"
	if update {
		name = "audit update"
	}
	// ended is the command's exit, after the line that names the Go is written.
	ended := func(exit int, out io.Writer) int {
		fmt.Fprintf(out, "%s: ran under %s\n", name, runtime.Version())
		return exit
	}
	if !update {
		problems, err := tool.Check(ctx)
		if err != nil {
			fmt.Fprintf(stderr, "audit check: %v\n", err)
			return ended(1, stderr)
		}
		if len(problems) > 0 {
			for _, problem := range problems {
				fmt.Fprintln(stderr, problem)
			}
			fmt.Fprintf(stderr, "audit check: FAIL (%d problem(s), each a line above)\n", len(problems))
			return ended(1, stderr)
		}
		fmt.Fprintf(stdout, "audit check: OK (%d module(s) read; %d row(s) as the snapshot holds them, a reachability on each)\n", len(tool.modules), tool.rows)
		return ended(0, stdout)
	}
	problems, err := tool.Update(ctx, retire)
	if err != nil {
		fmt.Fprintf(stderr, "audit update: %v\n", err)
		return ended(1, stderr)
	}
	if len(problems) > 0 {
		for _, problem := range problems {
			fmt.Fprintln(stderr, problem)
		}
		fmt.Fprintf(stderr, "audit update: FAIL: nothing was written (%d problem(s))\n", len(problems))
		return ended(1, stderr)
	}
	fmt.Fprintf(stdout, "audit update: WRITTEN %s (%d module(s) read; %d row(s); %d let go and kept)\n", snapshotFile, len(tool.modules), tool.rows, tool.letGo)
	return ended(0, stdout)
}

// A multiFlag is a flag that may be given more than once: each time adds to its list.
type multiFlag []string

func (m *multiFlag) String() string { return strings.Join(*m, ",") }

func (m *multiFlag) Set(value string) error {
	*m = append(*m, value)
	return nil
}
