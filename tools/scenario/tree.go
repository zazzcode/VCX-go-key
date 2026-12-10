// key-only: tools/scenario/tree.go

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

	"github.com/zazzcode/VCX-go/internal/launcher/marks"
)

// rootDirectory is the directory of the root module: from the working directory, the nearest that holds a go.mod, and
// then the topmost such directory above it, since a module does not nest in another. A context that has ended is
// answered with its error before the file system is read.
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

// A tree is the repository as the check reads it: its root, the files git tracks, and what a file holds, read once.
type tree struct {
	root    string
	tracked []string          // the paths git tracks, from the root and in order
	text    map[string][]byte // what a file holds, read once; nil for one that cannot be read
}

// readTree lists the files git tracks under root. The command is the context's, and a directory that is not a
// repository is named with what the command says of it.
func readTree(ctx context.Context, root string) (*tree, error) {
	cmd := exec.CommandContext(ctx, "git", "-C", root, "ls-files", "-z", "--cached")
	out, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("%s: git ls-files: %w: %s", root, err, strings.TrimSpace(string(out)))
	}
	t := &tree{root: root, text: map[string][]byte{}}
	for _, name := range bytes.Split(out, []byte{0}) {
		if len(name) > 0 {
			t.tracked = append(t.tracked, string(name))
		}
	}
	slices.Sort(t.tracked)
	return t, nil
}

// has says whether the file is there, on the disk. A context that has ended is answered before it is read.
func (t *tree) has(ctx context.Context, file string) bool {
	if err := ctx.Err(); err != nil {
		return false
	}
	info, err := os.Stat(filepath.Join(t.root, filepath.FromSlash(file)))
	return err == nil && !info.IsDir()
}

// read gives what the file holds, from the repository's root; nil when it cannot be read, and nil when the context has
// ended. A file is read once.
func (t *tree) read(ctx context.Context, file string) []byte {
	if err := ctx.Err(); err != nil {
		return nil
	}
	if data, there := t.text[file]; there {
		return data
	}
	data, err := os.ReadFile(filepath.Join(t.root, filepath.FromSlash(file)))
	if err != nil {
		data = nil
	}
	t.text[file] = data
	return data
}

// trackedKept are the files git tracks that the publication keeps, in the order of their paths.
func (t *tree) trackedKept(ctx context.Context) []string {
	var kept []string
	for _, file := range t.tracked {
		data := t.read(ctx, file)
		if data == nil {
			continue
		}
		if marks.Kept(file, firstLine(data)) {
			kept = append(kept, file)
		}
	}
	return kept
}

// firstLine is the first line of a file's text, without its end.
func firstLine(data []byte) string {
	return strings.TrimSuffix(strings.SplitN(string(data), "\n", 2)[0], "\r")
}

// linesOf splits a file's text into its lines, without their ends; a last line with no end is a line.
func linesOf(data []byte) []string {
	return strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
}
