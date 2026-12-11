// key-only: tools/scenario/truth.go

package main

import (
	"bytes"
	"cmp"
	"encoding/json"
	"slices"
	"strings"
)

// scopeNote says what an evaluation of a scanner reads the rows as.
const scopeNote = "Per-source expectations for scanner evaluations. expectedFinding=true rows must be flagged (a miss is a false negative). " +
	"expectedFinding=false rows are scoped claims: the file should NOT be flagged for the listed CWE, the flaw it is the registered safe control for; " +
	"findings for unrelated issues are out of scope for this lab. Regenerate with: go tool scenario update"

// A row is one entry of tests/expected-scanner-findings.json: a file a scanner must report, or one it must leave alone.
type row struct {
	ID              string   `json:"id"`
	ControlFor      string   `json:"controlFor,omitempty"` // for the row of a counterpart: the scenario it guards
	Source          string   `json:"source"`
	ExpectedFinding bool     `json:"expectedFinding"`
	CWE             string   `json:"cwe"`
	Scanner         string   `json:"scanner"`
	Span            []string `json:"span"`
	Labs            []string `json:"labs"`
}

// findings is the whole of tests/expected-scanner-findings.json.
type findings struct {
	GeneratedFrom string `json:"generatedFrom"`
	ScopeNote     string `json:"scopeNote"`
	Sources       []row  `json:"sources"`
}

// rowsOf are the rows the active entries give: one for each scenario a scanner must report, and one for each of its
// counterparts, which it must not report for the scenario's weakness. They are ordered by ID and then by file, as text
// is ordered, so that two readings of one catalogue write the same bytes.
func rowsOf(entries []entry) []row {
	rows := []row{}
	for _, e := range entries {
		if !e.active() {
			continue
		}
		source, _ := fileOf(e.Source)
		rows = append(rows, row{ID: e.ID, Source: source, ExpectedFinding: e.ExpectedFinding, CWE: e.CWE, Scanner: e.Scanner, Span: list(e.Span), Labs: list(e.Labs)})
		for _, file := range e.counterparts() {
			rows = append(rows, row{ID: e.ID + "-safeControl", ControlFor: e.ID, Source: file, CWE: e.CWE, Scanner: e.Scanner, Span: list(e.Span), Labs: list(e.Labs)})
		}
	}
	slices.SortFunc(rows, func(a, b row) int {
		if c := cmp.Compare(a.ID, b.ID); c != 0 {
			return c
		}
		return cmp.Compare(a.Source, b.Source)
	})
	return rows
}

// list gives a list that is never null in JSON: the one it is given, or an empty one.
func list(items []string) []string {
	if items == nil {
		return []string{}
	}
	return items
}

// hashesText is tests/expected-hashes.json as update writes it: the hash of each registered file by its path, in the
// order of the paths, with two-space indentation and a newline at the end.
func hashesText(hashes map[string]string) []byte {
	return written(hashes)
}

// findingsText is tests/expected-scanner-findings.json as update writes it.
func findingsText(entries []entry) []byte {
	return written(findings{GeneratedFrom: catalogFile, ScopeNote: scopeNote, Sources: rowsOf(entries)})
}

// written encodes a value as the two files are written: indented by two spaces, with the characters a document may
// name left as they are, and a newline at the end.
func written(value any) []byte {
	var b bytes.Buffer
	encoder := json.NewEncoder(&b)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(value); err != nil {
		panic("scenario: a value that cannot be encoded: " + err.Error())
	}
	return b.Bytes()
}

// generated says whether a generator wrote a file: one of its first ten lines, its leading blanks trimmed, begins with
// the mark. It reads as the published reader of the mark does; the two are held to one table by their tests.
func generated(data []byte) bool {
	for i, line := range linesOf(data) {
		if i >= 10 {
			break
		}
		if strings.HasPrefix(strings.TrimLeft(line, " \t"), "// Code generated ") {
			return true
		}
	}
	return false
}
