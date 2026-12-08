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
         into an empty or absent <directory> outside the key's tree, replacing
         the six application/ files and rendering the README weakness list from
         catalog/catalog.json.
  check  Verify a published tree contains no key-only marker, no file of a folder
         the key keeps for itself, no switch line, no //lint:ignore line, no sink
         marker, no catalogue ID in any file (CWE-<n> in README.md alone, where
         the list names it), no "counterpart" in a Go file, an unrendered marker
         in no README, and all six application files.

What check cannot see:
  - A name, a grouping or an order that sets weak operations apart from safe
    ones: the key's review reads them; no rule here does.
  - A test that asserts a refusal, or a containment, without naming a
    counterpart or a scenario: rules 7 and 8 of the check are not written.
  - What the README and the three other prose files may say of a route, a
    field or a module path (rule 6), and whether the README's list agrees with
    the catalogue: neither is read here.
  - A catalogue ID of a family this tool does not name, written in lower case:
    the shape is read in capitals alone (the 25 families are read in any case).
  - The word "hardened" alone, in a Go file: the word "counterpart" is refused.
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
