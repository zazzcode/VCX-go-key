// key-only: tools/publish/switch_test.go

package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestTheMakeDropsASwitchLineWhole: a switch line is live code whose line comment is exactly //switch (001a D-3). The make
// drops the line whole, as step 4 says (001a D-7), and nothing else of the file: what it writes is the key's file with that
// line gone. How many the fixture holds in all is read by the test of the fixture.
func TestTheMakeDropsASwitchLineWhole(t *testing.T) {
	files := fixtureFiles()
	files["svc/main.go"] = startHeld
	root, sha := aKey(t, files)
	out := filepath.Join(t.TempDir(), "published")
	if _, err := Make(context.Background(), MakeOptions{Run: nothing.run, RepoDir: root, Commit: sha, OutDir: out}); err != nil {
		t.Fatalf("Make: %v", err)
	}
	if got := readOut(t, out, "svc/main.go"); got != startMade {
		t.Errorf("the make wrote\n%s\nand was to write the file with its switch line gone:\n%s", got, startMade)
	}
}

// TestTheCheckRefusesASwitchLineThatSurvived: a published tree whose file still holds a switch line is refused by the check
// and by its command, which exits 1 naming the file and the line (001a AC6; D-7, rule 3).
func TestTheCheckRefusesASwitchLineThatSurvived(t *testing.T) {
	const goFile = "pkg/example/example.go"
	tree := with(map[string]string{goFile: goHead + "func Answer() int {\n\tx := 43 //switch\n\treturn x\n}\n"})
	if found := checkTree(t, tree); len(found) != 1 || found[0].Rule != "switch-line" || found[0].File != goFile || found[0].Line != 5 {
		t.Fatalf("the findings are %v; one of rule switch-line, naming %s:5, was expected", found, goFile)
	}
	key, _ := aKey(t, fixtureFiles())
	var out, errOut bytes.Buffer
	if code := run(context.Background(), []string{"check", "-repo", key, writeTree(t, tree)}, &out, &errOut); code != 1 ||
		!strings.Contains(errOut.String(), goFile+":5: [switch-line]") {
		t.Errorf("a tree that holds a switch line: exit %d, %q; 1 and the file and the line were expected", code, errOut.String())
	}
}

// TestTheMakeRefusesAPublishedFileThatImportsAPackageOnlyTheKeyHas: once the file that exists only for the key is gone, a
// published file that imports its package does not build, and the make refuses at its build step, naming the file: the
// compiler is the proof that nothing of a safe path survives in VCX-go (001a D-7). The commands of the staged tree are run
// for real here, as a publication runs them; the build is the third, and the one that fails, so no suite is reached.
func TestTheMakeRefusesAPublishedFileThatImportsAPackageOnlyTheKeyHas(t *testing.T) {
	files := fixtureFiles()
	for rel, text := range map[string]string{
		"lib/go.mod":          "module example.com/lib\n\ngo 1.27\n",
		"lib/labmode/mode.go": "// key-only: lib/labmode/mode.go\n\npackage labmode\n\n// Var is read by the file that imports the package.\nconst Var = \"x\"\n",
		"lib/paths/paths.go":  "package paths\n\n// With answers what it is given.\nfunc With(options int) int { return options }\n",
		"svc/go.mod":          "module example.com/svc\n\ngo 1.27\n\nrequire example.com/lib v0.0.0\n\nreplace example.com/lib => ../lib\n",
		"svc/cmd/svc/main.go": "package main\n\nimport (\n\t\"example.com/lib/labmode\"\n\t\"example.com/lib/paths\"\n)\n\nfunc run() error {\n\toptions := 1\n\toptions = paths.With(options) //switch\n\t_ = labmode.Var\n\treturn nil\n}\n",
	} {
		files[rel] = text
	}
	root, sha := aKey(t, files)
	out := filepath.Join(t.TempDir(), "published")
	_, err := Make(context.Background(), MakeOptions{RepoDir: root, Commit: sha, OutDir: out})
	if err == nil || !strings.Contains(err.Error(), "build in svc: go build ./... failed") || !strings.Contains(err.Error(), "cmd/svc/main.go") {
		t.Fatalf("Make answered %v; a refusal at the build of svc, naming cmd/svc/main.go, was expected", err)
	}
	if entries, readErr := os.ReadDir(out); !os.IsNotExist(readErr) {
		t.Errorf("%s is there after the refusal (%v, %d entries); nothing was to be written", out, readErr, len(entries))
	}
}
