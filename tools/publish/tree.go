// key-only: tools/publish/tree.go

package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// outInside says whether out lies inside repo, judged by the files themselves and not by the letters of the paths: the
// repository against each existing ancestor of out, from out up to the root, by os.SameFile. A disk that does not tell
// one case from another is then no way in, and a path that reaches the repository through a parent or a symbolic link is
// seen for what it is. A folder not made yet is judged by where it would be made.
func outInside(ctx context.Context, repo, out string) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}
	repoInfo, err := os.Stat(repo)
	if err != nil {
		return false, fmt.Errorf("make: stat repo %q: %w", repo, err)
	}
	for dir := filepath.Clean(out); ; dir = filepath.Dir(dir) {
		if err := ctx.Err(); err != nil {
			return false, err
		}
		info, err := os.Stat(dir)
		switch {
		case err == nil:
			if os.SameFile(repoInfo, info) {
				return true, nil
			}
		case !errors.Is(err, os.ErrNotExist):
			return false, fmt.Errorf("make: resolve out %q: %w", out, err)
		}
		if parent := filepath.Dir(dir); parent == dir {
			return false, nil
		}
	}
}

// ensureEmptyOrAbsent answers an error when the directory is there and holds an entry: make writes into a new, empty
// directory and nothing else (000a D-12 step 1).
func ensureEmptyOrAbsent(ctx context.Context, dir string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return fmt.Errorf("make: read output directory %s: %w", dir, err)
	}
	if len(entries) > 0 {
		return fmt.Errorf("make: output directory %s is not empty", dir)
	}
	return nil
}

func writeFileClean(ctx context.Context, dst string, data []byte, mode fs.FileMode) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	return os.WriteFile(dst, data, mode)
}

// copyDirContents writes the staged tree into dstDir, each entry of the walk answered to the context first.
func copyDirContents(ctx context.Context, srcDir, dstDir string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := os.MkdirAll(dstDir, 0o755); err != nil {
		return err
	}
	return filepath.WalkDir(srcDir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		rel, err := filepath.Rel(srcDir, p)
		if err != nil || rel == "." {
			return err
		}
		target := filepath.Join(dstDir, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, info.Mode().Perm())
	})
}
