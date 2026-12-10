// key-only: tools/publish/prose_test.go

package main

import (
	"os"
	"path/filepath"
	"testing"
)

// ruleKey is the key the check's last three rules read, as a value: the fixture's catalogue, the operations two tables
// name (half of them carrying a row), two counterparts in two packages, and the sinks of one package with the
// operations the key holds there.
func ruleKey() Key {
	return Key{
		Entries: aCatalogue(),
		Operations: []Operation{
			{Name: "me", Page: specPages[0], Line: 4},
			{Name: "whoAmI", Row: true, Page: specPages[0], Line: 5},
			{Name: "/api/v1/health", Path: true, Page: specPages[0], Line: 9},
			{Name: "/api/v1/lab/thing", Path: true, Row: true, Page: specPages[0], Line: 10},
			{Name: "/api/v1/admin/sessions/{userId}", Path: true, Row: true, Page: specPages[1], Line: 10},
		},
		Counterparts: []Counterpart{
			{Function: Function{File: "pkg/example/lookup.go", Name: "Lookup"}, Page: mapPages[0], Line: 4},
			{Function: Function{File: "internal/cold/config.go", Name: "Load"}, Page: mapPages[1], Line: 6},
		},
		Packages: map[string]*Package{
			"pkg/example":      {Name: "example", Dir: "pkg/example", ImportPath: "example.com/key/pkg/example", Functions: []string{"Answer", "Lookup", "Plain", "Filter", "FilterAll"}},
			"internal/cold":    {Name: "cold", Dir: "internal/cold", ImportPath: "example.com/key/internal/cold", Functions: []string{"Load"}},
			"svc/internal/api": {Name: "api", Dir: "svc/internal/api", ImportPath: "example.com/svc/internal/api", Functions: []string{"WhoAmI"}},
		},
		Sinks: []Sink{
			{File: "pkg/example/query.go", Weak: []string{"Filter", "FilterAll"}, Safe: []string{"Answer", "Lookup", "Plain"}},
			{File: "svc/internal/api/who.go", Weak: []string{"WhoAmI"}},
		},
	}
}

const (
	listLines = "- Authentication, CWE-807: 1 scenario\n- SQL injection, CWE-89: 3 scenarios\n"
	// proseTree's README is the application's, its list rendered from the fixture's catalogue.
	proseReadme = "# VCX-go\n\n## Weaknesses demonstrated\n\n" + listLines
)

// proseTree is the clean tree with the README's list as the fixture's catalogue renders it.
func proseTree() map[string]string {
	tree := cleanTree()
	tree["README.md"] = proseReadme
	return tree
}

// proseWith is the tree of the prose files' tests and the files of add written over it.
func proseWith(add map[string]string) map[string]string {
	tree := proseTree()
	for rel, text := range add {
		tree[rel] = text
	}
	return tree
}

// removeTo takes the files of add out of the tree at root: a file the tree base holds is written back as base holds it,
// and any other is removed with the folders that held it alone.
func removeTo(t *testing.T, root string, base, add map[string]string) {
	t.Helper()
	clean := base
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

// The sixth rule, on the README: each leak is refused naming the file and the line, and the tree without it passes
// (000a AC12 and AC17).
func TestCheckNamesEachLeakOfTheReadme(t *testing.T) {
	cases := []struct {
		name, rule string
		line       int
		readme     string
	}{
		{"a scenario ID", "catalogue-id", 7, proseReadme + "AUTH-001 is the first.\n"},
		{"a path of the tree", "readme-path", 7, proseReadme + "See `pkg/example/example.go`.\n"},
		{"a route", "readme-route", 7, proseReadme + "Start with GET /api/v1/health.\n"},
		{"a field, in a code span", "readme-field", 7, proseReadme + "Ask for `me`.\n"},
		{"a field of mixed case, in plain words", "readme-field", 7, proseReadme + "Ask for whoAmI and you have it.\n"},
		{"a class named without its count", "readme-weakness", 4, "# VCX-go\n\n- Authentication, CWE-807: 1 scenario\n- SQL injection, CWE-89\n"},
		{"a count that differs", "readme-weakness", 4, "# VCX-go\n\n- Authentication, CWE-807: 1 scenario\n- SQL injection, CWE-89: 2 scenarios\n"},
		{"a weakness the catalogue does not hold", "readme-weakness", 7, proseReadme + "- Cross-site scripting, CWE-79: 2 scenarios\n"},
		{"a weakness named with a CWE and not as the list writes one", "readme-weakness", 7, proseReadme + "CWE-79 is in the pages.\n"},
		{"a class the catalogue holds and the README does not name", "readme-weakness", 1, "# VCX-go\n\n- SQL injection, CWE-89: 3 scenarios\n"},
		{"a route with a value where its parameter stands", "readme-route", 7, proseReadme + "DELETE /api/v1/admin/sessions/alice.\n"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			add := map[string]string{"README.md": c.readme}
			root := writeTree(t, proseTree())
			writeOver(t, root, add)
			if found := checkWith(t, root, ruleKey()); !named(found, c.rule, "README.md", c.line) {
				t.Fatalf("no finding names README.md:%d by rule %s; the findings: %v", c.line, c.rule, found)
			}
			removeTo(t, root, proseTree(), add)
			if found := checkWith(t, root, ruleKey()); len(found) != 0 {
				t.Errorf("the same tree with the leak gone: %v", found)
			}
		})
	}
}

// The sixth rule, on the three prose files that name no weakness.
func TestCheckNamesEachLeakOfTheOtherThreeProseFiles(t *testing.T) {
	const setup = "docs/setup-and-testing.md"
	cases := []struct {
		name, rule, file string
		line             int
		add              map[string]string
	}{
		{"a path that is a sink's file", "prose-sink-path", "AGENTS.md", 1, map[string]string{"AGENTS.md": "It is in `pkg/example/query.go`.\n"}},
		{"a sink's file of another module", "prose-sink-path", "SECURITY.md", 3, map[string]string{"SECURITY.md": "# Security\n\nin svc/internal/api/who.go\n"}},
		{"a weak operation, in a code span", "prose-weak-operation", "AGENTS.md", 1, map[string]string{"AGENTS.md": "The `WhoAmI` handler answers.\n"}},
		{"a weak operation of mixed case, in plain words", "prose-weak-operation", "SECURITY.md", 1, map[string]string{"SECURITY.md": "The WhoAmI handler answers.\n"}},
		{"a route of an operation that carries a row", "prose-route", setup, 3, map[string]string{setup: "# Setup\n\nPOST /api/v1/lab/thing answers.\n"}},
		{"that route by its path alone", "prose-route", setup, 3, map[string]string{setup: "# Setup\n\n`/api/v1/lab/thing` answers.\n"}},
		{"that route with a value where its parameter stands", "prose-route", "AGENTS.md", 1, map[string]string{"AGENTS.md": "DELETE /api/v1/admin/sessions/alice\n"}},
		{"a field of an operation that carries a row, in a code span", "prose-field", "AGENTS.md", 1, map[string]string{"AGENTS.md": "`whoAmI: UserRecord` names it.\n"}},
		{"a field of an operation that carries a row, in plain words", "prose-field", "SECURITY.md", 1, map[string]string{"SECURITY.md": "whoAmI names it.\n"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			root := writeTree(t, proseTree())
			writeOver(t, root, c.add)
			if found := checkWith(t, root, ruleKey()); !named(found, c.rule, c.file, c.line) {
				t.Fatalf("no finding names %s:%d by rule %s; the findings: %v", c.file, c.line, c.rule, found)
			}
			removeTo(t, root, proseTree(), c.add)
			if found := checkWith(t, root, ruleKey()); len(found) != 0 {
				t.Errorf("the same tree with the leak gone: %v", found)
			}
		})
	}
}

// TestCheckPassesWhatTheThreeProseFilesMayName: a path that is no sink's file, a route and a field of an operation that
// carries no row, and a weakness named in the README's list as the catalogue holds it (000a AC12, AC17).
func TestCheckPassesWhatTheThreeProseFilesMayName(t *testing.T) {
	tree := proseTree()
	tree["AGENTS.md"] = "# Agent instructions\n\nRun from `pkg/example`, `tools` or `accounts`; `GET /api/v1/health` and `me` are served.\n"
	tree["SECURITY.md"] = "# Security policy\n\nDo not deploy it.\n"
	tree["docs/setup-and-testing.md"] = "# Setup\n\n`go test ./...` from `internal/cold`.\n"
	if found := checkWith(t, writeTree(t, tree), ruleKey()); len(found) != 0 {
		t.Errorf("findings where none was expected: %v", found)
	}
	// The README's list is the rendering of the catalogue, and the rendering passes (AC17).
	rendered, err := renderReadme("# VCX-go\n\n"+ReadmeWeaknessesMarker+"\n", aCatalogue())
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	tree["README.md"] = rendered
	if found := checkWith(t, writeTree(t, tree), ruleKey()); len(found) != 0 {
		t.Errorf("the README as the publication renders it: %v", found)
	}
}

// TestAClassWithTwoCWESIsReadInTheReadmeAsTheCatalogueGivesIt: the list agrees class for class, CWE for CWE and count
// for count, and is refused where a CWE differs.
func TestAClassWithTwoCWESIsReadInTheReadmeAsTheCatalogueGivesIt(t *testing.T) {
	entries := []catalogEntry{
		{ID: "COOKIE-001", Status: "active", CWE: "CWE-352", Source: "pkg/example/query.go · Filter"},
		{ID: "COOKIE-002", Status: "active", CWE: "CWE-1004", Source: "pkg/example/query.go · Filter"},
		{ID: "COOKIE-003", Status: "active", CWE: "CWE-352", Source: "pkg/example/query.go · Filter"},
	}
	key := Key{Entries: entries}
	tree := cleanTree()
	tree["README.md"] = "# VCX-go\n\n- Cookies and CSRF, CWE-1004, CWE-352: 3 scenarios\n"
	if found := checkWith(t, writeTree(t, tree), key); len(found) != 0 {
		t.Errorf("a list that agrees with the catalogue: %v", found)
	}
	tree["README.md"] = "# VCX-go\n\n- Cookies and CSRF, CWE-352: 3 scenarios\n"
	if found := checkWith(t, writeTree(t, tree), key); !named(found, "readme-weakness", "README.md", 3) {
		t.Errorf("a list that leaves a CWE out: %v; a finding naming README.md:3 was expected", found)
	}
}
