// key-only: tools/publish/make_test.go

package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// exampleGo is a kept Go file with one of each thing the publication strips from a Go file: a silenced-linter line over
// a sink marker, a switch line that names a scenario, a switch line whose statement is empty, and a whole-line marker.
const exampleGo = `package example

import "fmt"

// Answer is the lab's harmless marker.
func Answer() int {
	//lint:ignore SA4009 the answer is placed in the query
	x := fmt.Sprintf("%d", 42) // SQL-001 / CWE-89: the filter is placed in the query
	//switch SQL-001: x = "42"
	_ = x
	//switch:
	// SQL-002 / CWE-89: a whole line
	return 42
}
`

// exampleGoStripped is exampleGo as the publication writes it: each of the four gone, and the file formatted.
const exampleGoStripped = `package example

import "fmt"

// Answer is the lab's harmless marker.
func Answer() int {
	x := fmt.Sprintf("%d", 42)
	_ = x
	return 42
}
`

const (
	functionalCollection = "postman/accounts/VCX-go.accounts.postman_collection.json"
	scenarioCollection   = "postman/accounts/VCX-go.accounts.scenarios.postman_collection.json"
)

// fixtureFiles is the shape of the key with one of each thing (000a §7), in its first, small form: what the publication
// drops by path, what it drops by marker, what it strips from a kept Go file, the honest files that must come through
// byte-identical, the key's root files the application's own replace, and the six files of application/. It holds no
// catalogue: a test adds one where it wants a list rendered.
func fixtureFiles() map[string]string {
	return map[string]string{
		"go.mod":                                "module example.com/key\n\ngo 1.27\n\ntool example.com/key/tools/x\n",
		".gitignore":                            ".zazz/ephemeral/\n",
		"README.md":                             "# The key\n",
		"AGENTS.md":                             "# The key's agent instructions\n",
		"LICENSE":                               "MIT License\n",
		"pkg/example/example.go":                exampleGo,
		"pkg/example/plain.go":                  "package example\n\n// Plain is a Go file with nothing to remove.\nfunc Plain() {}\n",
		"pkg/example/answer_test.go":            "// key-only: pkg/example/answer_test.go\n\npackage example\n",
		"docs/notes.md":                         "<!-- key-only: docs/notes.md -->\n# a note of the key's\n",
		"tests/expected-audit.json":             "{}\n",
		functionalCollection:                    `{"functional": true}` + "\n",
		scenarioCollection:                      `{"scenarios": true}` + "\n",
		"docs/vulnerabilities/sql/x.md":         "<!-- key-only: docs/vulnerabilities/sql/x.md -->\n",
		"docs/vulnerabilities/sql/x.png":        "not really an image\n",
		".zazz/project/plan.md":                 "the plan\n",
		".agents/skills/x/SKILL.md":             "---\nname: x\n---\n",
		".zcode/agents/x.md":                    "an agent definition\n",
		".github/workflows/ci.yml":              "name: the key's own workflow\n",
		"svc/go.mod":                            "module example.com/svc\n\ngo 1.27\n",
		"svc/main.go":                           "package main\n\nfunc main() {}\n",
		"tools/x/main.go":                       "// key-only: tools/x/main.go\n\npackage main\n\nfunc main() {}\n",
		"application/README.md":                 "# VCX-go\n\n## Weaknesses demonstrated\n\n" + ReadmeWeaknessesMarker + "\n",
		"application/AGENTS.md":                 "# The agent instructions of VCX-go\n",
		"application/SECURITY.md":               "# Security policy of VCX-go\n",
		"application/LICENSE":                   "MIT License, as the application's own file holds it\n",
		"application/.github/workflows/ci.yml":  "name: the workflow of VCX-go\n",
		"application/docs/setup-and-testing.md": "# Setup and testing of VCX-go\n",
	}
}

func catalogJSON(t *testing.T) string {
	t.Helper()
	data, err := json.Marshal(twoClasses)
	if err != nil {
		t.Fatal(err)
	}
	return string(data) + "\n"
}

// aKey is the fixture as a repository with one commit, and that commit's hash.
func aKey(t *testing.T, files map[string]string) (root, sha string) {
	t.Helper()
	root = t.TempDir()
	for rel, text := range files {
		p := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	git(t, root, "-c", "init.defaultBranch=main", "init", "-q")
	git(t, root, "add", "-A")
	git(t, root, "-c", "user.name=a test", "-c", "user.email=a-test@example.invalid", "-c", "commit.gpgsign=false", "commit", "-q", "-m", "the fixture")
	return root, git(t, root, "rev-parse", "HEAD")
}

func git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %s: %v: %s", strings.Join(args, " "), err, out)
	}
	return strings.TrimSpace(string(out))
}

func readOut(t *testing.T, out, rel string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(out, filepath.FromSlash(rel)))
	if err != nil {
		t.Fatalf("%s in the published tree: %v", rel, err)
	}
	return string(data)
}

func absent(t *testing.T, out, rel string) {
	t.Helper()
	if _, err := os.Lstat(filepath.Join(out, filepath.FromSlash(rel))); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("%s is in the published tree (error %v); it was to be gone", rel, err)
	}
}

// manifest lists a tree's files with their digests and modes, sorted: two trees with one manifest are byte-identical.
func manifest(t *testing.T, root string) []string {
	t.Helper()
	var lines []string
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, p)
		sum := sha256.Sum256(data)
		lines = append(lines, fmt.Sprintf("%s %s %o", filepath.ToSlash(rel), hex.EncodeToString(sum[:]), info.Mode().Perm()))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(lines)
	return lines
}

func TestMakeRemovesEachThingAndKeepsTheRestByteIdentical(t *testing.T) {
	files := fixtureFiles()
	files["catalog/catalog.json"] = catalogJSON(t)
	root, sha := aKey(t, files)
	out := filepath.Join(t.TempDir(), "published")
	sum, err := Make(context.Background(), MakeOptions{RepoDir: root, Commit: sha, OutDir: out})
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
	if sum.CopiedFiles != 7 || sum.DroppedKeyOnly != 3 || sum.ReplacedAppFiles != 6 || sum.ActiveWeaknesses != 4 ||
		sum.DroppedSwitchLines != 2 || sum.DroppedLintIgnores != 1 || sum.StrippedSinkMarkers != 2 ||
		!slices.Equal(sum.DroppedRootTools, []string{"example.com/key/tools/x"}) || !strings.HasPrefix(sum.Commit, sha) {
		t.Errorf("the summary is %+v", sum)
	}
	if found, err := Check(context.Background(), out); err != nil || len(found) != 0 {
		t.Errorf("the check on the published tree: %v, %v", found, err)
	}
}

func TestMakeWithNoCatalogueSaysSoInTheReadme(t *testing.T) {
	root, sha := aKey(t, fixtureFiles())
	out := filepath.Join(t.TempDir(), "published")
	sum, err := Make(context.Background(), MakeOptions{RepoDir: root, Commit: sha, OutDir: out})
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
		if _, err := Make(context.Background(), MakeOptions{RepoDir: root, Commit: sha, OutDir: out}); err != nil {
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
	cases := []struct {
		name, errText string
		edit          func(files map[string]string) string // before the commit; answers the commit to ask for, "" for HEAD
		dirty         func(t *testing.T, root string)      // after the commit
		prepare       func(t *testing.T, out string)       // before make
		kept          []string                             // what may stand in the output directory afterwards
	}{
		{"a marker that names another path", "pkg/example/answer_test.go:1: key-only marker names",
			func(files map[string]string) string {
				files["pkg/example/answer_test.go"] = "// key-only: pkg/example/other_test.go\n\npackage example\n"
				return ""
			}, nil, nil, nil},
		{"a change to a tracked file after the commit", "uncommitted changes", nil,
			func(t *testing.T, root string) {
				if err := os.WriteFile(filepath.Join(root, "README.md"), []byte("# changed after the commit\n"), 0o644); err != nil {
					t.Fatal(err)
				}
			}, nil, nil},
		{"a commit that is not there", "resolve commit",
			func(map[string]string) string { return strings.Repeat("0", 40) }, nil, nil, nil},
		{"an output directory that is not empty", "is not empty", nil, nil,
			func(t *testing.T, out string) {
				if err := os.MkdirAll(out, 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(out, "keep.txt"), []byte("kept\n"), 0o644); err != nil {
					t.Fatal(err)
				}
			}, []string{"keep.txt"}},
		{"a require line the published root would gain", "added require example.com/lib",
			func(files map[string]string) string {
				maps.Copy(files, needsRequire)
				return ""
			}, nil, nil, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			files := fixtureFiles()
			files["catalog/catalog.json"] = catalogJSON(t)
			base := t.TempDir()
			out := filepath.Join(base, "published")
			if c.prepare != nil {
				c.prepare(t, out)
			}
			commit := ""
			if c.edit != nil {
				commit = c.edit(files)
			}
			root, sha := aKey(t, files)
			if commit != "" {
				sha = commit
			}
			if c.dirty != nil {
				c.dirty(t, root)
			}
			if _, err := Make(context.Background(), MakeOptions{RepoDir: root, Commit: sha, OutDir: out}); err == nil || !strings.Contains(err.Error(), c.errText) {
				t.Fatalf("Make answered %v; a refusal naming %q was expected", err, c.errText)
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

func TestTheMakeCommandExitsZeroOrOneOrTwo(t *testing.T) {
	files := fixtureFiles()
	root, sha := aKey(t, files)
	base := t.TempDir()
	var out, errOut strings.Builder
	if code := run(context.Background(), []string{"make", "-repo", root, "-commit", sha, "-out", filepath.Join(base, "x")}, &out, &errOut); code != 0 ||
		!strings.Contains(out.String(), "published commit "+sha) {
		t.Errorf("a publication: exit %d, %q %q; 0 and the commit were expected", code, out.String(), errOut.String())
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
