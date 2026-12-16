// key-only: tools/publish/keyfixture_test.go

package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// The fixture key is the fixture tree grown by what the check's last three rules read in it (000a §7): a catalogue whose
// active entries name their sinks and one a counterpart, a map page whose Counterparts cell names a function, a service
// specification with an operation table, and the Go files they name, with two test files beside them that the check
// passes: one that exercises the weak and the safe of its package alike, and one that names the counterpart and asserts
// its honest answer.

const (
	queryGo   = "package example\n\n// Filter is the lab's harmless marker.\nfunc Filter() int { return 1 }\n\n// FilterAll is the lab's harmless marker.\nfunc FilterAll() int { return 2 }\n"
	lookupGo  = "package example\n\n// Lookup is a record read as it is.\nfunc Lookup() error { return nil }\n"
	whoGo     = "package api\n\n// A Server answers the calls of the service.\ntype Server struct{}\n\n// WhoAmI answers the caller.\nfunc (*Server) WhoAmI() error { return nil }\n"
	mixedTest = "package example\n\nimport \"testing\"\n\n// The weak and the safe of the package answer alike, and are tested alike.\nfunc TestAnswerAndFilterAlike(t *testing.T) {\n\tFilter()\n\tFilterAll()\n\tPlain()\n\t_ = Answer()\n}\n"
	honest    = "package example\n\nimport \"testing\"\n\n// Lookup is asked as an entitled caller asks it.\nfunc TestLookupAnswers(t *testing.T) {\n\tif err := Lookup(); err != nil {\n\t\tt.Fatalf(\"Lookup answered %v\", err)\n\t}\n}\n"
)

// keyPages are the eight pages the check reads, each with the table it is looked for in: the Counterparts cell of a row
// of the map names a function after its file and a second one bare, and the two tables of a specification name an
// operation and a route that carry a row, and one of each that carries none.
func keyPages() map[string]string {
	pages := map[string]string{}
	for _, p := range mapPages {
		pages[p] = "# The port map of the fixture\n\n| ID | Sink: file · function | Counterparts: file · function | Switch | Span | 2025 | Note |\n" +
			"| --- | --- | --- | --- | --- | --- | --- |\n| SQL-001 | `pkg/example/query.go` · `Filter` | `pkg/example/lookup.go` · `Lookup`, `LookupAll` (`me`) | — | fn ✓ | A03 ✓ | |\n"
	}
	for _, p := range specPages {
		pages[p] = "# The service of the fixture\n\n| Operation | Kind | Caller | Scenario | RPC |\n| --- | --- | --- | --- | --- |\n" +
			"| `me: User!` | S | U |  | `CurrentUser` |\n| `whoAmI: UserRecord` | V | T | AUTH-001 | `WhoAmI` |\n\n" +
			"| Route | Kind | Caller | Scenario | RPC |\n| --- | --- | --- | --- | --- |\n" +
			"| `GET /api/v1/health` | S | P |  | `Health` |\n| `POST /api/v1/lab/thing` | V | U | SQL-001 | `Thing` |\n"
	}
	return pages
}

// aCatalogue is the fixture's catalogue as the check reads it: each active entry names where its weakness is, and one a
// counterpart after its file.
func aCatalogue() []catalogEntry {
	entries := []catalogEntry{
		{ID: "SQL-001", Status: "active", CWE: "CWE-89", Source: "pkg/example/query.go · Filter"},
		{ID: "SQL-002", Status: "active", CWE: "CWE-89", Source: "pkg/example/query.go · FilterAll"},
		{ID: "SQL-003", Status: "active", CWE: "CWE-89", Source: "pkg/example/query.go"},
		{ID: "AUTH-001", Status: "active", CWE: "CWE-807", Source: "svc/internal/api/who.go · (*Server).WhoAmI", SafeControl: "pkg/example/lookup.go · Lookup"},
		{ID: "PROTO-001", Status: "not-ported", CWE: "CWE-1321"},
		{ID: "PROTO-002", Status: "not-ported", CWE: "CWE-1321"},
		{ID: "OLD-001", Status: "retired", CWE: "CWE-89"},
	}
	return entries
}

// writeOver writes the files of add into the tree at root, over what it holds there.
func writeOver(t *testing.T, root string, add map[string]string) {
	t.Helper()
	for rel, text := range add {
		p := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestReadKeyReadsTheCatalogueTheMapAndTheSpecifications(t *testing.T) {
	files := fixtureFiles()
	files["catalog/catalog.json"] = catalogJSON(t)
	root, _ := aKey(t, files)
	key, err := ReadKey(context.Background(), root)
	if err != nil {
		t.Fatalf("ReadKey: %v", err)
	}
	if len(key.Entries) != len(aCatalogue()) {
		t.Errorf("%d entries were read; %d", len(key.Entries), len(aCatalogue()))
	}
	// Four pages name Lookup and the bare LookupAll; the catalogue names Lookup once more.
	var named []string
	for _, c := range key.Counterparts {
		named = append(named, c.Func()+" at "+c.Page+":"+strconv.Itoa(c.Line))
	}
	if len(key.Counterparts) != 9 || key.Counterparts[0].File != "pkg/example/lookup.go" || key.Counterparts[1].Name != "LookupAll" ||
		key.Counterparts[8].Page != catalogFile {
		t.Errorf("the counterparts read are %v", named)
	}
	// Each specification names two fields and two routes; half of each carry a row.
	var fields, routes, rows int
	for _, op := range key.Operations {
		if op.Path {
			routes++
		} else {
			fields++
		}
		if op.Row {
			rows++
		}
	}
	if fields != 8 || routes != 8 || rows != 8 {
		t.Errorf("%d fields, %d routes and %d rows carrying a scenario were read; 8 of each", fields, routes, rows)
	}
	pkg := key.Packages["pkg/example"]
	if pkg == nil || pkg.Name != "example" || pkg.ImportPath != "example.com/key/pkg/example" ||
		!slices.Equal(pkg.Functions, []string{"Answer", "Lookup", "Plain", "Filter", "FilterAll"}) {
		t.Errorf("the package of the fixture's sinks: %+v", pkg)
	}
	if cold := key.Packages["svc/internal/api"]; cold == nil || cold.ImportPath != "example.com/svc/internal/api" || cold.Name != "api" {
		t.Errorf("the package of the fixture's other sink: %+v", cold)
	}
	// A source that names a function makes that function the weak operation; one that names the file alone makes the
	// file's functions; the others of the package are the safe ones, and no operation another sink of the package names
	// is among them.
	var sinks []string
	for _, s := range key.Sinks {
		sinks = append(sinks, s.File+" weak "+strings.Join(s.Weak, ",")+" safe "+strings.Join(s.Safe, ","))
	}
	want := []string{
		"pkg/example/query.go weak Filter safe Answer,Lookup,Plain",
		"pkg/example/query.go weak FilterAll safe Answer,Lookup,Plain",
		"pkg/example/query.go weak Filter,FilterAll safe Answer,Lookup,Plain",
		"svc/internal/api/who.go weak WhoAmI safe ",
	}
	if len(key.Sinks) != 4 || !slices.Equal(sinks, want) {
		t.Errorf("the sinks read are:\n%s", strings.Join(sinks, "\n"))
	}
}

func TestReadKeyNamesThePageAndTheLineItCannotRead(t *testing.T) {
	cases := []struct {
		name, page, errText string
		text                string
	}{
		{"a map page with no table of rows", mapPages[2], mapPages[2] + ":1: cannot be read as the check expects: no table whose header names ID, Sink and Counterparts", "# A page\n\n| ID | Thing |\n| --- | --- |\n| SQL-001 | x |\n"},
		{"a row with fewer cells than its header", mapPages[1], mapPages[1] + ":5: cannot be read as the check expects: a row of 2 cells under a header of 3",
			"# A page\n\n| ID | Sink | Counterparts |\n| --- | --- | --- |\n| SQL-001 | `pkg/a.go` |\n"},
		{"a file named with no function after it", mapPages[3], mapPages[3] + ":5: cannot be read as the check expects: the file pkg/a.go is named with no function after it",
			"# A page\n\n| ID | Sink | Counterparts |\n| --- | --- | --- |\n| SQL-001 | x | `pkg/a.go` (`me`) |\n"},
		{"a token that is no function where one is looked for", mapPages[0], mapPages[0] + ":5: cannot be read as the check expects: after the file pkg/a.go, \"me: User\" is no function",
			"# A page\n\n| ID | Sink | Counterparts |\n| --- | --- | --- |\n| SQL-001 | x | `pkg/a.go` · `me: User` |\n"},
		{"a specification with no table of operations", specPages[0], specPages[0] + ":1: cannot be read as the check expects: no table whose header begins with Operation or Route and names Scenario",
			"# A page\n\n| Operation | Kind |\n| --- | --- |\n| `me: User!` | S |\n"},
		{"a row whose first cell names nothing in backticks", specPages[1], specPages[1] + ":5: cannot be read as the check expects: the cell \"me\" names no route and no field in backticks",
			"# A page\n\n| Operation | Kind | Scenario |\n| --- | --- | --- |\n| me | S |  |\n"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			files := fixtureFiles()
			files[c.page] = c.text
			root, _ := aKey(t, files)
			_, err := ReadKey(context.Background(), root)
			if err == nil || err.Error() != c.errText {
				t.Errorf("ReadKey answered %v; an error naming %q was expected", err, c.errText)
			}
		})
	}
	files := fixtureFiles()
	delete(files, specPages[2])
	root, _ := aKey(t, files)
	if _, err := ReadKey(context.Background(), root); err == nil || !errors.Is(err, os.ErrNotExist) || !strings.Contains(err.Error(), specPages[2]) {
		t.Errorf("a page that is not there: %v; an error naming the page was expected", err)
	}
}

func TestACheckCommandReadsTheKeyFromTheRepositoryItIsGiven(t *testing.T) {
	files := fixtureFiles()
	files["catalog/catalog.json"] = catalogJSON(t)
	root, _ := aKey(t, files)
	out := filepath.Join(t.TempDir(), "published")
	if _, err := Make(context.Background(), MakeOptions{Run: nothing.run, RepoDir: root, Commit: "HEAD", OutDir: out}); err != nil {
		t.Fatalf("Make: %v", err)
	}
	var outText, errOut strings.Builder
	// With no -repo the key is read where the command runs, and the package of the tool is no key.
	if code := run(context.Background(), []string{"check", out}, &outText, &errOut); code != 1 || !strings.Contains(errOut.String(), mapPages[0]) {
		t.Errorf("a check that names no key and runs where there is none: exit %d, %q; 1, naming the page, was expected", code, errOut.String())
	}
	outText.Reset()
	errOut.Reset()
	if code := run(context.Background(), []string{"check", "-repo", filepath.Join(root, "svc"), out}, &outText, &errOut); code != 1 ||
		!strings.Contains(errOut.String(), mapPages[0]) {
		t.Errorf("a check whose key holds no map page: exit %d, %q; 1, naming the page, was expected", code, errOut.String())
	}
	outText.Reset()
	errOut.Reset()
	if code := run(context.Background(), []string{"check", "-repo", root, out}, &outText, &errOut); code != 0 || !strings.Contains(outText.String(), "publish check: OK") {
		t.Errorf("the published fixture checked against its key: exit %d, %q %q; 0 was expected", code, outText.String(), errOut.String())
	}
}

// TestTheCheckOfThePublishedFixtureNamesEachLeakOfTheLastThreeRules: the tree the publication makes from the fixture
// key is checked against that key as the command reads it, and a leak of each of the last three rules placed in it is
// refused naming the file and the line; the tree without it passes (000a AC11 to AC14, AC17, AC19).
func TestTheCheckOfThePublishedFixtureNamesEachLeakOfTheLastThreeRules(t *testing.T) {
	files := fixtureFiles()
	files["catalog/catalog.json"] = catalogJSON(t)
	root, _ := aKey(t, files)
	out := filepath.Join(t.TempDir(), "published")
	if _, err := Make(context.Background(), MakeOptions{Run: nothing.run, RepoDir: root, Commit: "HEAD", OutDir: out}); err != nil {
		t.Fatalf("Make: %v", err)
	}
	key, err := ReadKey(context.Background(), root)
	if err != nil {
		t.Fatalf("ReadKey: %v", err)
	}
	if found := checkWith(t, out, key); len(found) != 0 {
		t.Fatalf("the tree the publication made: %v", found)
	}
	cases := []struct {
		name, rule, file string
		line             int
		text             string
	}{
		{"a path of the tree in the README", "readme-path", "README.md", 7, "# VCX-go\n\n## Weaknesses demonstrated\n\n- Authentication, CWE-807: 1 scenario\n- SQL injection, CWE-89: 3 scenarios\nThe marker is in `pkg/example/example.go`.\n"},
		{"a weak operation in AGENTS.md", "prose-weak-operation", "AGENTS.md", 1, "The `WhoAmI` handler answers.\n"},
		{"a test file that gives a map", "map-giving-test", "pkg/example/alone_test.go", 6, "package example\n\nimport \"testing\"\n\nfunc TestFilter(t *testing.T) {\n\t_ = Filter()\n}\n"},
		{"a test file that names a counterpart and asserts a refusal", "counterpart-refusal-test", "pkg/example/third_test.go", 6, "package example\n\nimport \"testing\"\n\nfunc TestLookup(t *testing.T) {\n\tif err := Lookup(); err == nil {\n\t\tt.Fatal(\"a refusal was expected\")\n\t}\n}\n"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := filepath.Join(out, filepath.FromSlash(c.file))
			if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
				t.Fatal(err)
			}
			before, _ := os.ReadFile(p) // what the tree held there: nothing, for a file the leak adds
			if err := os.WriteFile(p, []byte(c.text), 0o644); err != nil {
				t.Fatal(err)
			}
			found := checkWith(t, out, key)
			if !named(found, c.rule, c.file, c.line) {
				t.Errorf("no finding names %s:%d by rule %s; the findings: %v", c.file, c.line, c.rule, found)
			}
			if before != nil {
				err = os.WriteFile(p, before, 0o644)
			} else {
				err = os.Remove(p)
			}
			if err != nil {
				t.Fatal(err)
			}
			if found := checkWith(t, out, key); len(found) != 0 {
				t.Errorf("the same tree with the leak gone: %v", found)
			}
		})
	}
}
