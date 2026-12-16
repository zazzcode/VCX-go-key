package modules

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

// RootDirectory is the directory of the root module: from the working directory, the nearest above it that holds a
// go.mod, and then the topmost such directory above it, for a module of this repository does not nest in another. A
// context that has ended is answered with its error before the file system is read.
func RootDirectory(ctx context.Context) (string, error) {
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
			return "", fmt.Errorf("modules: no go.mod found above %s", dir)
		}
		dir = parent
	}
	for has(filepath.Dir(dir)) {
		dir = filepath.Dir(dir)
	}
	return dir, nil
}

// Tracked lists the files git tracks under root, by their paths from it and in order: the files `git ls-files -z
// --cached` names. The command is the context's, and a directory that is not a repository is named with what the
// command says of it.
func Tracked(ctx context.Context, root string) ([]string, error) {
	cmd := exec.CommandContext(ctx, "git", "-C", root, "ls-files", "-z", "--cached")
	out, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("git ls-files: %w: %s", err, strings.TrimSpace(string(out)))
	}
	var files []string
	for _, name := range bytes.Split(out, []byte{0}) {
		if len(name) > 0 {
			files = append(files, string(name))
		}
	}
	slices.Sort(files)
	return files, nil
}

// WorkingTree says whether root is the top of a Git working tree. A directory inside another repository's working tree
// is not one, for what Git would list there is the other's files; a copy of a tree and an exported archive are not
// either. The command is the context's, and a context that has ended answers false.
func WorkingTree(ctx context.Context, root string) bool {
	out, err := exec.CommandContext(ctx, "git", "-C", root, "rev-parse", "--show-toplevel").Output()
	if err != nil {
		return false
	}
	named, err := os.Stat(strings.TrimSpace(string(out)))
	if err != nil {
		return false
	}
	tree, err := os.Stat(root)
	return err == nil && os.SameFile(named, tree)
}
