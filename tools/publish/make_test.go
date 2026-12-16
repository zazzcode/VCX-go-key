// key-only: tools/publish/make_test.go

package main

import (
	"context"
	"errors"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestMakeRemovesEachThingAndKeepsTheRestByteIdentical(t *testing.T) {
	files := fixtureFiles()
	files["catalog/catalog.json"] = catalogJSON(t)
	root, sha := aKey(t, files)
	out := filepath.Join(t.TempDir(), "published")
	sum, err := Make(context.Background(), MakeOptions{Run: nothing.run, RepoDir: root, Commit: sha, OutDir: out})
	if err != nil {
		t.Fatalf("Make: %v", err)
	}

	for _, rel := range []string{"application", ".zazz", ".agents", ".zcode", "catalog", "tests/expected-audit.json", scenarioCollection,
		"docs/vulnerabilities", "tools/x", "pkg/example/answer_test.go", "docs/notes.md"} {
		absent(t, out, rel)
	}
	for _, rel := range []string{"pkg/example/plain.go", functionalCollection, "svc/go.mod", "svc/main.go", ".gitignore"} {
		if got := readOut(t, out, rel); got != files[rel] {
			t.Errorf("%s is not byte-identical to the key's:\n%s", rel, got)
		}
	}
	if got := readOut(t, out, "pkg/example/example.go"); got != exampleGoStripped {
		t.Errorf("the Go file that held one of each thing is\n%s\nand was expected as\n%s", got, exampleGoStripped)
	}
	for _, rel := range ApplicationFiles {
		if got, want := readOut(t, out, rel), files["application/"+rel]; rel != "README.md" && got != want {
			t.Errorf("%s is %q; the application's own file is %q", rel, got, want)
		}
	}
	readme := readOut(t, out, "README.md")
	want := strings.Replace(files["application/README.md"], ReadmeWeaknessesMarker,
		"- Authentication, CWE-807: 1 scenario\n- SQL injection, CWE-89: 3 scenarios", 1)
	if readme != want {
		t.Errorf("the README is\n%s\nand was expected as\n%s", readme, want)
	}
	if got := readOut(t, out, "go.mod"); strings.Contains(got, "tools/x") || !strings.Contains(got, "module example.com/key") {
		t.Errorf("the published root go.mod is\n%s", got)
	}

	wantCounts := map[string]int{"application": 6, "replaced-by-application": 3, "key-only": 3}
	for rule, n := range wantCounts {
		if sum.DroppedByRule[rule] != n {
			t.Errorf("dropped by %s: %d; %d was expected", rule, sum.DroppedByRule[rule], n)
		}
	}
	if sum.CopiedFiles != 12 || sum.DroppedKeyOnly != 3 || sum.ReplacedAppFiles != 6 || sum.ActiveWeaknesses != 4 ||
		sum.DroppedSwitchLines != 2 || sum.DroppedLintIgnores != 1 || sum.StrippedSinkMarkers != 2 ||
		!slices.Equal(sum.DroppedRootTools, []string{"example.com/key/tools/x"}) || !strings.HasPrefix(sum.Commit, sha) {
		t.Errorf("the summary is %+v", sum)
	}
	key, err := ReadKey(context.Background(), root)
	if err != nil {
		t.Fatalf("ReadKey: %v", err)
	}
	if found, err := Check(context.Background(), out, key); err != nil || len(found) != 0 {
		t.Errorf("the check on the published tree, with the fixture key: %v, %v", found, err)
	}
}

func TestMakeWithNoCatalogueSaysSoInTheReadme(t *testing.T) {
	root, sha := aKey(t, fixtureFiles())
	out := filepath.Join(t.TempDir(), "published")
	sum, err := Make(context.Background(), MakeOptions{Run: nothing.run, RepoDir: root, Commit: sha, OutDir: out})
	if err != nil {
		t.Fatalf("Make: %v", err)
	}
	if readme := readOut(t, out, "README.md"); !strings.Contains(readme, emptyWeaknessesText) || strings.Contains(readme, ReadmeWeaknessesMarker) {
		t.Errorf("the README of a tree with no catalogue is\n%s", readme)
	}
	if sum.ActiveWeaknesses != 0 {
		t.Errorf("with no catalogue, %d active weaknesses were counted", sum.ActiveWeaknesses)
	}
}

func TestMakeIsRepeatable(t *testing.T) {
	files := fixtureFiles()
	files["catalog/catalog.json"] = catalogJSON(t)
	root, sha := aKey(t, files)
	base := t.TempDir()
	var trees [][]string
	for _, name := range []string{"one", "two"} {
		out := filepath.Join(base, name)
		if _, err := Make(context.Background(), MakeOptions{Run: nothing.run, RepoDir: root, Commit: sha, OutDir: out}); err != nil {
			t.Fatalf("Make %s: %v", name, err)
		}
		trees = append(trees, manifest(t, out))
	}
	if len(trees[0]) == 0 || !slices.Equal(trees[0], trees[1]) {
		t.Errorf("two publications of one commit differ: %d and %d files", len(trees[0]), len(trees[1]))
	}
}

func TestMakeRefusesAndWritesNothing(t *testing.T) {
	// A kept file that imports a module the key's root go.mod replaces but does not require: tidy would add the require.
	needsRequire := map[string]string{
		"go.mod":              "module example.com/key\n\ngo 1.27\n\nreplace example.com/lib => ./lib\n",
		"lib/go.mod":          "module example.com/lib\n\ngo 1.27\n",
		"lib/lib.go":          "package lib\n\n// N is the lab's harmless marker.\nconst N = 42\n",
		"pkg/example/uses.go": "package example\n\nimport \"example.com/lib\"\n\n// N is what the library names.\nvar N = lib.N\n",
	}
	// nothingInTheRepository is read after each refusal to write inside the repository: nothing was made there.
	nothingInTheRepository := func(t *testing.T, root, out string) {
		t.Helper()
		if status := git(t, root, "status", "--porcelain", "--ignored"); status != "" {
			t.Errorf("the repository holds what was made in it:\n%s", status)
		}
		if _, err := os.Lstat(out); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("%s is there after the refusal (error %v); nothing was to be written", out, err)
		}
	}
	cases := []struct {
		name, errText string
		edit          func(files map[string]string) string   // before the commit; answers the commit to ask for, "" for HEAD
		dirty         func(t *testing.T, root string)        // after the commit
		prepare       func(t *testing.T, root, out string)   // before make
		out           func(t *testing.T, root string) string // where the output directory is; the default when nil
		left          func(t *testing.T, root, out string)   // what else is read after the refusal
		kept          []string                               // what may stand in the output directory afterwards
		names         []string                               // the tracked files the refusal is to name, each by its path
	}{
		{"a marker that names another path", "pkg/example/answer_test.go:1: key-only marker names",
			func(files map[string]string) string {
				files["pkg/example/answer_test.go"] = "// key-only: pkg/example/other_test.go\n\npackage example\n"
				return ""
			}, nil, nil, nil, nil, nil, nil},
		{"a change to a tracked file after the commit", "uncommitted changes", nil,
			func(t *testing.T, root string) {
				if err := os.WriteFile(filepath.Join(root, "README.md"), []byte("# changed after the commit\n"), 0o644); err != nil {
					t.Fatal(err)
				}
			}, nil, nil, nil, nil, []string{"README.md"}},
		// Each changed file is named, and not the first alone: git lists README.md before pkg/example/plain.go.
		{"a change to two tracked files after the commit", "uncommitted changes", nil,
			func(t *testing.T, root string) {
				for rel, text := range map[string]string{"README.md": "# changed after the commit\n", "pkg/example/plain.go": "package example\n\n// Changed after the commit.\n"} {
					if err := os.WriteFile(filepath.Join(root, filepath.FromSlash(rel)), []byte(text), 0o644); err != nil {
						t.Fatal(err)
					}
				}
			}, nil, nil, nil, nil, []string{"README.md", "pkg/example/plain.go"}},
		{"a commit that is not there", "resolve commit",
			func(map[string]string) string { return strings.Repeat("0", 40) }, nil, nil, nil, nil, nil, nil},
		{"an output directory that is not empty", "is not empty", nil, nil,
			func(t *testing.T, _, out string) {
				if err := os.MkdirAll(out, 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(out, "keep.txt"), []byte("kept\n"), 0o644); err != nil {
					t.Fatal(err)
				}
			}, nil, nil, []string{"keep.txt"}, nil},
		{"a require line the published root would gain", "added require example.com/lib",
			func(files map[string]string) string {
				maps.Copy(files, needsRequire)
				return ""
			}, nil, nil, nil, nil, nil, nil},
		{"an output directory inside the repository", "inside the repository", nil, nil, nil,
			func(_ *testing.T, root string) string { return filepath.Join(root, "published") }, nothingInTheRepository, nil, nil},
		{"an output directory under a folder of the repository that is not there yet", "inside the repository", nil, nil, nil,
			func(_ *testing.T, root string) string { return filepath.Join(root, "made", "later", "published") }, nothingInTheRepository, nil, nil},
		{"an output directory behind a symbolic link to the repository", "inside the repository", nil, nil,
			func(t *testing.T, root, out string) {
				if err := os.Symlink(root, filepath.Dir(out)); err != nil {
					t.Fatal(err)
				}
			},
			func(t *testing.T, _ string) string {
				return filepath.Join(t.TempDir(), "to-the-repository", "published")
			},
			nothingInTheRepository, nil, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			files := fixtureFiles()
			files["catalog/catalog.json"] = catalogJSON(t)
			base := t.TempDir()
			commit := ""
			if c.edit != nil {
				commit = c.edit(files)
			}
			root, sha := aKey(t, files)
			if commit != "" {
				sha = commit
			}
			out := filepath.Join(base, "published")
			if c.out != nil {
				out = c.out(t, root)
			}
			if c.prepare != nil {
				c.prepare(t, root, out)
			}
			if c.dirty != nil {
				c.dirty(t, root)
			}
			_, err := Make(context.Background(), MakeOptions{Run: nothing.run, RepoDir: root, Commit: sha, OutDir: out})
			if err == nil || !strings.Contains(err.Error(), c.errText) {
				t.Fatalf("Make answered %v; a refusal naming %q was expected", err, c.errText)
			}
			for _, path := range c.names {
				if !strings.Contains(err.Error(), path) {
					t.Errorf("the refusal names no file: %q is not in it; it answered %q", path, err)
				}
			}
			if c.left != nil {
				c.left(t, root, out)
			}
			entries, err := os.ReadDir(out)
			if errors.Is(err, os.ErrNotExist) {
				if len(c.kept) != 0 {
					t.Errorf("the output directory is gone; %v were to stand", c.kept)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			var names []string
			for _, e := range entries {
				names = append(names, e.Name())
			}
			if !slices.Equal(names, c.kept) {
				t.Errorf("the output directory holds %v; %v were to stand", names, c.kept)
			}
		})
	}
}

// TestTheMakeCommandExitsZeroOrOneOrTwo: the entry of the make command exits 0 for a publication, 1 for a refusal and
// 2 for a command line that is not one. The commands of the staged tree are asked of a runner the test gives, never of
// the real one: no unit test runs a real suite (001 AC25). The fake keeps what it was asked, so the test sees that the
// entry asked it for every step and did not run the suites another way.
func TestTheMakeCommandExitsZeroOrOneOrTwo(t *testing.T) {
	files := fixtureFiles()
	root, sha := aKey(t, files)
	base := t.TempDir()
	f := &fake{}
	restore := makeRunner
	makeRunner = f.run
	t.Cleanup(func() { makeRunner = restore })
	var out, errOut strings.Builder
	if code := run(context.Background(), []string{"make", "-repo", root, "-commit", sha, "-out", filepath.Join(base, "x")}, &out, &errOut); code != 0 ||
		!strings.Contains(out.String(), "published commit "+sha) {
		t.Errorf("a publication: exit %d, %q %q; 0 and the commit were expected", code, out.String(), errOut.String())
	}
	if want := askedFor("", "stage", "svc"); !slices.Equal(f.calls, want) {
		t.Errorf("the entry asked the runner it was given:\n%s\nand was to ask:\n%s", strings.Join(f.calls, "\n"), strings.Join(want, "\n"))
	}
	out.Reset()
	errOut.Reset()
	if code := run(context.Background(), []string{"make", "-repo", root, "-commit", sha, "-out", filepath.Join(base, "x")}, &out, &errOut); code != 1 ||
		!strings.Contains(errOut.String(), "is not empty") {
		t.Errorf("a second publication into the directory that holds the first: exit %d, %q; 1 and the refusal were expected", code, errOut.String())
	}
	out.Reset()
	errOut.Reset()
	if code := run(context.Background(), []string{"make", "-out", filepath.Join(base, "z")}, &out, &errOut); code != 2 {
		t.Errorf("make without -commit: exit %d; 2 was expected", code)
	}
}
