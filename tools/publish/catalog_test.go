// key-only: tools/publish/catalog_test.go

package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// twoClasses is a catalogue of two active classes, with the retired entries beside them: the fixture the rendering is
// proven on (001 AC22; 000a D-18).
var twoClasses = []catalogEntry{
	{ID: "SQL-001", Status: "active", CWE: "CWE-89"},
	{ID: "SQL-002", Status: "active", CWE: "CWE-89"},
	{ID: "SQL-003", Status: "active", CWE: "CWE-89"},
	{ID: "AUTH-001", Status: "active", CWE: "CWE-807"},
	{ID: "PROTO-001", Status: "not-ported", CWE: "CWE-1321"},
	{ID: "PROTO-002", Status: "not-ported", CWE: "CWE-1321"},
	{ID: "OLD-001", Status: "retired", CWE: "CWE-89"},
}

func TestRenderWeaknessesListNamesEachClassOnceWithItsCWEAndItsCount(t *testing.T) {
	got, err := renderWeaknessesList(twoClasses)
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	want := "- Authentication, CWE-807: 1 scenario\n- SQL injection, CWE-89: 3 scenarios"
	if got != want {
		t.Errorf("the list is\n%s\nand was expected as\n%s", got, want)
	}
	// No scenario ID is in it, and the entries that are not active are not counted.
	for _, id := range []string{"SQL-00", "AUTH-00", "PROTO-", "OLD-", "CWE-1321"} {
		if strings.Contains(got, id) {
			t.Errorf("the list names %q: %s", id, got)
		}
	}
}

func TestRenderWeaknessesListWithNoActiveEntrySaysSo(t *testing.T) {
	for name, entries := range map[string][]catalogEntry{"no catalogue": nil, "the retired alone": twoClasses[4:]} {
		got, err := renderWeaknessesList(entries)
		if err != nil || got != emptyWeaknessesText {
			t.Errorf("%s: the list is %q, %v; the plain statement was expected", name, got, err)
		}
	}
	if !strings.Contains(emptyWeaknessesText, "No weaknesses") {
		t.Errorf("the statement does not say plainly that none is written: %q", emptyWeaknessesText)
	}
}

func TestAClassWithTwoCWESListsBothAndAClassIsReadFromItsField(t *testing.T) {
	entries := []catalogEntry{
		{ID: "COOKIE-001", Status: "active", CWE: "CWE-352"},
		{ID: "COOKIE-002", Status: "active", CWE: "CWE-1004"},
		{ID: "COOKIE-003", Status: "active", CWE: "CWE-352"},
		{ID: "NEW-001", Status: "active", CWE: "CWE-666"},                          // a family familyClasses does not name: its prefix
		{ID: "X-001", Status: "active", Class: "A class of its own", CWE: "CWE-1"}, // the entry's own class
	}
	got, err := renderWeaknessesList(entries)
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	want := "- A class of its own, CWE-1: 1 scenario\n- Cookies and CSRF, CWE-1004, CWE-352: 3 scenarios\n- NEW, CWE-666: 1 scenario"
	if got != want {
		t.Errorf("the list is\n%s\nand was expected as\n%s", got, want)
	}
	if _, err := renderWeaknessesList([]catalogEntry{{ID: "AUTH-001", Status: "active"}}); err == nil {
		t.Errorf("an active entry with no cwe was rendered")
	}
	if _, err := renderWeaknessesList([]catalogEntry{{ID: "noid", Status: "active", CWE: "CWE-1"}}); err == nil {
		t.Errorf("an entry with neither a class nor a family was rendered")
	}
}

func TestReadCatalogReadsTheFileAndAnAbsentOneIsEmpty(t *testing.T) {
	root := t.TempDir()
	got, err := readCatalog(context.Background(), root)
	if err != nil || got != nil {
		t.Fatalf("with no catalogue: %v, %v; nil, nil was expected", got, err)
	}
	data, err := json.Marshal(twoClasses)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "catalog"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "catalog", "catalog.json"), data, 0o644); err != nil {
		t.Fatal(err)
	}
	got, err = readCatalog(context.Background(), root)
	if err != nil || len(got) != len(twoClasses) {
		t.Fatalf("with a catalogue: %d entries, %v; %d were expected", len(got), err, len(twoClasses))
	}
	if err := os.WriteFile(filepath.Join(root, "catalog", "catalog.json"), []byte("not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := readCatalog(context.Background(), root); err == nil {
		t.Errorf("a catalogue that is not JSON was read without an error")
	}
}

func TestRenderReadmePutsTheListWhereTheMarkerIs(t *testing.T) {
	template := "# VCX-go\n\n## Weaknesses demonstrated\n\n" + ReadmeWeaknessesMarker + "\n\n## Build\n"
	got, err := renderReadme(template, twoClasses)
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	want := strings.Replace(template, ReadmeWeaknessesMarker, "- Authentication, CWE-807: 1 scenario\n- SQL injection, CWE-89: 3 scenarios", 1)
	if got != want {
		t.Errorf("the README is\n%s\nand was expected as\n%s", got, want)
	}
	if strings.Contains(got, ReadmeWeaknessesMarker) {
		t.Errorf("the marker is still in the README")
	}
	if _, err := renderReadme("# no marker\n", twoClasses); err == nil {
		t.Errorf("a README without the marker was rendered")
	}
}
