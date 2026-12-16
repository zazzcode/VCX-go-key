// key-only: tools/publish/fixture_test.go

package main

import (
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
// a sink marker, a switch line, and a whole-line marker.
const exampleGo = `package example

import "fmt"

// Answer is the lab's harmless marker.
func Answer() int {
	//lint:ignore SA4009 the answer is placed in the query
	x := fmt.Sprintf("%d", 42) // SQL-001 / CWE-89: the filter is placed in the query
	x = "42" //switch
	_ = x
	// SQL-002 / CWE-89: a whole line
	return 42
}
`

// exampleGoStripped is exampleGo as the publication writes it: each of the three gone, and the file formatted.
const exampleGoStripped = `package example

import "fmt"

// Answer is the lab's harmless marker.
func Answer() int {
	x := fmt.Sprintf("%d", 42)
	_ = x
	return 42
}
`

// startHeld is a start of the lab as the key holds it: its assembled value is made, the switch line follows it, and what
// is built from the value comes after. startMade is the same file as the publication writes it, the line gone whole.
const (
	startHeld = "package main\n\nfunc main() {}\n\nfunc run() error {\n\toptions := 1\n\toptions = withPaths(options) //switch\n\t_ = options\n\treturn nil\n}\n"
	startMade = "package main\n\nfunc main() {}\n\nfunc run() error {\n\toptions := 1\n\t_ = options\n\treturn nil\n}\n"
)

const (
	functionalCollection = "postman/accounts/VCX-go.accounts.postman_collection.json"
	scenarioCollection   = "postman/accounts/VCX-go.accounts.scenarios.postman_collection.json"
)

// fixtureFiles is the shape of the key with one of each thing (000a §7), in its first, small form: what the publication
// drops by path, what it drops by marker, what it strips from a kept Go file, the honest files that must come through
// byte-identical, the key's root files the application's own replace, and the six files of application/. It holds no
// catalogue: a test adds one where it wants a list rendered.
func fixtureFiles() map[string]string {
	files := map[string]string{
		"go.mod":                         "module example.com/key\n\ngo 1.27\n\ntool example.com/key/tools/x\n",
		".gitignore":                     ".zazz/ephemeral/\n",
		"README.md":                      "# The key\n",
		"AGENTS.md":                      "# The key's agent instructions\n",
		"LICENSE":                        "MIT License\n",
		"pkg/example/example.go":         exampleGo,
		"pkg/example/plain.go":           "package example\n\n// Plain is a Go file with nothing to remove.\nfunc Plain() {}\n",
		"pkg/example/answer_test.go":     "// key-only: pkg/example/answer_test.go\n\npackage example\n",
		"docs/notes.md":                  "<!-- key-only: docs/notes.md -->\n# a note of the key's\n",
		"tests/expected-audit.json":      "{}\n",
		functionalCollection:             `{"functional": true}` + "\n",
		scenarioCollection:               `{"scenarios": true}` + "\n",
		"docs/vulnerabilities/sql/x.md":  "<!-- key-only: docs/vulnerabilities/sql/x.md -->\n",
		"docs/vulnerabilities/sql/x.png": "not really an image\n",
		".zazz/project/plan.md":          "the plan\n",
		".agents/skills/x/SKILL.md":      "---\nname: x\n---\n",
		".zcode/agents/x.md":             "an agent definition\n",
		".github/workflows/ci.yml":       "name: the key's own workflow\n",
		"svc/go.mod":                     "module example.com/svc\n\ngo 1.27\n",
		"svc/main.go":                    "package main\n\nfunc main() {}\n",
		// The four starts, each holding its one switch line, as the key's do: the publication drops the line whole (001a D-7).
		"accounts/cmd/accounts/main.go":           startHeld,
		"gateway/cmd/gateway/main.go":             startHeld,
		"notifications/cmd/notifications/main.go": startHeld,
		"trading/cmd/trading/main.go":             startHeld,
		"tools/x/main.go":                         "// key-only: tools/x/main.go\n\npackage main\n\nfunc main() {}\n",
		"application/README.md":                   "# VCX-go\n\n## Weaknesses demonstrated\n\n" + ReadmeWeaknessesMarker + "\n",
		"application/AGENTS.md":                   "# The agent instructions of VCX-go\n",
		"application/SECURITY.md":                 "# Security policy of VCX-go\n",
		"application/LICENSE":                     "MIT License, as the application's own file holds it\n",
		"application/.github/workflows/ci.yml":    "name: the workflow of VCX-go\n",
		"application/docs/setup-and-testing.md":   "# Setup and testing of VCX-go\n",
		// What the check's last three rules read in the key, with two test files beside the sinks that it passes.
		"pkg/example/query.go":       queryGo,
		"pkg/example/lookup.go":      lookupGo,
		"pkg/example/mixed_test.go":  mixedTest,
		"pkg/example/honest_test.go": honest,
		"svc/internal/api/who.go":    whoGo,
	}
	maps.Copy(files, keyPages())
	return files
}

func catalogJSON(t *testing.T) string {
	t.Helper()
	data, err := json.Marshal(aCatalogue())
	if err != nil {
		t.Fatal(err)
	}
	return string(data) + "\n"
}

// aKey is the fixture as a repository with one commit, and that commit's hash. Automatic maintenance is off in the
// repository: a commit would otherwise start it in the background, and it would still be writing under .git/objects
// when the test's temporary folder is removed, which then fails its cleanup.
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
	git(t, root, "config", "maintenance.auto", "false")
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
