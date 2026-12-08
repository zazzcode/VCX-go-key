// key-only: tools/publish/main.go

// Command publish builds the clean VCX-go repository tree from a clean commit of VCX-go-key and checks a published tree
// for any leaked answers (000a D-12, D-13).
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"maps"
	"os"
	"slices"
	"strings"
)

const usageText = `Usage:
  go tool publish make -commit <sha> -out <directory> [-repo <directory>]
  go tool publish check <directory>

Commands:
  make   Build the clean VCX-go tree from a clean checkout of the key at <sha>
         into an empty or absent <directory>, replacing the six application/
         files and rendering the README weakness list from catalog/catalog.json.
  check  Verify a published tree contains no key-only markers, dropped paths,
         switch lines, sink markers, //lint:ignore lines, catalogue IDs in Go
         comments or application files, or "counterpart" in Go files, and that
         all six application files exist.

What check cannot see:
  - A test or identifier name, a grouping, or an order that sets weak operations
    apart from safe ones (those require human review in the key).
  - A refusal asserted without naming a counterpart function, or a containment
    test with no fixed token of its own.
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
	switch args[0] {
	case "make":
		return runMake(ctx, args[1:], stdout, stderr)
	case "check":
		return runCheck(ctx, args[1:], stdout, stderr)
	default:
		fmt.Fprintf(stderr, "publish: unknown subcommand %q\n\n%s", args[0], usageText)
		return 2
	}
}

func runMake(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("publish make", flag.ContinueOnError)
	fs.SetOutput(stderr)
	var opts MakeOptions
	fs.StringVar(&opts.Commit, "commit", "", "commit SHA or ref of the key repository to publish (required)")
	fs.StringVar(&opts.OutDir, "out", "", "empty or absent output directory (required)")
	fs.StringVar(&opts.RepoDir, "repo", ".", "source key repository directory")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 0 || opts.Commit == "" || opts.OutDir == "" {
		fmt.Fprintln(stderr, "publish make: -commit and -out are required, with no positional arguments")
		fs.Usage()
		return 2
	}
	sum, err := Make(ctx, opts)
	if err != nil {
		fmt.Fprintf(stderr, "publish make: %v\n", err)
		return 1
	}
	fmt.Fprintf(stdout, "published commit %s -> %s\n", sum.Commit, opts.OutDir)
	fmt.Fprintf(stdout, "copied files: %d; replaced application files: %d; active weaknesses: %d\n",
		sum.CopiedFiles, sum.ReplacedAppFiles, sum.ActiveWeaknesses)
	fmt.Fprintf(stdout, "removed lines: switch=%d lint:ignore=%d sink-marker=%d\n",
		sum.DroppedSwitchLines, sum.DroppedLintIgnores, sum.StrippedSinkMarkers)
	if len(sum.DroppedRootTools) > 0 {
		fmt.Fprintf(stdout, "dropped root tools: %s\n", strings.Join(sum.DroppedRootTools, ", "))
	}
	for _, rule := range slices.Sorted(maps.Keys(sum.DroppedByRule)) {
		fmt.Fprintf(stdout, "dropped (%s): %d\n", rule, sum.DroppedByRule[rule])
	}
	return 0
}

func runCheck(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("publish check", flag.ContinueOnError)
	fs.SetOutput(stderr)
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 1 {
		fmt.Fprintln(stderr, "publish check: exactly one directory argument is required")
		return 2
	}
	dir := fs.Arg(0)
	findings, err := Check(ctx, dir)
	if err != nil {
		fmt.Fprintf(stderr, "publish check: %v\n", err)
		return 1
	}
	if len(findings) == 0 {
		fmt.Fprintf(stdout, "publish check: OK (%s)\n", dir)
		return 0
	}
	for _, f := range findings {
		fmt.Fprintln(stderr, f.String())
	}
	fmt.Fprintf(stderr, "publish check: FAIL (%d finding(s))\n", len(findings))
	return 1
}
