// Command size keeps a file of the repository within a reader's reach: it fails when a tracked document, or a
// hand-written Go file, is 400 lines or more.
//
//	go tool size check
//
// A document is a tracked file whose name ends in .md. A Go file is generated, and is not read, when one of its first
// ten lines begins, its leading blanks trimmed, with `// Code generated `. The folders the check passes over are named,
// one a path a line, in the file beside the tool where the tree holds one; a tree that holds none reads every file.
//
// Exit 0 when no file is over the line; 1 when one is, naming each file and its count; 2 for a command line that is
// not the one. The command runs from the root module's directory, reads the files git tracks, and writes nothing.
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

const usageText = `Usage:
  go tool size check

Commands:
  check  Exit 0 when no tracked document (*.md) and no hand-written Go file is 400 lines or more;
         else 1, naming each file and its count. A Go file is generated, and is not read, when one of
         its first ten lines begins, leading blanks trimmed, with "// Code generated ". The folders
         the check passes over are named, one a path a line, in the file beside the tool where the tree
         holds one; a tree that holds none reads every file.

Exit status: 0 when no file is over the line; 1 with each file on its own line on the error output; 2 for a
command line that is not the one.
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
		fmt.Fprintf(stderr, "size: unknown subcommand %q\n\n%s", args[0], usageText)
		return 2
	}
	fs := flag.NewFlagSet("size check", flag.ContinueOnError)
	fs.SetOutput(stderr)
	if err := fs.Parse(args[1:]); err != nil {
		return 2
	}
	if fs.NArg() != 0 {
		fmt.Fprintln(stderr, "size: no positional argument is taken")
		fs.Usage()
		return 2
	}
	root, err := rootDirectory(ctx)
	if err != nil {
		fmt.Fprintf(stderr, "size: %v\n", err)
		return 1
	}
	reading, err := read(ctx, root)
	if err != nil {
		fmt.Fprintf(stderr, "size check: %v\n", err)
		return 1
	}
	if len(reading.Over) > 0 {
		for _, one := range reading.Over {
			fmt.Fprintf(stderr, "%s: %d lines\n", one.File, one.Lines)
		}
		fmt.Fprintf(stderr, "size check: FAIL (%d file(s) of %d lines or more)\n", len(reading.Over), limit)
		return 1
	}
	fmt.Fprintf(stdout, "size check: OK (%d document(s) and %d hand-written Go file(s) read, each under %d lines)\n", reading.Documents, reading.Sources, limit)
	return 0
}

// rootDirectory is the directory of the root module: the nearest above the working directory that holds a go.mod and
// has none above it, for a module of this repository does not nest in another.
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
