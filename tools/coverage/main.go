// key-only: tools/coverage/main.go

// Command coverage asks, from the catalogue and the snapshot, the two questions the plan asks of the whole lab: whether
// every category of the OWASP Top 10 of 2025, of the OWASP Top 10 of 2021 and of the OWASP API Security Top 10 has a
// scenario or a pin (SC4), and whether four modules at least are vulnerable in one service and patched in another (SC7).
//
//	go tool coverage check
//
// It exits 0 when both are answered yes; else 1, with one line per problem on the error output: each category that has
// neither an active entry nor a pin, and each module vulnerable in a service that no other service patches. An active
// entry carries a category by its owasp fields; a pin is a row of the snapshot whose module is not the standard library,
// in a service's module, and the pins carry one category of each edition of the Top 10 alone: Vulnerable and Outdated
// Components.
//
// The command runs from the root module's directory, with GOWORK=off as every go command here. It writes nothing. It
// exists only for the key: it reads the catalogue and the snapshot, which name the answers.
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const usageText = `Usage:
  go tool coverage check

Commands:
  check  Exit 0 when every category of the OWASP Top 10 of 2025, of the OWASP Top 10 of 2021 and of
         the API Security Top 10 has an active entry or a pin, and when four modules at least are
         vulnerable in one service and patched in another; else 1, naming each category and each
         module that is wanting.

Exit status: 0 when both are answered yes; 1 with each problem on its own line on the error output; 2
for a command line that is not the one.
`

func main() {
	os.Exit(start(context.Background(), os.Args[1:], os.Stdout, os.Stderr))
}

// start reads the command line, finds the repository, and runs the check.
func start(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 || args[0] == "-h" || args[0] == "--help" || args[0] == "help" {
		fmt.Fprint(stdout, usageText)
		if len(args) == 0 {
			return 2
		}
		return 0
	}
	if args[0] != "check" {
		fmt.Fprintf(stderr, "coverage: unknown subcommand %q\n\n%s", args[0], usageText)
		return 2
	}
	fs := flag.NewFlagSet("coverage check", flag.ContinueOnError)
	fs.SetOutput(stderr)
	if err := fs.Parse(args[1:]); err != nil {
		return 2
	}
	if fs.NArg() != 0 {
		fmt.Fprintln(stderr, "coverage: no positional argument is taken")
		fs.Usage()
		return 2
	}
	root, err := rootDirectory(ctx)
	if err != nil {
		fmt.Fprintf(stderr, "coverage: %v\n", err)
		return 1
	}
	report, err := check(ctx, root)
	if err != nil {
		fmt.Fprintf(stderr, "coverage check: %v\n", err)
		return 1
	}
	if len(report.Problems) > 0 {
		for _, problem := range report.Problems {
			fmt.Fprintln(stderr, problem)
		}
		fmt.Fprintf(stderr, "coverage check: FAIL (%d line(s): %d under SC4 and %d under SC7)\n", len(report.Problems), report.under("SC4"), report.under("SC7"))
		return 1
	}
	fmt.Fprintf(stdout, "coverage check: OK (%d categories of the three lists, each with an active entry or a pin; %d pin(s): %s; %d module(s) vulnerable in one service and patched in another, %d asked)\n",
		len(top10)*2+len(apiTop10), len(report.Pins), orNone(strings.Join(report.Pins, ", ")), len(report.Controls), minimum)
	return 0
}

// check reads the catalogue and the snapshot under root, reads the build list of each service when a pin asks for it,
// and answers the two questions.
func check(ctx context.Context, root string) (*report, error) {
	entries, err := readCatalog(ctx, filepath.Join(root, catalogFile))
	if err != nil {
		return nil, err
	}
	held, there, err := readSnapshot(ctx, filepath.Join(root, snapshotFile))
	if err != nil {
		return nil, err
	}
	if !there {
		return nil, fmt.Errorf("%s is not there: write it with go tool audit update", snapshotFile)
	}
	var lists map[string]map[string]string
	if wanted := modulesOfPins(held); len(wanted) > 0 {
		if lists, err = buildLists(ctx, root); err != nil {
			return nil, err
		}
	}
	return ask(entries, held, lists), nil
}

// rootDirectory is the directory of the root module: the nearest above the working directory that holds a go.mod and
// has none above it, for a module of this repository does not nest in another (ADR-001).
func rootDirectory(ctx context.Context) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	has := func(dir string) bool {
		_, err := os.Stat(filepath.Join(dir, "go.mod"))
		return err == nil
	}
	for !has(dir) {
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("no go.mod found above %s", dir)
		}
		dir = parent
	}
	for has(filepath.Dir(dir)) {
		dir = filepath.Dir(dir)
	}
	return dir, nil
}
