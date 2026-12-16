// Package modules finds the Go modules of the repository and reads their go.mod files: the root, proto/, each shared
// library under internal/ and each service. It is what tools/each runs a command in and what tests/modules_test.go
// reads. A module does not nest in another (ADR-001), so the walk does not enter a module's directories.
package modules

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

// Root is the module path of the repository's root module.
const Root = "github.com/zazzcode/VCX-go"

// Services are the directories of the modules that hold the lab's four processes.
var Services = []string{"gateway", "accounts", "trading", "notifications"}

// A Module is one Go module of the repository.
type Module struct {
	Path   string // its directory, relative to the repository's and with forward slashes: "." for the root
	Module string // its module path
}

// Dir is the module's directory under root.
func (m Module) Dir(root string) string {
	return filepath.Join(root, filepath.FromSlash(m.Path))
}

// Name is the last element of the module path: "labconfig" for a shared library, "VCX-go" for the root.
func (m Module) Name() string {
	return m.Module[strings.LastIndex(m.Module, "/")+1:]
}

// IsService says whether the module is one of the four processes of the lab.
func (m Module) IsService() bool {
	return slices.Contains(Services, strings.TrimPrefix(m.Module, Root+"/"))
}

// Find lists the modules under root: the root first, then the others by path. A directory whose name starts with a dot
// is not entered. The walk ends with the context's error when the context does.
func Find(ctx context.Context, root string) ([]Module, error) {
	root = filepath.Clean(root)
	var list []Module
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		switch {
		case err != nil:
			return err
		case !entry.IsDir():
			return nil
		case path != root && strings.HasPrefix(entry.Name(), "."):
			return filepath.SkipDir
		}
		if _, err := os.Stat(filepath.Join(path, "go.mod")); err != nil {
			return nil
		}
		mod, err := Read(ctx, path)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		list = append(list, Module{Path: filepath.ToSlash(rel), Module: mod.Module.Path})
		if path == root {
			return nil // the root is walked: the other modules are under it
		}
		return filepath.SkipDir
	})
	if err != nil {
		return nil, fmt.Errorf("modules: %s: %w", root, err)
	}
	if len(list) == 0 {
		return nil, fmt.Errorf("modules: no go.mod under %s", root)
	}
	slices.SortFunc(list, func(a, b Module) int {
		switch {
		case a.Path == b.Path:
			return 0
		case a.Path == ".": // the root first, then the others by path
			return -1
		case b.Path == ".":
			return 1
		}
		return cmp.Compare(a.Path, b.Path)
	})
	return list, nil
}

// A Require is one requirement of a go.mod file.
type Require struct {
	Path     string
	Version  string
	Indirect bool
}

// A Replace is one replace directive: Old is the module replaced and New what replaces it, a directory of the
// repository when New.Version is empty.
type Replace struct {
	Old Require
	New Require
}

// A Tool is one tool directive.
type Tool struct {
	Path string
}

// A GoMod is what tests read from a go.mod file, as `go mod edit -json` prints it.
type GoMod struct {
	Module    struct{ Path string }
	Go        string
	Toolchain string
	Require   []Require
	Replace   []Replace
	Tool      []Tool
}

// Read runs `go mod edit -json` in a module's directory, with GOWORK=off, and decodes what it prints. The command is the
// context's and ends when the context does. A go.mod the go command cannot read is named with what the command says of it.
func Read(ctx context.Context, dir string) (GoMod, error) {
	var mod GoMod
	cmd := exec.CommandContext(ctx, "go", "mod", "edit", "-json")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOWORK=off")
	out, err := cmd.Output()
	if err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) && len(exit.Stderr) > 0 {
			return mod, fmt.Errorf("modules: %s: go mod edit -json: %w: %s", dir, err, strings.TrimSpace(string(exit.Stderr)))
		}
		return mod, fmt.Errorf("modules: %s: go mod edit -json: %w", dir, err)
	}
	if err := json.Unmarshal(out, &mod); err != nil {
		return mod, fmt.Errorf("modules: %s: go mod edit -json: %w", dir, err)
	}
	return mod, nil
}
