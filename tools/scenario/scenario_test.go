// key-only: tools/scenario/scenario_test.go

package main

import (
	"bytes"
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// wantEach fails the test unless each text is on exactly one of the findings.
func wantEach(t *testing.T, findings []Finding, texts ...string) {
	t.Helper()
	for _, text := range texts {
		n := 0
		for _, one := range findings {
			if strings.Contains(one.String(), text) {
				n++
			}
		}
		if n != 1 {
			t.Errorf("%d finding(s) name %q, where exactly one was wanted:%s", n, text, lines(findings))
		}
	}
}

// wantNone fails the test on any finding.
func wantNone(t *testing.T, findings []Finding) {
	t.Helper()
	if len(findings) > 0 {
		t.Fatalf("%d finding(s), where none was expected:%s", len(findings), lines(findings))
	}
}

// replace changes one text for another in a file of the fixture, once.
func (f *fixture) replace(file, old, new string) {
	f.t.Helper()
	data := string(f.bytesOf(file))
	if strings.Count(data, old) != 1 {
		f.t.Fatalf("%s holds %q %d time(s), not once", file, old, strings.Count(data, old))
	}
	f.write(file, strings.Replace(data, old, new, 1))
}

// TestTheTreePassesAndUpdateWritesTheSameBytesTwice: the fixture as written has no finding; Update writes the two
// snapshots, a second Update changes no byte, and they hold what they should: the hash of each registered file, and a
// row for the scenario and one for its counterpart, each with its CWE, its span and its labs. A retired entry passes
// with none of what an active one needs.
func TestTheTreePassesAndUpdateWritesTheSameBytesTwice(t *testing.T) {
	f := newFixture(t)
	wantNone(t, f.check())
	before := map[string][]byte{hashesFile: f.bytesOf(hashesFile), findingsFile: f.bytesOf(findingsFile)}
	if !f.update() {
		t.Fatal("Update wrote nothing")
	}
	for _, file := range []string{hashesFile, findingsFile} {
		if !bytes.Equal(before[file], f.bytesOf(file)) {
			t.Errorf("a second Update changed %s:\n%s\n%s", file, before[file], f.bytesOf(file))
		}
	}
	wantNone(t, f.check())
	var hashes map[string]string
	if err := json.Unmarshal(before[hashesFile], &hashes); err != nil {
		t.Fatal(err)
	}
	if keys := slices.Sorted(maps.Keys(hashes)); !slices.Equal(keys, []string{"gateway/rest/continue.go", "gateway/rest/redirect.go"}) {
		t.Errorf("the hashes are of %q", keys)
	}
	for file, hash := range hashes {
		if len(hash) != 64 || strings.Trim(hash, "0123456789abcdef") != "" {
			t.Errorf("the hash of %s is %q", file, hash)
		}
	}
	if text := string(before[hashesFile]); !strings.HasPrefix(text, "{\n  \"") || !strings.HasSuffix(text, "\n}\n") {
		t.Errorf("the hashes are not written with two-space indentation and a newline at the end:\n%s", text)
	}
	var doc struct {
		GeneratedFrom string `json:"generatedFrom"`
		ScopeNote     string `json:"scopeNote"`
		Sources       []row  `json:"sources"`
	}
	if err := json.Unmarshal(before[findingsFile], &doc); err != nil {
		t.Fatal(err)
	}
	if doc.GeneratedFrom != catalogFile || !strings.Contains(doc.ScopeNote, "go tool scenario update") {
		t.Errorf("the findings say they come from %q, with the note %q", doc.GeneratedFrom, doc.ScopeNote)
	}
	want := []row{
		{ID: "REDIR-001", Source: "gateway/rest/redirect.go", ExpectedFinding: true, CWE: "CWE-601", Scanner: "SAST", Span: []string{"fn"}, Labs: []string{"vcx-go"}},
		{ID: "REDIR-001-safeControl", ControlFor: "REDIR-001", Source: "gateway/rest/continue.go", CWE: "CWE-601", Scanner: "SAST", Span: []string{"fn"}, Labs: []string{"vcx-go"}},
	}
	if want[1].ExpectedFinding || len(doc.Sources) != len(want) {
		t.Fatalf("the findings hold %+v", doc.Sources)
	}
	for i := range want {
		if got, _ := json.Marshal(doc.Sources[i]); string(got) != rowText(want[i]) {
			t.Errorf("row %d is %+v, not %+v", i, doc.Sources[i], want[i])
		}
	}
	for _, text := range []string{`"controlFor": "REDIR-001"`, `"span": [`, `"labs": [`, "\n  \"sources\": [\n    {\n"} {
		if !strings.Contains(string(before[findingsFile]), text) {
			t.Errorf("the findings do not hold %s", text)
		}
	}
}

// TestEachFaultIsNamedOnce: on the fixture, each fault the check is asked to fail on, once, naming the entry, the file
// and the line; and what passes that might be taken for a fault.
func TestEachFaultIsNamedOnce(t *testing.T) {
	retiredWith := func(extra map[string]any) map[string]any {
		one := retiredEntry()
		maps.Copy(one, extra)
		return one
	}
	with := func(fields map[string]any) change {
		return func(f *fixture) {
			maps.Copy(f.want, fields)
			f.catalogue(f.want, retiredEntry())
		}
	}
	without := func(fields ...string) change {
		return func(f *fixture) {
			for _, field := range fields {
				delete(f.want, field)
			}
			f.catalogue(f.want, retiredEntry())
		}
	}
	for _, c := range []struct {
		name  string
		fault func(*fixture)
		want  []string
	}{
		{"the schema refuses a field", with(map[string]any{"cwe": "CWE-"}),
			[]string{"REDIR-001: catalog/catalog.json: entry 1 does not validate against catalog/catalog.schema.json: cwe: pattern:"}},
		{"the schema refuses a field of a retired entry", func(f *fixture) {
			f.catalogue(f.want, retiredWith(map[string]any{"sites": []string{"gateway/rest/redirect.go"}}))
		},
			[]string{"PROTO-001: catalog/catalog.json: entry 2 does not validate against catalog/catalog.schema.json: "}},
		{"the schema refuses a status it does not know", with(map[string]any{"status": "retired"}),
			[]string{"REDIR-001: catalog/catalog.json: entry 1 does not validate against catalog/catalog.schema.json: "}},
		{"an ID is there twice", func(f *fixture) { f.catalogue(f.want, retiredEntry(), retiredEntry()) },
			[]string{"PROTO-001: catalog/catalog.json: the ID is that of entry 2 too"}},
		{"the source is not there", with(map[string]any{"source": "gateway/rest/none.go · redirect"}),
			[]string{"REDIR-001: gateway/rest/none.go: source names a file that is not there"}},
		{"the safeControl is not there", with(map[string]any{"safeControl": "gateway/rest/none.go"}),
			[]string{"REDIR-001: gateway/rest/none.go: safeControl names a file that is not there"}},
		{"the file of a safeControls is not there", with(map[string]any{"safeControls": []string{"gateway/rest/none.go"}}),
			[]string{"REDIR-001: gateway/rest/none.go: safeControls names a file that is not there"}},
		{"the test is not there", with(map[string]any{"test": "gateway/test/scenarios/none_test.go"}),
			[]string{"REDIR-001: gateway/test/scenarios/none_test.go: test names a file that is not there"}},
		{"the e2e test is not there", with(map[string]any{"e2e": "tests/e2e/none_test.go"}),
			[]string{"REDIR-001: tests/e2e/none_test.go: e2e names a file that is not there"}},
		{"the documentation is not there", with(map[string]any{"documentation": "docs/vulnerabilities/redir/NONE-999.md"}),
			[]string{"REDIR-001: docs/vulnerabilities/redir/NONE-999.md: documentation names a file that is not there"}},
		{"neither a counterpart nor a hardened value", without("safeControl"),
			[]string{"REDIR-001: catalog/catalog.json: an active entry has neither a safeControl nor a hardenedValue"}},
		{"no span", without("span"),
			[]string{"REDIR-001: catalog/catalog.json: an active entry has no span"}},
		{"no sites", without("sites"),
			[]string{"REDIR-001: catalog/catalog.json: an active entry has no sites"}},
		{"no e2e test", without("e2e"),
			[]string{"REDIR-001: catalog/catalog.json: an active entry has no e2e test"}},
		{"no request is named after the entry", func(f *fixture) {
			f.write("postman/gateway/VCX-go.gateway.scenarios.postman_collection.json", `{"item": [{"name": "REDIR-0010: another", "request": {}}]}`)
		},
			[]string{"REDIR-001: postman/gateway/VCX-go.gateway.scenarios.postman_collection.json: no request is named after the entry"}},
		{"no request at all under postman", func(f *fixture) { f.write("postman/gateway/VCX-go.gateway.scenarios.postman_collection.json", "") },
			[]string{"no request is named after the entry"}},
		{"the marker is on no line", func(f *fixture) {
			f.replace("gateway/rest/redirect.go", " // REDIR-001 / CWE-601: the address is placed in the header", "")
		},
			[]string{"REDIR-001: gateway/rest/redirect.go: no line carries a sink marker naming the entry"}},
		{"the marker names another entry", func(f *fixture) { f.replace("gateway/rest/redirect.go", "REDIR-001 / CWE-601", "REDIR-002 / CWE-601") },
			[]string{"REDIR-001: gateway/rest/redirect.go: no line carries a sink marker naming the entry"}},
		{"the marker is in another function", with(map[string]any{"source": "gateway/rest/redirect.go · other"}),
			[]string{"REDIR-001: gateway/rest/redirect.go:7: the marker is on line(s) 7, and other is on lines"}},
		{"the source names a function the file does not declare", with(map[string]any{"source": "gateway/rest/redirect.go · missing"}),
			[]string{`REDIR-001: gateway/rest/redirect.go: declares no function "missing"`}},
		{"a registered file changed", func(f *fixture) { f.replace("gateway/rest/continue.go", "{ return 1 }", "{ return 2 }") },
			[]string{"REDIR-001: gateway/rest/continue.go: changed: tests/expected-hashes.json holds"}},
		{"a registered file is not in the hash snapshot", func(f *fixture) {
			f.replace(hashesFile, "\"gateway/rest/continue.go\"", "\"gateway/rest/none.go\"")
		}, []string{"REDIR-001: gateway/rest/continue.go: is not in tests/expected-hashes.json"}},
		{"a file a generator wrote is registered", func(f *fixture) {
			f.write("gateway/rest/continue.go", "// Code generated by a tool. DO NOT EDIT.\n\npackage rest\n\nfunc continueTo() int { return 1 }\n")
		}, []string{"REDIR-001: gateway/rest/continue.go: a file a generator wrote is registered, and is never hashed"}},
		{"the snapshot lists a file the catalogue no longer registers", with(map[string]any{"safeControl": "gateway/rest/second.go"}).then(func(f *fixture) {
			f.write("gateway/rest/second.go", "package rest\n\nfunc second() int { return 1 }\n")
		}), []string{"tests/expected-hashes.json: lists gateway/rest/continue.go, which the catalogue no longer registers"}},
		{"the hash snapshot is not there", func(f *fixture) { f.write(hashesFile, "") },
			[]string{"tests/expected-hashes.json: is not there; write it with go tool scenario update"}},
		{"the findings differ from the catalogue", func(f *fixture) { f.replace(findingsFile, `"expectedFinding": true`, `"expectedFinding": false`) },
			[]string{"tests/expected-scanner-findings.json: is not what the catalogue gives; write it with go tool scenario update"}},
		{"the findings are not there", func(f *fixture) { f.write(findingsFile, "") },
			[]string{"tests/expected-scanner-findings.json: is not there; write it with go tool scenario update"}},
		{"a site holds no switch line", func(f *fixture) { f.replace("gateway/rest/redirect.go", "\t//switch REDIR-001: x = 42\n", "") },
			[]string{"REDIR-001: gateway/rest/redirect.go: is a site of the entry and holds no switch line for it"}},
		{"a site holds two", func(f *fixture) {
			f.replace("gateway/rest/redirect.go", "\t_ = x\n", "\ty := 1\n\t//switch REDIR-001: y = 2\n\t_ = y\n")
		}, []string{"REDIR-001: gateway/rest/redirect.go: is named 1 time(s) by the sites of the entry and holds 2 switch line(s) for it"}},
		{"a line in a file that is not a site", func(f *fixture) {
			f.replace("gateway/rest/continue.go", "{ return 1 }", "{\n\t\tx := 1\n\t\t//switch REDIR-001: x = 2\n\t\t_ = x\n\t\treturn 1\n\t}")
		}, []string{"REDIR-001: gateway/rest/continue.go:6: holds a switch line for the entry and is not one of its sites"}},
		{"a line under a blank line", func(f *fixture) {
			f.replace("gateway/rest/redirect.go", "\t//switch REDIR-001", "\n\t//switch REDIR-001")
		},
			[]string{"REDIR-001: gateway/rest/redirect.go:9: the switch line does not stand directly under a live line: the line above is blank"}},
		{"a line under a comment", func(f *fixture) {
			f.replace("gateway/rest/redirect.go", "\t//switch REDIR-001", "\t// the answer placed\n\t//switch REDIR-001")
		},
			[]string{"REDIR-001: gateway/rest/redirect.go:9: the switch line does not stand directly under a live line: the line above is a comment"}},
		{"a switch line that is not well formed", func(f *fixture) {
			f.replace("gateway/rest/redirect.go", "\t//switch REDIR-001: x = 42", "\t//switch REDIR-001 x = 42")
		},
			[]string{"gateway/rest/redirect.go:8: a switch line that is neither"}},
		{"the ID in another comment of a kept file", func(f *fixture) {
			f.replace("gateway/rest/continue.go", "// continueTo sends", "// REDIR-001 is answered by continueTo, which sends")
		},
			[]string{"REDIR-001: gateway/rest/continue.go:3: the ID is written in a file the publication keeps"}},
		{"the ID in another case in a kept file", func(f *fixture) {
			f.replace("gateway/rest/continue.go", "// continueTo sends", "// redir-001: continueTo sends")
		},
			[]string{"REDIR-001: gateway/rest/continue.go:3: the ID is written in a file the publication keeps"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := newFixture(t)
			c.fault(f)
			f.track()
			findings := f.check()
			wantEach(t, findings, c.want...)
		})
	}
}

// A change is one change of a fixture.
type change func(*fixture)

func (first change) then(second change) change {
	return func(f *fixture) { first(f); second(f) }
}

// TestWhatPasses: what the check is asked to pass, on the fixture.
func TestWhatPasses(t *testing.T) {
	for _, c := range []struct {
		name   string
		change change
	}{
		{"a setting with a hardened value and no counterpart", func(f *fixture) {
			maps.Copy(f.want, map[string]any{"surface": "setting", "hardenedValue": "the value that closes the weakness"})
			delete(f.want, "safeControl")
			f.catalogue(f.want, retiredEntry())
		}},
		{"two sites, a line in each", func(f *fixture) {
			f.want["sites"] = []string{"gateway/rest/redirect.go", "gateway/rest/second.go"}
			f.write("gateway/rest/second.go", "package rest\n\nfunc second() int {\n\tx := 1\n\t//switch REDIR-001: x = 2\n\t_ = x\n\treturn 1\n}\n")
			f.catalogue(f.want, retiredEntry())
		}},
		{"a switch line inside a string is not one", func(f *fixture) {
			f.write("gateway/rest/text.go", "package rest\n\nconst text = `\n\t//switch REDIR-001: not a comment\n`\n")
		}},
		{"the ID in a file that is key-only", func(f *fixture) {
			f.write("gateway/rest/notes_test.go", "// key-only: gateway/rest/notes_test.go\n\npackage rest\n\n// REDIR-001 is answered by continueTo.\n")
		}},
		{"the ID in a lint ignore over its sink line", func(f *fixture) {
			f.replace("gateway/rest/redirect.go", "\tx := 42 // REDIR-001", "\t//lint:ignore SA4009 REDIR-001: the answer is placed in the query\n\tx := 42 // REDIR-001")
		}},
		{"a counterpart that names its function after its path", func(f *fixture) {
			f.want["safeControl"] = "gateway/rest/continue.go · continueTo"
			f.catalogue(f.want, retiredEntry())
		}},
		{"no active entry at all, and the pattern's switch line", func(f *fixture) {
			f.catalogue(retiredEntry())
			f.replace("gateway/rest/redirect.go", "\t//switch REDIR-001: x = 42", "\t//switch: x = 42")
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := newFixture(t)
			c.change(f)
			f.track()
			if !f.update() {
				t.Fatal("Update refused the fixture")
			}
			wantNone(t, f.check())
		})
	}
}

// TestTheCountOnAnEntryOfTwoSites: one site without its line is named by its file, and the other is not.
func TestTheCountOnAnEntryOfTwoSites(t *testing.T) {
	f := newFixture(t)
	f.want["sites"] = []string{"gateway/rest/redirect.go", "gateway/rest/second.go"}
	f.write("gateway/rest/second.go", "package rest\n\nfunc second() int {\n\tx := 1\n\t//switch REDIR-001: x = 2\n\t_ = x\n\treturn 1\n}\n")
	f.catalogue(f.want, retiredEntry())
	f.track()
	if !f.update() {
		t.Fatal("Update refused the entry of two sites")
	}
	wantNone(t, f.check())
	f.replace("gateway/rest/second.go", "\t//switch REDIR-001: x = 2\n", "")
	findings := f.check()
	wantEach(t, findings, "REDIR-001: gateway/rest/second.go: is a site of the entry and holds no switch line for it")
	if len(findings) != 1 {
		t.Errorf("the other site is named too:%s", lines(findings))
	}
}

// TestUpdateWritesNothingWhenTheCatalogueIsNotRight: a snapshot must never capture a mistake.
func TestUpdateWritesNothingWhenTheCatalogueIsNotRight(t *testing.T) {
	f := newFixture(t)
	f.want["source"] = "gateway/rest/none.go · redirect"
	f.catalogue(f.want, retiredEntry())
	before := map[string][]byte{hashesFile: f.bytesOf(hashesFile), findingsFile: f.bytesOf(findingsFile)}
	if f.update() {
		t.Fatal("Update wrote for a catalogue that is not right")
	}
	for _, file := range []string{hashesFile, findingsFile} {
		if !bytes.Equal(before[file], f.bytesOf(file)) {
			t.Errorf("Update changed %s", file)
		}
	}
	g := newFixture(t)
	g.write(hashesFile, "")
	g.write(findingsFile, "")
	g.want["span"] = []string{"direct"}
	g.catalogue(g.want, retiredEntry())
	if g.update() {
		t.Fatal("Update wrote the snapshots of a catalogue the schema refuses")
	}
	for _, file := range []string{hashesFile, findingsFile} {
		if _, err := os.Stat(filepath.Join(g.dir, filepath.FromSlash(file))); !os.IsNotExist(err) {
			t.Errorf("%s is there after a refused Update: %v", file, err)
		}
	}
}

// rowText is a row as it is written.
func rowText(r row) string {
	text, _ := json.Marshal(r)
	return string(text)
}

// TestTheCommittedCatalogueValidatesAgainstTheCommittedSchema: the two files the repository holds, as they are held.
func TestTheCommittedCatalogueValidatesAgainstTheCommittedSchema(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", catalogFile))
	if err != nil {
		t.Fatal(err)
	}
	v, err := newValidator([]byte(committedSchema(t)))
	if err != nil {
		t.Fatal(err)
	}
	wantNone(t, v.validate(data))
}

// TestTheCommittedSchemaNamesTheStatuses: the validator reads the schema's own alternatives, and names each refusal
// with where it is in the entry.
func TestTheCommittedSchemaNamesTheStatuses(t *testing.T) {
	v, err := newValidator([]byte(committedSchema(t)))
	if err != nil {
		t.Fatal(err)
	}
	for _, status := range []string{active, notPorted} {
		if v.by[status] == nil {
			t.Errorf("the schema gives no way for an entry with status %q", status)
		}
	}
	bad, _ := json.Marshal([]any{map[string]any{"id": "REDIR-001", "status": active, "span": []string{"direct"}}})
	wantEach(t, v.validate(bad), "REDIR-001: catalog/catalog.json: entry 1 does not validate against catalog/catalog.schema.json: ")
}
