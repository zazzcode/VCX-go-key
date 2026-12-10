// Package tests holds the repository's own tests: the shape of its Go modules, as ADR-001 rules it.
package tests

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/VCX-go/tools/modules"
)

// canonical is a version as the go command writes a requirement: a release, with a pre-release, of which a pseudo-version
// is one, or with build metadata. It is what an exact requirement is: never a range, a branch or a moving name, and never
// a version with a part missing.
var canonical = regexp.MustCompile(`^v(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)(-[0-9A-Za-z-]+(\.[0-9A-Za-z-]+)*)?(\+[0-9A-Za-z-]+(\.[0-9A-Za-z-]+)*)?$`)

func TestCanonicalVersions(t *testing.T) {
	// What an exact requirement looks like, and what does not: each form the go command writes once, and each way of
	// naming a moving version.
	for _, v := range []string{"v1.36.12", "v1.36.12-20261204210525-474a40234d2e.2", "v0.0.0-20260817212433-ac3dfec99bb1",
		"v1.85.1-0.20260101000000-abcdef123456", "v1.2.3-rc.0.20260101000000-abcdef123456", "v1.2.3-beta.1", "v1.2.3-beta.1+build.5"} {
		if !canonical.MatchString(v) {
			t.Errorf("%q is an exact version, and is refused", v)
		}
	}
	for _, v := range []string{"", "v2", "v1.2", "v1.02.3", "v1.2.3.4", "1.2.3", "master", "latest", "v1.2.3+", "v1.2.3+"} {
		if canonical.MatchString(v) {
			t.Errorf("%q is not an exact version, and is accepted", v)
		}
	}
}

// A moduleOf is one of the repository's modules with its go.mod file read.
type moduleOf struct {
	at   modules.Module
	mod  modules.GoMod
	root string
}

// repository is the root of the repository: the directory of the module this package belongs to.
func repository(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs("..")
	if err != nil {
		t.Fatal(err)
	}
	return root
}

// modulesOf lists the repository's modules with their go.mod files.
func modulesOf(t *testing.T) []moduleOf {
	t.Helper()
	root := repository(t)
	list, err := modules.Find(t.Context(), root)
	if err != nil {
		t.Fatalf("the repository's modules: %v", err)
	}
	var found []moduleOf
	for _, module := range list {
		mod, err := modules.Read(t.Context(), module.Dir(root))
		if err != nil {
			t.Fatalf("%s: %v", module.Path, err)
		}
		found = append(found, moduleOf{at: module, mod: mod, root: root})
	}
	return found
}

// tracked lists the files Git tracks in the repository, by path from its root. In a tree that is not a Git working tree,
// as a copy of it is not and an exported archive is not, there is no index to read: the test is skipped, and says so.
func tracked(t *testing.T) []string {
	t.Helper()
	root := repository(t)
	if !aWorkingTree(root) {
		t.Skip("the repository is not a Git working tree, so the files Git tracks cannot be read in it")
	}
	cmd := exec.Command("git", "ls-files")
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("git ls-files: %v", err)
	}
	return strings.Fields(string(out))
}

// aWorkingTree says whether root is a Git working tree: Git names it as the top of one. A directory inside another
// repository's working tree is not one, for what Git would list there is the other's files.
func aWorkingTree(root string) bool {
	cmd := exec.Command("git", "-C", root, "rev-parse", "--show-toplevel")
	out, err := cmd.Output()
	if err != nil {
		return false
	}
	top, err := filepath.EvalSymlinks(strings.TrimSpace(string(out)))
	if err != nil {
		return false
	}
	real, err := filepath.EvalSymlinks(root)
	return err == nil && top == real
}

// remote says whether a module requires anything from outside the repository: a requirement that is not replaced by a
// directory of it. Such a module needs a go.sum.
func (m moduleOf) remote() bool {
	local := map[string]bool{}
	for _, replace := range m.mod.Replace {
		if replace.New.Version == "" {
			local[replace.Old.Path] = true
		}
	}
	return slices.ContainsFunc(m.mod.Require, func(r modules.Require) bool { return !local[r.Path] })
}

// TestEveryModuleIsBuiltAlone holds as far as a go.mod file shows it: each says `go 1.27` and names no toolchain; every
// requirement is an exact version; a replace to a directory leads to that module inside the repository; and a module that
// requires anything from outside has a go.sum, which Git tracks. The builds themselves are `go tool each -- go build ./...`
// and `go tool each -- go vet ./...`.
func TestEveryModuleIsBuiltAlone(t *testing.T) {
	for _, module := range modulesOf(t) {
		t.Run(module.at.Path, func(t *testing.T) {
			mod := module.mod
			if mod.Go != "1.27" {
				t.Errorf("go %s; go 1.27 is what every go.mod says", mod.Go)
			}
			if mod.Toolchain != "" {
				t.Errorf("toolchain %s; no go.mod names a toolchain", mod.Toolchain)
			}
			for _, r := range mod.Require {
				if !canonical.MatchString(r.Version) {
					t.Errorf("requires %s at %q, which is not an exact version", r.Path, r.Version)
				}
			}
			for _, replace := range mod.Replace {
				if replace.New.Version != "" {
					if !canonical.MatchString(replace.New.Version) {
						t.Errorf("replaces %s with %s at %q, which is not an exact version", replace.Old.Path, replace.New.Path, replace.New.Version)
					}
					continue
				}
				if !strings.HasPrefix(replace.New.Path, "./") && !strings.HasPrefix(replace.New.Path, "../") {
					t.Errorf("replaces %s with the directory %q, which is not relative to the module", replace.Old.Path, replace.New.Path)
					continue
				}
				dir := filepath.Join(module.root, filepath.FromSlash(module.at.Path), filepath.FromSlash(replace.New.Path))
				if rel, err := filepath.Rel(module.root, dir); err != nil || strings.HasPrefix(rel, "..") {
					t.Errorf("replaces %s with %s, a directory outside the repository", replace.Old.Path, replace.New.Path)
					continue
				}
				local, err := modules.Read(t.Context(), dir)
				if err != nil || local.Module.Path != replace.Old.Path {
					t.Errorf("replaces %s with %s, which is not a module of that path: %v", replace.Old.Path, replace.New.Path, err)
				}
			}
			if module.remote() && !slices.Contains(tracked(t), module.file("go.sum")) {
				t.Errorf("%s requires modules from outside the repository, and Git does not track its go.sum: it must be committed", module.at.Path)
			}
		})
	}
}

// file names a file of the module as Git tracks it: from the repository's root.
func (m moduleOf) file(name string) string {
	if m.at.Path == "." {
		return name
	}
	return m.at.Path + "/" + name
}

// TestNoWorkspaceIsTracked proves the rule beside that one: no go.work is tracked, and .gitignore names it, since a
// workspace would compute one build list for every module and raise the pins.
func TestNoWorkspaceIsTracked(t *testing.T) {
	files := tracked(t)
	for _, name := range []string{"go.work", "go.work.sum"} {
		if slices.Contains(files, name) {
			t.Errorf("%s is tracked", name)
		}
	}
	ignore, err := os.ReadFile(filepath.Join(repository(t), ".gitignore"))
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"go.work", "go.work.sum"} {
		if !slices.Contains(strings.Split(string(ignore), "\n"), name) {
			t.Errorf(".gitignore does not name %s", name)
		}
	}
}
