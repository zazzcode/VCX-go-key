// key-only: tools/publish/check_test.go

package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// cleanTree is the smallest tree the check passes: the six application files and an honest Go file.
func cleanTree() map[string]string {
	tree := map[string]string{}
	for _, f := range ApplicationFiles {
		tree[f] = "an application file\n"
	}
	tree["README.md"] = "# VCX-go\n\nNo weaknesses are written in code yet.\n"
	tree["pkg/example/example.go"] = "package example\n\n// Answer is the lab's harmless marker.\nfunc Answer() int { return 42 }\n"
	return tree
}

// with returns the clean tree and the files of add written over it.
func with(add map[string]string) map[string]string {
	tree := cleanTree()
	for rel, text := range add {
		tree[rel] = text
	}
	return tree
}

func writeTree(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for rel, text := range files {
		p := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func checkTree(t *testing.T, files map[string]string) []Finding {
	t.Helper()
	found, err := Check(context.Background(), writeTree(t, files))
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	return found
}

// named says whether a finding of that rule names the file and the line.
func named(found []Finding, rule, file string, line int) bool {
	for _, f := range found {
		if f.Rule == rule && f.File == file && f.Line == line {
			return true
		}
	}
	return false
}

const goHead = "package example\n\n// Answer is the lab's harmless marker.\n"

func TestCheckPassesTheTreeWithoutALeak(t *testing.T) {
	if found := checkTree(t, cleanTree()); len(found) != 0 {
		t.Errorf("the clean tree's findings: %v", found)
	}
}

func TestCheckNamesTheFileAndTheLineOfEachLeak(t *testing.T) {
	goFile := "pkg/example/example.go"
	cases := []struct {
		name, rule, file string
		line             int
		add              map[string]string
	}{
		{"a key-only marker on the first line, in Go", "key-only-marker", "pkg/kept.go", 1,
			map[string]string{"pkg/kept.go": "// key-only: pkg/kept.go\n\npackage example\n"}},
		{"a key-only marker on another line, with a hash", "key-only-marker", "notes.txt", 3,
			map[string]string{"notes.txt": "a note\nanother\n   # key-only: notes.txt\n"}},
		{"a key-only marker in Markdown, on its third line", "key-only-marker", "docs/x.md", 2,
			map[string]string{"docs/x.md": "a document\n<!-- key-only: docs/x.md -->\n"}},
		{"a switch line that names a scenario", "switch-line", goFile, 5,
			map[string]string{goFile: goHead + "func Answer() int {\n\t//switch AUTH-001: return 43\n\treturn 42\n}\n"}},
		{"a switch line whose statement is empty", "switch-line", goFile, 5,
			map[string]string{goFile: goHead + "func Answer() int {\n\t//switch:\n\treturn 42\n}\n"}},
		{"a sink marker at the end of its line", "sink-marker", goFile, 5,
			map[string]string{goFile: goHead + "func Answer() int {\n\treturn 42 // AUTH-001 / CWE-807: the answer is read from the caller\n}\n"}},
		{"a sink marker as a whole line", "sink-marker", goFile, 4,
			map[string]string{goFile: goHead + "// AUTH-001 / CWE-807: a whole line\nfunc Answer() int { return 42 }\n"}},
		{"a marker in lower case is a catalogue ID", "catalogue-id", goFile, 4,
			map[string]string{goFile: goHead + "// auth-001 / cwe-807: a whole line\nfunc Answer() int { return 42 }\n"}},
		{"a line that silences the linter", "lint-ignore", goFile, 5,
			map[string]string{goFile: goHead + "func Answer() int {\n\t//lint:ignore SA4009 the answer is used\n\treturn 42\n}\n"}},
		{"a catalogue ID in a Go comment", "catalogue-id", goFile, 4,
			map[string]string{goFile: goHead + "// AUTH-001 is answered here.\nfunc Answer() int { return 42 }\n"}},
		{"a catalogue ID in lower case", "catalogue-id", goFile, 4,
			map[string]string{goFile: goHead + "// sql-001 is answered here.\nfunc Answer() int { return 42 }\n"}},
		{"a catalogue ID in a Go string", "catalogue-id", goFile, 4,
			map[string]string{goFile: goHead + "const Name = \"AUTH-001\"\n"}},
		{"a catalogue ID in a document", "catalogue-id", "docs/other.md", 1,
			map[string]string{"docs/other.md": "See AUTH-001.\n"}},
		{"a catalogue ID in one of the six files", "catalogue-id", "AGENTS.md", 3,
			map[string]string{"AGENTS.md": "# Agent instructions\n\nAUTH-001 is at line 4 of x.go.\n"}},
		{"a CWE in a file that is not the README", "catalogue-id", "SECURITY.md", 1,
			map[string]string{"SECURITY.md": "CWE-807 is demonstrated.\n"}},
		{"a catalogue ID in a path", "catalogue-id-path", "docs/AUTH-001.md", 0,
			map[string]string{"docs/AUTH-001.md": "a document\n"}},
		{"the word counterpart in a Go file, in any case", "counterpart-word", goFile, 4,
			map[string]string{goFile: goHead + "// Answer is the Counterpart of a row.\nfunc Answer() int { return 42 }\n"}},
		{"the word hardened counterpart in a Go file", "counterpart-word", goFile, 5,
			map[string]string{goFile: goHead + "// Answer is the hardened\n// counterpart its row names.\nfunc Answer() int { return 42 }\n"}},
		{"the README's marker, not rendered", "unrendered-readme", "README.md", 3,
			map[string]string{"README.md": "# VCX-go\n\n" + ReadmeWeaknessesMarker + "\n"}},
		{"a folder of the key's own", "dropped-path", ".zazz", 0,
			map[string]string{".zazz/project/plan.md": "the plan\n"}},
		{"the skills", "dropped-path", ".agents", 0,
			map[string]string{".agents/skills/x/SKILL.md": "a skill\n"}},
		{"the agent definitions", "dropped-path", ".zcode", 0,
			map[string]string{".zcode/agents/x.md": "an agent\n"}},
		{"the catalogue", "dropped-path", "catalog", 0,
			map[string]string{"catalog/catalog.json": "[]"}},
		{"a write-up and its image", "dropped-path", "docs/vulnerabilities", 0,
			map[string]string{"docs/vulnerabilities/sql/x.md": "a write-up\n", "docs/vulnerabilities/sql/x.png": "an image\n"}},
		{"the folder of the application's own files", "dropped-path", "application", 0,
			map[string]string{"application/README.md": "# the key's copy\n"}},
		{"an expected-finding snapshot", "dropped-path", "tests/expected-audit.json", 0,
			map[string]string{"tests/expected-audit.json": "{}"}},
		{"a service's scenario collection", "dropped-path", "postman/accounts/VCX-go.accounts.scenarios.postman_collection.json", 0,
			map[string]string{"postman/accounts/VCX-go.accounts.scenarios.postman_collection.json": "{}"}},
		{"a workflow of the key's own", "dropped-path", ".github/workflows/key.yml", 0,
			map[string]string{".github/workflows/key.yml": "name: key\n"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			found := checkTree(t, with(c.add))
			if !named(found, c.rule, c.file, c.line) {
				t.Fatalf("no finding names %s:%d by rule %s; the findings: %v", c.file, c.line, c.rule, found)
			}
			for _, f := range found {
				if f.File != c.file {
					t.Errorf("a finding of another file than %s: %v", c.file, f)
				}
			}
			// The same tree without the leak passes.
			if len(checkTree(t, cleanTree())) != 0 {
				t.Errorf("the tree without the leak does not pass")
			}
		})
	}
}

func TestCheckPassesWhatIsAllowedAndWhatTheKeyNeeds(t *testing.T) {
	tree := with(map[string]string{
		"pkg/example/example.go": goHead + "// ADR-001 rules the modules; the archive's SHA-256 and its SHA-512 are checked.\nfunc Answer() int { return 42 }\n",
		"docs/other.md":          "ADR-005 and SHA-256 are cited in a document too.\n",
		"README.md":              "# VCX-go\n\n- SQL injection, CWE-89: 3 scenarios\n- Authentication, CWE-807: 1 scenario\n",
		"postman/accounts/VCX-go.accounts.postman_collection.json": "{}",
		"notes.txt": "The counterpart of a part is its match; a SHA-256 is a digest.\n",
	})
	if found := checkTree(t, tree); len(found) != 0 {
		t.Errorf("findings where none was expected: %v", found)
	}
}

func TestCheckNamesEachApplicationFileThatIsMissing(t *testing.T) {
	for _, missing := range ApplicationFiles {
		tree := cleanTree()
		delete(tree, missing)
		found := checkTree(t, tree)
		if !named(found, "missing-application-file", missing, 0) {
			t.Errorf("%s missing: no finding names it; the findings: %v", missing, found)
		}
	}
}

func TestTheCheckCommandExitsZeroOrOneNamingTheFileAndTheLine(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := run(context.Background(), []string{"check", writeTree(t, cleanTree())}, &out, &errOut); code != 0 || !strings.Contains(out.String(), "publish check: OK") {
		t.Errorf("a clean tree: exit %d, %q; 0 and OK were expected", code, out.String())
	}
	leaked := with(map[string]string{"docs/other.md": "a document\n\nAUTH-001\n"})
	out.Reset()
	errOut.Reset()
	if code := run(context.Background(), []string{"check", writeTree(t, leaked)}, &out, &errOut); code != 1 || !strings.Contains(errOut.String(), "docs/other.md:3: [catalogue-id]") {
		t.Errorf("a leak: exit %d, %q; 1 and the file and the line were expected", code, errOut.String())
	}
	out.Reset()
	errOut.Reset()
	if code := run(context.Background(), []string{"check"}, &out, &errOut); code != 2 {
		t.Errorf("no directory: exit %d; 2 was expected", code)
	}
	if code := run(context.Background(), []string{"help"}, &out, &errOut); code != 0 || !strings.Contains(out.String(), "cannot see") {
		t.Errorf("help: exit %d; 0, and the words on what the check cannot see, were expected", code)
	}
	if code := run(context.Background(), nil, &out, &errOut); code != 2 {
		t.Errorf("no subcommand: exit %d; 2 was expected", code)
	}
}
