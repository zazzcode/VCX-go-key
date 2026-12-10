package main

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

// limit is the count of lines a file stays under: 400 lines or more is over it.
const limit = 400

// generatedMark is what the first lines of a generated Go file hold: a line that begins with it, among the first ten.
const generatedMark = "// Code generated "

// notRead are the folders the check passes over: the two that hold the agents' skills and definitions, vendored as
// they are, and the one that holds the documents a plan is written in, which may run long.
var notRead = []string{".agents/", ".zcode/", ".zazz/specifications/"}

// An over is one file over the line.
type over struct {
	File  string // from the repository's root, with forward slashes
	Lines int
}

// A reading is what one run of the check finds.
type reading struct {
	Over      []over
	Documents int // the documents read
	Sources   int // the hand-written Go files read
	Generated int // the Go files passed over as generated
}

// read names each tracked file that is over the line, and counts what it read.
func read(ctx context.Context, root string) (*reading, error) {
	tracked, err := trackedFiles(ctx, root)
	if err != nil {
		return nil, err
	}
	found := &reading{}
	for _, file := range tracked {
		if !isRead(file) {
			continue
		}
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(file)))
		if err != nil {
			return nil, fmt.Errorf("%s cannot be read: %w", file, err)
		}
		if strings.HasSuffix(file, ".go") {
			if generated(data) {
				found.Generated++
				continue
			}
			found.Sources++
		} else {
			found.Documents++
		}
		if lines := count(data); lines >= limit {
			found.Over = append(found.Over, over{File: file, Lines: lines})
		}
	}
	return found, nil
}

// trackedFiles lists the files git tracks under root, in order. The command is the context's, and a directory that is
// not a repository is named with what the command says of it.
func trackedFiles(ctx context.Context, root string) ([]string, error) {
	cmd := exec.CommandContext(ctx, "git", "-C", root, "ls-files", "-z", "--cached")
	out, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("the files of %s cannot be listed: git ls-files: %w: %s", root, err, strings.TrimSpace(string(out)))
	}
	var files []string
	for _, name := range bytes.Split(out, []byte{0}) {
		if len(name) > 0 {
			files = append(files, string(name))
		}
	}
	return slices.Sorted(slices.Values(files)), nil
}

// isRead says whether the check reads a tracked file, by its path: a document or a Go file, outside the folders not read.
func isRead(file string) bool {
	for _, folder := range notRead {
		if strings.HasPrefix(file, folder) {
			return false
		}
	}
	return strings.HasSuffix(file, ".md") || strings.HasSuffix(file, ".go")
}

// generated says whether a Go file is generated: one of its first ten lines begins with the mark.
func generated(data []byte) bool {
	for i, line := range strings.Split(string(data), "\n") {
		if i == 10 {
			break
		}
		if strings.HasPrefix(line, generatedMark) {
			return true
		}
	}
	return false
}

// count is the lines of a file: as wc -l counts them, and a last line with no newline after it as one more.
func count(data []byte) int {
	lines := bytes.Count(data, []byte{'\n'})
	if len(data) > 0 && data[len(data)-1] != '\n' {
		lines++
	}
	return lines
}
