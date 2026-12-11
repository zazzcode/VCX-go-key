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
  go tool publish check [-repo <directory>] <directory>

Commands:
  make   Build the clean VCX-go tree from a clean checkout of the key at <sha>
         into an empty or absent <directory> outside the key's tree, replacing
         the six application/ files and rendering the README weakness list from
         catalog/catalog.json. The tree is staged first, and there every module
         is built, formatted and vetted, every suite the application's own
         workflow runs passes, and the check passes with all its rules, before
         anything is written.
  check  Verify a published tree contains no key-only marker, no file of a folder
         the key keeps for itself, no switch line, no //lint:ignore line, no sink
         marker, no catalogue ID in any file (CWE-<n> in README.md alone, where
         the list names it), no "counterpart" in a Go file, an unrendered marker
         in no README, and all six application files.

What check reads beside the tree, in the key (-repo: the directory it runs in
by default; the catalogue may be absent there, the eight pages may not):
  - rule 6, the four prose files of application/. The README names no path of
    the tree, no route and no field of the schema, and its list is the
    catalogue's, class for class and count for count. The other three name no
    file of a sink, no weak operation, and no route and no field of an
    operation whose row carries a scenario, as the four service specifications'
    tables write them.
  - rule 7, a _test.go file of a sink's package that names weak operations of
    the catalogue and none of the package's other operations.
  - rule 8, a _test.go file that names a function a Counterparts cell of the
    four map pages, or an active entry's safeControl, names, and asserts a
    refusal: a gRPC code of one, 401, 403, UNAUTHENTICATED or FORBIDDEN; an
    error an assertion of the file calls refused, denied, blocked or rejected;
    a recovered panic that is read.

What check cannot see:
  - A name, a grouping or an order that sets weak operations apart from safe
    ones: the key's review reads them; no rule here does.
  - A refusal asserted without the name of what refuses it; a containment.
  - A path, a route or a field of one word written in plain prose, a weakness
    named with neither a CWE nor a count of scenarios.
  - A catalogue ID of a family this tool does not name, written in lower case:
    the shape is read in capitals alone (the 25 families are read in any case).
  - The word "hardened" alone, in a Go file: the word "counterpart" is refused.
`

// makeRunner is how the make command runs the commands of the staged tree when its entry is asked for a publication:
// nil, a real run. A test of the entry gives a runner of its own and puts this back, so that no unit test runs a real
// suite.
var makeRunner runner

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
	opts.Run = makeRunner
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
	for _, one := range sum.Ran {
		fmt.Fprintf(stdout, "ran before writing: %s in %d place(s), %s\n", one.Step, one.Places, one.Took)
	}
	fmt.Fprintln(stdout, "the check of the staged tree, before writing: OK")
	return 0
}

func runCheck(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("publish check", flag.ContinueOnError)
	fs.SetOutput(stderr)
	var repo string
	fs.StringVar(&repo, "repo", ".", "the key's repository, whose catalogue, port map and service specifications the check reads")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 1 {
		fmt.Fprintln(stderr, "publish check: exactly one directory argument is required")
		return 2
	}
	dir := fs.Arg(0)
	key, err := ReadKey(ctx, repo)
	if err != nil {
		fmt.Fprintf(stderr, "publish check: %v\n", err)
		return 1
	}
	findings, err := Check(ctx, dir, key)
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
