// key-only: tools/publish/check_test.go

package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strconv"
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

// checkDir is what Check answers of the tree at root, when the key names no sink, no counterpart and no operation.
func checkDir(t *testing.T, root string) []Finding {
	t.Helper()
	return checkWith(t, root, Key{})
}

// checkWith is what Check answers of the tree at root, when the key is the one given.
func checkWith(t *testing.T, root string, key Key) []Finding {
	t.Helper()
	found, err := Check(context.Background(), root, key)
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	return found
}

func checkTree(t *testing.T, files map[string]string) []Finding {
	t.Helper()
	return checkDir(t, writeTree(t, files))
}

// remove takes the files of add out of the tree at root: a file the clean tree holds is written back as that tree holds
// it, and any other is removed with the folders that held it alone.
func remove(t *testing.T, root string, add map[string]string) {
	t.Helper()
	clean := cleanTree()
	for rel := range add {
		p := filepath.Join(root, filepath.FromSlash(rel))
		if text, held := clean[rel]; held {
			if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
				t.Fatal(err)
			}
			continue
		}
		if err := os.Remove(p); err != nil {
			t.Fatal(err)
		}
		for dir := filepath.Dir(p); dir != root; dir = filepath.Dir(dir) {
			if err := os.Remove(dir); err != nil {
				break
			}
		}
	}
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
		{"a key-only marker in Markdown, on its second line", "key-only-marker", "docs/x.md", 2,
			map[string]string{"docs/x.md": "a document\n<!-- key-only: docs/x.md -->\n"}},
		{"a switch line, live code whose line comment is exactly //switch", "switch-line", goFile, 5,
			map[string]string{goFile: goHead + "func Answer() int {\n\tx := 43 //switch\n\treturn x\n}\n"}},
		{"a switch line that holds its comment alone", "switch-line", goFile, 5,
			map[string]string{goFile: goHead + "func Answer() int {\n\t//switch\n\treturn 42\n}\n"}},
		{"a switch line in a file that is not Go", "switch-line", "notes.txt", 2,
			map[string]string{"notes.txt": "a note\nanswer := 43 //switch\n"}},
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
		{"the word counterpart in its plural, in a Go file", "counterpart-word", goFile, 4,
			map[string]string{goFile: goHead + "// Answer is one of the counterparts of the lab.\nfunc Answer() int { return 42 }\n"}},
		{"the word counterpart inside an identifier, in a Go file", "counterpart-word", goFile, 4,
			map[string]string{goFile: goHead + "const safeCounterpart = 42\n"}},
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
			root := writeTree(t, with(c.add))
			found := checkDir(t, root)
			if !named(found, c.rule, c.file, c.line) {
				t.Fatalf("no finding names %s:%d by rule %s; the findings: %v", c.file, c.line, c.rule, found)
			}
			for _, f := range found {
				if f.File != c.file {
					t.Errorf("a finding of another file than %s: %v", c.file, f)
				}
			}
			// The same tree with the leak gone passes.
			remove(t, root, c.add)
			if found := checkDir(t, root); len(found) != 0 {
				t.Errorf("the same tree with the leak gone: %v", found)
			}
		})
	}
}

// namesToken says whether a finding of a rule names token at the file and the line.
func namesToken(found []Finding, rule, file string, line int, token string) bool {
	for _, f := range found {
		if f.Rule == rule && f.File == file && f.Line == line && strings.Contains(f.Message, strconv.Quote(token)) {
			return true
		}
	}
	return false
}

// countAt is how many findings of a rule name the file and the line.
func countAt(found []Finding, rule, file string, line int) int {
	n := 0
	for _, f := range found {
		if f.Rule == rule && f.File == file && f.Line == line {
			n++
		}
	}
	return n
}

// TestCheckNamesAnIDBesideAnotherToken: the character beside an ID is looked at and not consumed. An allowed token
// takes no separator with it, so an ID that follows it over one separator is still named, and two IDs over one
// separator are both named, each once (000a D-13, rule 5).
func TestCheckNamesAnIDBesideAnotherToken(t *testing.T) {
	goFile := "pkg/example/example.go"
	cases := []struct {
		name, rule, file string
		line             int
		add              map[string]string
		tokens           []string // the IDs the findings must name
	}{
		{"after a digest and a slash, in the README", "catalogue-id", "README.md", 4,
			map[string]string{"README.md": "# VCX-go\n\nNo weaknesses are written in code yet.\nSHA-256/FOO-001\n"}, []string{"FOO-001"}},
		{"after a digest and a slash, in a Go file", "catalogue-id", goFile, 4,
			map[string]string{goFile: goHead + "// The archive is checked against SHA-256/FOO-001.\nfunc Answer() int { return 42 }\n"}, []string{"FOO-001"}},
		{"after a decision record and a comma, in a document", "catalogue-id", "docs/other.md", 1,
			map[string]string{"docs/other.md": "ADR-001,BAR-002\n"}, []string{"BAR-002"}},
		{"after a decision record and a slash, in a path", "catalogue-id-path", "docs/ADR-001/FOO-001.md", 0,
			map[string]string{"docs/ADR-001/FOO-001.md": "a document\n"}, []string{"FOO-001"}},
		{"after a CWE and a colon, in the README", "catalogue-id", "README.md", 4,
			map[string]string{"README.md": "# VCX-go\n\nNo weaknesses are written in code yet.\nCWE-807:FOO-001\n"}, []string{"FOO-001"}},
		{"beside another ID, over a comma", "catalogue-id", "docs/other.md", 1,
			map[string]string{"docs/other.md": "AUTH-001,SQL-002\n"}, []string{"AUTH-001", "SQL-002"}},
		{"beside a family in capitals, in lower case, over a semicolon", "catalogue-id", "docs/other.md", 1,
			map[string]string{"docs/other.md": "auth-001;sql-002\n"}, []string{"auth-001", "sql-002"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			found := checkTree(t, with(c.add))
			for _, token := range c.tokens {
				if !namesToken(found, c.rule, c.file, c.line, token) {
					t.Errorf("no finding names %s at %s:%d by rule %s; the findings: %v", token, c.file, c.line, c.rule, found)
				}
			}
			if n := countAt(found, c.rule, c.file, c.line); n != len(c.tokens) {
				t.Errorf("%d findings name %s:%d by rule %s, %v; %d were expected", n, c.file, c.line, c.rule, c.tokens, len(c.tokens))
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
	if found := checkWith(t, writeTree(t, tree), Key{Entries: twoClasses}); len(found) != 0 {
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
	// The command reads its key where -repo names it: the fixture key, beside a tree that holds none of it.
	key, _ := aKey(t, fixtureFiles())
	var out, errOut bytes.Buffer
	if code := run(context.Background(), []string{"check", "-repo", key, writeTree(t, cleanTree())}, &out, &errOut); code != 0 || !strings.Contains(out.String(), "publish check: OK") {
		t.Errorf("a clean tree: exit %d, %q %q; 0 and OK were expected", code, out.String(), errOut.String())
	}
	leaked := with(map[string]string{"docs/other.md": "a document\n\nAUTH-001\n"})
	out.Reset()
	errOut.Reset()
	if code := run(context.Background(), []string{"check", "-repo", key, writeTree(t, leaked)}, &out, &errOut); code != 1 || !strings.Contains(errOut.String(), "docs/other.md:3: [catalogue-id]") {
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
