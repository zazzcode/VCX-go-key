// key-only: tools/scenario/main.go

// Command scenario keeps the ground truth of the catalogue honest: it reads the catalogue and the two files written
// from it, checks them, and writes the files.
//
//	go tool scenario check
//	go tool scenario update
//
// check exits 0 when the catalogue validates against catalog/catalog.schema.json, every entry is as this repository
// requires, and the two files under tests/ are what the catalogue gives; else 1, with one line per finding on the
// error output: the entry, the file, the line and what is wrong. update writes tests/expected-hashes.json and
// tests/expected-scanner-findings.json, and writes nothing when anything is wrong with the catalogue: a snapshot must
// never capture a mistake. Both run from the root module's directory, with GOWORK=off as every go command here.
//
// The command exists only for the key: the catalogue and the files it writes name the answers, and the publication
// drops them and it.
package main

import (
	"context"
	"flag"
	"fmt"

	"github.com/zazzcode/VCX-go/tools/modules"
	"io"
	"os"
)

const usageText = `Usage:
  go tool scenario check
  go tool scenario update

Commands:
  check   Exit 0 when catalog/catalog.json validates against catalog/catalog.schema.json, when
          every entry names files that exist and a marker on a line of its source, when every
          active entry has a counterpart or a hardened value, a span, its sites, an end-to-end
          test and a request under postman/, when each registered file hashes to what
          tests/expected-hashes.json holds, when each start of the lab holds exactly one switch
          line and no other file the publication keeps holds one, when each site of an active
          entry is a file only the key keeps that holds its ID, when an active entry's ID is
          written nowhere else in a file the publication keeps, and when
          tests/expected-scanner-findings.json is what the catalogue gives. Else 1.
  update Write tests/expected-hashes.json and tests/expected-scanner-findings.json from the
          catalogue; write nothing, and exit 1, when anything is wrong with the catalogue.

Exit status: 0 when all is right (and written, for update); 1 with one line per finding on the
error output; 2 for a command line that is not one of the two.
`

func main() {
	os.Exit(run(context.Background(), os.Args[1:], os.Stdout, os.Stderr))
}

func run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 || args[0] == "-h" || args[0] == "--help" || args[0] == "help" {
		fmt.Fprint(stdout, usageText)
		if len(args) == 0 {
			return 2
		}
		return 0
	}
	update := false
	switch args[0] {
	case "check":
	case "update":
		update = true
	default:
		fmt.Fprintf(stderr, "scenario: unknown subcommand %q\n\n%s", args[0], usageText)
		return 2
	}
	fs := flag.NewFlagSet("scenario "+args[0], flag.ContinueOnError)
	fs.SetOutput(stderr)
	if err := fs.Parse(args[1:]); err != nil {
		return 2
	}
	if fs.NArg() != 0 {
		fmt.Fprintln(stderr, "scenario: no positional argument is taken")
		fs.Usage()
		return 2
	}
	root, err := modules.RootDirectory(ctx)
	if err != nil {
		fmt.Fprintf(stderr, "scenario: %v\n", err)
		return 1
	}
	if !update {
		report, err := Check(ctx, root)
		if err != nil {
			fmt.Fprintf(stderr, "scenario check: %v\n", err)
			return 1
		}
		if len(report.Findings) > 0 {
			for _, f := range report.Findings {
				fmt.Fprintln(stderr, f.String())
			}
			fmt.Fprintf(stderr, "scenario check: FAIL (%d finding(s))\n", len(report.Findings))
			return 1
		}
		fmt.Fprintf(stdout, "scenario check: OK (%d entries: %d active, %d not ported; %d registered file(s) match tests/expected-hashes.json; "+
			"tests/expected-scanner-findings.json matches the catalogue, %d row(s); %d switch line(s) counted, one to a file; %d of the active entries have a request under postman/)\n",
			report.Entries, report.Active, report.NotPorted, report.Registered, report.Rows, report.Switches, report.Requested)
		return 0
	}
	report, err := Update(ctx, root)
	if err != nil {
		fmt.Fprintf(stderr, "scenario update: %v\n", err)
		return 1
	}
	if len(report.Findings) > 0 {
		for _, f := range report.Findings {
			fmt.Fprintln(stderr, f.String())
		}
		fmt.Fprintf(stderr, "scenario update: FAIL: nothing was written, the catalogue is not right (%d finding(s))\n", len(report.Findings))
		return 1
	}
	fmt.Fprintf(stdout, "scenario update: WRITTEN tests/expected-hashes.json (%d file(s)) and tests/expected-scanner-findings.json (%d row(s))\n",
		report.Registered, report.Rows)
	return 0
}
