// key-only: internal/labtest/swapped_copy.go

package labtest

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/zazzcode/VCX-go/internal/launcher/marks"
)

// SwappedCopy copies the tree at root into dest, a directory that is absent or empty and outside the tree, with every
// switch line swapped: the line above each is commented, and the switch line's statement takes its place, at that line's
// indentation. A test then builds from dest as it builds from the repository's root. No Go is parsed.
//
// What is copied is what git names under root, the files it tracks and those that lie there untracked and not ignored.
// Each goes to its path under dest with its mode bits, and nothing of .git does. A switch line is read where the
// publication keeps the file, for there alone is it one of two lines of code: in a file that exists only for the key it
// may be written anywhere, as data, and such a file, and a path the publication drops, are copied as they are.
//
// Refused, naming the file and the line, before anything is built: a switch line whose line above is blank or a comment,
// one that is the first line of its file, and one whose statement cannot be read. Refused, naming the path, is what
// cannot be copied faithfully: a symbolic link, a submodule and a file git names that is not there. Whatever the error,
// nothing is then left of dest.
func SwappedCopy(ctx context.Context, root, dest string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	tree, err := filepath.Abs(root)
	if err != nil {
		return fmt.Errorf("labtest: %s: %w", root, err)
	}
	into, err := filepath.Abs(dest)
	if err != nil {
		return fmt.Errorf("labtest: %s: %w", dest, err)
	}
	if within(into, tree) {
		return fmt.Errorf("labtest: %s is inside the tree it would copy, %s", dest, root)
	}
	names, err := listed(ctx, tree)
	if err != nil {
		return err
	}
	held, err := os.ReadDir(into)
	if err == nil && len(held) > 0 {
		return fmt.Errorf("labtest: %s is not empty: %d entries are in it, and a copy is made into a directory that is absent or empty", dest, len(held))
	}
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("labtest: %s cannot be read: %w", dest, err)
	}
	if err := os.MkdirAll(into, 0o755); err != nil {
		return fmt.Errorf("labtest: %s cannot be made: %w", dest, err)
	}
	for _, name := range names {
		if err := ctx.Err(); err != nil {
			return errors.Join(err, os.RemoveAll(into))
		}
		if err := copySwapped(ctx, tree, into, name); err != nil {
			return errors.Join(err, os.RemoveAll(into))
		}
	}
	return nil
}

// within says whether path is dir or lies under it.
func within(path, dir string) bool {
	rel, err := filepath.Rel(dir, path)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// listed is what git names under root: the files it tracks and those that lie there untracked and not ignored, in the
// order of their paths. A directory that is not a repository is named with what git says of it.
func listed(ctx context.Context, root string) ([]string, error) {
	cmd := exec.CommandContext(ctx, "git", "-C", root, "ls-files", "-z", "--cached", "--others", "--exclude-standard")
	out, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("labtest: the files of %s cannot be listed: git ls-files: %w: %s", root, err, strings.TrimSpace(string(out)))
	}
	var names []string
	for _, name := range bytes.Split(out, []byte{0}) {
		if len(name) > 0 {
			names = append(names, string(name))
		}
	}
	slices.Sort(names)
	return names, nil
}

// copySwapped copies one file git names, swapped where it is kept, to its path under dest with its mode bits.
func copySwapped(ctx context.Context, root, dest, name string) error {
	from := filepath.Join(root, filepath.FromSlash(name))
	info, err := os.Lstat(from)
	switch {
	case errors.Is(err, os.ErrNotExist):
		return fmt.Errorf("labtest: %s is named by git and is not there", name)
	case err != nil:
		return fmt.Errorf("labtest: %s cannot be read: %w", name, err)
	case info.Mode()&os.ModeSymlink != 0:
		return fmt.Errorf("labtest: %s is a symbolic link, which a copy does not keep as it is", name)
	case info.IsDir():
		return fmt.Errorf("labtest: %s is a directory that git names as a file, a submodule, which a copy does not keep as it is", name)
	}
	data, err := os.ReadFile(from)
	if err != nil {
		return fmt.Errorf("labtest: %s cannot be read: %w", name, err)
	}
	if first, _, _ := bytes.Cut(data, []byte("\n")); marks.Kept(name, string(first)) {
		if data, err = swapped(name, data); err != nil {
			return err
		}
	}
	to := filepath.Join(dest, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
		return fmt.Errorf("labtest: %s cannot be made: %w", to, err)
	}
	if err := os.WriteFile(to, data, info.Mode().Perm()); err != nil {
		return fmt.Errorf("labtest: %s cannot be written: %w", name, err)
	}
	// The mode bits are set after the writing, for the umask of the process is not the file's.
	return os.Chmod(to, info.Mode().Perm())
}

// swapped gives what a kept file holds in the copy: each switch line's statement in the place of the line above it, at
// that line's indentation, and that line commented. A statement that is empty puts nothing in its place. The two forms are
// read by the package of the patterns and nowhere else.
func swapped(file string, data []byte) ([]byte, error) {
	lines := strings.Split(string(data), "\n")
	out := make([]string, 0, len(lines))
	for i, line := range lines {
		if !marks.IsCommentedSwitch(line) {
			out = append(out, line)
			continue
		}
		_, statement, ok := marks.Switch(line)
		if !ok {
			return nil, fmt.Errorf("labtest: %s:%d: a switch line whose statement cannot be read: %s", file, i+1, strings.TrimSpace(line))
		}
		if i == 0 {
			return nil, fmt.Errorf("labtest: %s:%d: a switch line on the first line of its file, with no line above it", file, i+1)
		}
		above := lines[i-1]
		body := strings.TrimLeft(above, " \t")
		switch {
		case body == "":
			return nil, fmt.Errorf("labtest: %s:%d: a switch line whose line above is blank", file, i+1)
		case strings.HasPrefix(body, "//") || strings.HasPrefix(body, "/*") || strings.HasPrefix(body, "*"):
			return nil, fmt.Errorf("labtest: %s:%d: a switch line whose line above is a comment", file, i+1)
		}
		// The line above was written out as it was a line ago: it is commented where it stands, and the statement
		// follows it.
		indent := above[:len(above)-len(body)]
		out[len(out)-1] = indent + "// " + body
		if statement != "" {
			out = append(out, indent+statement)
		}
	}
	return []byte(strings.Join(out, "\n")), nil
}
