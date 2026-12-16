package modules

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// tree writes files into a fresh directory under t's.
func tree(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, content := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o777); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o666); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestFindListsTheRootFirstThenTheOthersByPath(t *testing.T) {
	// Five modules in a tree: the root, two shared libraries, proto and a service; a module's directories hold no
	// module of their own, and a directory whose name starts with a dot is not entered.
	dir := tree(t, map[string]string{
		"go.mod":            "module example.invalid/root\n\ngo 1.27\n",
		"zeta/go.mod":       "module example.invalid/zeta\n\ngo 1.27\n",
		"proto/go.mod":      "module example.invalid/proto\n\ngo 1.27\n",
		"proto/b/go.mod":    "module example.invalid/nested\n\ngo 1.27\n", // inside a module: not entered
		"internal/b/go.mod": "module example.invalid/b\n\ngo 1.27\n",
		"internal/a/go.mod": "module example.invalid/a\n\ngo 1.27\n",
		"internal/a/x.go":   "package a\n",
		".hidden/go.mod":    "module example.invalid/hidden\n\ngo 1.27\n",
		"docs/readme.md":    "not a module\n",
	})
	list, err := Find(t.Context(), dir)
	if err != nil {
		t.Fatalf("Find: %v", err)
	}
	var paths []string
	for _, module := range list {
		paths = append(paths, module.Path)
	}
	if want := []string{".", "internal/a", "internal/b", "proto", "zeta"}; !slices.Equal(paths, want) {
		t.Errorf("Find lists %v; %v was expected", paths, want)
	}
	for _, module := range list {
		if module.Module != "example.invalid/"+module.Name() {
			t.Errorf("%s reads its module path as %q", module.Path, module.Module)
		}
	}
}

func TestReadRefusesADirectoryWithoutAGoMod(t *testing.T) {
	if _, err := Read(t.Context(), t.TempDir()); err == nil {
		t.Errorf("Read answered a module for a directory with no go.mod")
	}
	if _, err := Find(t.Context(), t.TempDir()); err == nil {
		t.Errorf("Find answered modules for a directory with no go.mod")
	}
}

func TestACallWhoseContextHasEndedIsRefused(t *testing.T) {
	// The context comes first in Find and Read: a call whose context has ended answers that error, before the walk
	// starts and before the go command runs. It is the context's error itself, so that a caller can tell it from a fault.
	// The tree given to Find holds no go.mod, so that nothing Read answers can stand in for the walk's own answer.
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := Find(ctx, tree(t, map[string]string{"docs/readme.md": "not a module\n"})); !errors.Is(err, context.Canceled) {
		t.Errorf("Find with a context that has ended: %v; context.Canceled was expected in it", err)
	}
	dir := tree(t, map[string]string{"go.mod": "module example.invalid/a\n\ngo 1.27\n"})
	if _, err := Read(ctx, dir); !errors.Is(err, context.Canceled) {
		t.Errorf("Read with a context that has ended: %v; context.Canceled was expected in it", err)
	}
}

func TestReadSaysWhatTheGoCommandSaysOfABrokenGoMod(t *testing.T) {
	// A go.mod the go command cannot parse is refused with the command's own line, which names the fault.
	dir := tree(t, map[string]string{"go.mod": "module example.invalid/a\n\ngo 1.27\n\nrequire github.com/example/one v2\n"})
	_, err := Read(t.Context(), dir)
	if err == nil || !strings.Contains(err.Error(), `version "v2.0.0" invalid: should be v0 or v1, not v2`) {
		t.Errorf("Read of a broken go.mod: %v; the go command's line was expected in it", err)
	}
}

func TestModuleKnowsTheServices(t *testing.T) {
	cases := map[string]bool{
		Root:                       false,
		Root + "/accounts":         true,
		Root + "/gateway":          true,
		Root + "/internal/labtest": false,
		Root + "/proto":            false,
	}
	for path, service := range cases {
		if module := (Module{Module: path}); module.IsService() != service {
			t.Errorf("%s: IsService is %t", path, module.IsService())
		}
	}
}

// git runs a command of git in a directory of the test's own.
func git(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v: %s", args, err, out)
	}
}

// TestRootDirectoryIsTheTopmostModuleAboveTheWorkingDirectory: from a module under the root's tree, the root; from a
// tree that has none above it, an error naming where it looked; a context that has ended, its error.
func TestRootDirectoryIsTheTopmostModuleAboveTheWorkingDirectory(t *testing.T) {
	root := tree(t, map[string]string{"go.mod": "module example.org/root\n\ngo 1.27\n", "svc/go.mod": "module example.org/svc\n\ngo 1.27\n"})
	t.Chdir(filepath.Join(root, "svc"))
	if got, err := RootDirectory(t.Context()); err != nil || got != root {
		t.Errorf("from a module under the root: %q, %v; %q was expected", got, err, root)
	}
	t.Chdir(t.TempDir())
	if _, err := RootDirectory(t.Context()); err == nil || !strings.HasPrefix(err.Error(), "modules: no go.mod found above ") {
		t.Errorf("from a tree with no go.mod above it: %v; an error naming where it looked was expected", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := RootDirectory(ctx); !errors.Is(err, context.Canceled) {
		t.Errorf("a context that has ended: %v; context.Canceled was expected in it", err)
	}
}

// TestTrackedListsWhatGitTracksInOrder: the files of the index by their paths and sorted; a directory that is no
// repository is named; a context that has ended, its error.
func TestTrackedListsWhatGitTracksInOrder(t *testing.T) {
	dir := tree(t, map[string]string{"b.go": "package b\n", "a/c.md": "# c\n"})
	git(t, dir, "init", "-q")
	git(t, dir, "add", "-A")
	if files, err := Tracked(t.Context(), dir); err != nil || strings.Join(files, " ") != "a/c.md b.go" {
		t.Fatalf("what git tracks: %q, %v; [a/c.md b.go] was expected", files, err)
	}
	if _, err := Tracked(t.Context(), t.TempDir()); err == nil || !strings.Contains(err.Error(), "git ls-files: ") {
		t.Errorf("a directory that is no repository: %v; an error naming git ls-files was expected", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := Tracked(ctx, dir); !errors.Is(err, context.Canceled) {
		t.Errorf("a context that has ended: %v; context.Canceled was expected in it", err)
	}
}

// TestWorkingTreeSaysWhetherADirectoryIsTheTopOfOne: the top of a working tree; a folder inside it; a folder that is no
// repository's; and a context that has ended, which answers false.
func TestWorkingTreeSaysWhetherADirectoryIsTheTopOfOne(t *testing.T) {
	top := tree(t, map[string]string{"inner/x.md": "x\n"})
	git(t, top, "init", "-q")
	for name, c := range map[string]struct {
		root string
		yes  bool
	}{
		"the top of a working tree":        {top, true},
		"a folder inside one":              {filepath.Join(top, "inner"), false},
		"a folder that is no repository's": {t.TempDir(), false},
	} {
		if got := WorkingTree(t.Context(), c.root); got != c.yes {
			t.Errorf("%s: %v; %v was expected", name, got, c.yes)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if WorkingTree(ctx, top) {
		t.Errorf("a context that has ended answered true")
	}
}
