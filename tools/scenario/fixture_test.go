// key-only: tools/scenario/fixture_test.go

package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/zazzcode/VCX-go/internal/launcher/marks"
)

// A fixture is a repository of the test's own, in its temporary directory and tracked by git: the schema as it is
// committed, a catalogue of one active entry and one retired, the files the entry names, a request named after it, each
// start of the lab with its switch line, and the two snapshots that Update writes from it. A test changes one thing and
// reads what Check names.
type fixture struct {
	t    *testing.T
	dir  string
	want map[string]any // the active entry as the fixture stands
}

// The files of the fixture. The sink of the entry is a line of redirect, in a file the publication keeps; the entry's safe
// path stands in a file only the key keeps, which is the entry's site; and a start of the lab holds its one switch line.
const (
	redirectGo = `package rest

import "net/http"

// redirect sends the caller to the address it is given.
func redirect(w http.ResponseWriter, to string) {
	x := 42 // REDIR-001 / CWE-601: the address is placed in the header
	_ = x
	_ = w
	_ = to
}

func other() int { return 1 }
`
	safePathGo = `// key-only: gateway/rest/redirect_safe.go

package rest

import "net/http"

// redirect is the safe path of REDIR-001: the address is checked before it is placed in the header.
func redirect(w http.ResponseWriter, to string) {
	x := 42
	_ = x
	_ = w
	_ = to
}
`
	startGo = `package main

func serve() {
	options := 1
	options = withPaths(options) //switch
	_ = options
}
`
	continueGo = `package rest

// continueTo sends the caller to a path of this host.
func continueTo() int { return 1 }
`
	collection = `{
  "info": {"name": "VCX-go.gateway.scenarios", "schema": "https://schema.getpostman.com/json/collection/v2.1.0/collection.json"},
  "item": [
    {"name": "redirects", "item": [
      {"name": "REDIR-001: to another host", "request": {"method": "GET", "url": "http://127.0.0.1:3000/go?to=http://example.test"}}
    ]}
  ]
}
`
)

// newFixture writes the repository, tracks it, and writes its two snapshots with Update, which is to find nothing wrong.
func newFixture(t *testing.T) *fixture {
	t.Helper()
	f := &fixture{t: t, dir: t.TempDir(), want: activeEntry()}
	f.write("go.mod", "module fixture\n\ngo 1.27\n")
	f.write(schemaFile, committedSchema(t))
	f.write("gateway/rest/redirect.go", redirectGo)
	f.write("gateway/rest/redirect_safe.go", safePathGo)
	f.write("gateway/rest/continue.go", continueGo)
	for _, start := range marks.Roots {
		f.write(start, startGo)
	}
	f.write("gateway/test/scenarios/redirect_test.go", "package scenarios\n")
	f.write("tests/e2e/redirect_test.go", "package e2e\n")
	f.write("docs/vulnerabilities/redir/REDIR-001.md", "# REDIR-001\n")
	f.write("postman/gateway/VCX-go.gateway.scenarios.postman_collection.json", collection)
	f.catalogue(f.want, retiredEntry())
	f.track()
	report, err := Update(t.Context(), f.dir)
	if err != nil || len(report.Findings) > 0 {
		t.Fatalf("the fixture as written does not update: %v, %v", err, report.Findings)
	}
	if report.Registered != 2 || report.Rows != 2 || report.Requested != 1 {
		t.Fatalf("the fixture registers %d file(s) and gives %d row(s), %d with a request; wanted 2, 2 and 1", report.Registered, report.Rows, report.Requested)
	}
	return f
}

// activeEntry is the entry of the fixture.
func activeEntry() map[string]any {
	return map[string]any{
		"id": "REDIR-001", "title": "A redirect to the address it is given", "status": "active", "scanner": "SAST",
		"cwe": "CWE-601", "owasp": map[string]any{"top10": "A01", "top10_2025": "A01"},
		"span": []string{"fn"}, "labs": []string{"vcx-go"},
		"service": "gateway", "surface": "rest", "operation": "GET /go?to=",
		"source":        "gateway/rest/redirect.go · redirect",
		"sites":         []string{"gateway/rest/redirect_safe.go"},
		"flow":          "the query to the Location header",
		"safeControl":   "gateway/rest/continue.go",
		"documentation": "docs/vulnerabilities/redir/REDIR-001.md",
		"test":          "gateway/test/scenarios/redirect_test.go", "e2e": "tests/e2e/redirect_test.go",
		"expectedFinding": true,
	}
}

// retiredEntry is an ID the other lab has and this one does not build: four fields and none of what an active one needs.
func retiredEntry() map[string]any {
	return map[string]any{"id": "PROTO-001", "status": "not-ported", "reason": "Go has no prototype chain.", "labs": []string{"vcx-nestjs"}}
}

// committedSchema is catalog/catalog.schema.json as the repository holds it, from the package's directory.
func committedSchema(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", schemaFile))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// write puts a file of the fixture, making the folders on the way; content empty removes it.
func (f *fixture) write(file, content string) {
	f.t.Helper()
	path := filepath.Join(f.dir, filepath.FromSlash(file))
	if content == "" {
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			f.t.Fatal(err)
		}
		return
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		f.t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		f.t.Fatal(err)
	}
}

// catalogue writes the catalogue from the entries it is given, in their order.
func (f *fixture) catalogue(entries ...map[string]any) {
	f.t.Helper()
	list := make([]any, len(entries))
	for i, one := range entries {
		list[i] = one
	}
	text, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		f.t.Fatal(err)
	}
	f.write(catalogFile, string(text)+"\n")
}

// track makes git track every file of the fixture.
func (f *fixture) track() {
	f.t.Helper()
	for _, args := range [][]string{{"init", "-q"}, {"add", "-A"}} {
		cmd := exec.Command("git", args...)
		cmd.Dir = f.dir
		cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_SYSTEM="+os.DevNull)
		if out, err := cmd.CombinedOutput(); err != nil {
			f.t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}
}

// check reads the fixture as the command does.
func (f *fixture) check() []Finding {
	f.t.Helper()
	report, err := Check(f.t.Context(), f.dir)
	if err != nil {
		f.t.Fatalf("Check: %v", err)
	}
	return report.Findings
}

// update writes the two snapshots as the command does, and says whether it did.
func (f *fixture) update() bool {
	f.t.Helper()
	report, err := Update(f.t.Context(), f.dir)
	if err != nil {
		f.t.Fatalf("Update: %v", err)
	}
	return report.Written
}

// bytesOf is what a file of the fixture holds; nil when it is not there.
func (f *fixture) bytesOf(file string) []byte {
	f.t.Helper()
	data, err := os.ReadFile(filepath.Join(f.dir, filepath.FromSlash(file)))
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		f.t.Fatal(err)
	}
	return data
}

// lines names each finding on its own line, for a message.
func lines(findings []Finding) string {
	var out string
	for _, one := range findings {
		out += "\n    " + one.String()
	}
	if out == "" {
		out += "\n    (no finding)"
	}
	return out
}
