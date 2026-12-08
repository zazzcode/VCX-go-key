// key-only: tools/publish/tree.go

package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// outInside says whether out lies inside repo. Each path is read with its symbolic links followed: repo as it is, and
// out by its deepest existing ancestor and the path under it, so that a folder not made yet is judged by where it
// would be made. A path that cannot be read as relative to the repository is not inside it.
func outInside(ctx context.Context, repo, out string) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}
	repoReal, err := filepath.EvalSymlinks(repo)
	if err != nil {
		return false, fmt.Errorf("make: resolve repo %q: %w", repo, err)
	}
	ancestor, rest, err := deepestExisting(ctx, out)
	if err != nil {
		return false, err
	}
	ancestorReal, err := filepath.EvalSymlinks(ancestor)
	if err != nil {
		return false, fmt.Errorf("make: resolve out %q: %w", out, err)
	}
	rel, err := filepath.Rel(repoReal, filepath.Join(ancestorReal, rest))
	if err != nil {
		return false, nil
	}
	return rel == "." || (rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))), nil
}

// deepestExisting answers the deepest ancestor of out that exists, and the path under it to out: out itself and ""
// when out is there.
func deepestExisting(ctx context.Context, out string) (ancestor, rest string, err error) {
	if err := ctx.Err(); err != nil {
		return "", "", err
	}
	ancestor, rest = out, ""
	for {
		_, err := os.Lstat(ancestor)
		if err == nil {
			return ancestor, rest, nil
		}
		if !errors.Is(err, os.ErrNotExist) {
			return "", "", fmt.Errorf("make: resolve out %q: %w", out, err)
		}
		parent := filepath.Dir(ancestor)
		if parent == ancestor {
			return ancestor, rest, nil
		}
		rest = filepath.Join(filepath.Base(ancestor), rest)
		ancestor = parent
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
