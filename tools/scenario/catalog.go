// key-only: tools/scenario/catalog.go

package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/google/jsonschema-go/jsonschema"
)

// The files of the ground truth, from the repository's root.
const (
	catalogFile  = "catalog/catalog.json"
	schemaFile   = "catalog/catalog.schema.json"
	hashesFile   = "tests/expected-hashes.json"
	findingsFile = "tests/expected-scanner-findings.json"
)

// The two statuses an entry has: a scenario this lab builds, and an ID the other lab has and this one does not build.
const (
	active    = "active"
	notPorted = "not-ported"
)

// An entry is one of the catalogue, as the check reads it. The schema says which fields an entry has and what each
// holds; these are read as they come, so that an entry the schema refuses is still named with all that is wrong in it.
type entry struct {
	ID              string   `json:"id"`
	Status          string   `json:"status"`
	CWE             string   `json:"cwe"`
	Scanner         string   `json:"scanner"`
	Service         string   `json:"service"`
	Span            []string `json:"span"`
	Labs            []string `json:"labs"`
	Source          string   `json:"source"`
	Sites           []string `json:"sites"`
	SafeControl     string   `json:"safeControl"`
	SafeControls    []string `json:"safeControls"`
	HardenedValue   string   `json:"hardenedValue"`
	Test            string   `json:"test"`
	E2E             string   `json:"e2e"`
	Documentation   string   `json:"documentation"`
	ExpectedFinding bool     `json:"expectedFinding"`
}

// active says whether the entry is a scenario this lab builds.
func (e entry) active() bool { return e.Status == active }

// fileOf splits a source from the function it names after it, when it names one: the file from the repository's root,
// and the function ("" when none is named). The two are written as the port map writes a sink: the file, a middle dot,
// the function.
func fileOf(source string) (file, function string) {
	file, function, _ = strings.Cut(source, " · ")
	return strings.TrimSpace(file), strings.TrimSpace(function)
}

// counterparts are the files of an entry's protected counterparts: the first and the further ones, each once.
func (e entry) counterparts() []string {
	var files []string
	for _, source := range append([]string{e.SafeControl}, e.SafeControls...) {
		if file, _ := fileOf(source); file != "" && !slices.Contains(files, file) {
			files = append(files, file)
		}
	}
	return files
}

// registered are the files an entry registers, whose hash the snapshot holds: its source and its counterparts', each
// once, its source first.
func (e entry) registered() []string {
	source, _ := fileOf(e.Source)
	files := e.counterparts()
	if source != "" && !slices.Contains(files, source) {
		files = append([]string{source}, files...)
	}
	return files
}

// A validator is the schema as a JSON Schema library reads it: whole, for the catalogue as one document, and once for
// each status an entry can have, so that a refusal names the entry and says what the schema refuses in it. The
// library's message for the whole document names neither: it stops at the list.
type validator struct {
	whole *jsonschema.Resolved
	by    map[string]*jsonschema.Resolved // by the status an entry names
	first []*jsonschema.Resolved          // one of them, for an entry that names no status the schema knows
}

// newValidator reads the schema. Its draft is the one its $schema names, and a schema of another draft is refused.
func newValidator(schema []byte) (*validator, error) {
	var whole jsonschema.Schema
	if err := json.Unmarshal(schema, &whole); err != nil {
		return nil, fmt.Errorf("%s: not a schema: %w", schemaFile, err)
	}
	resolved, err := whole.Resolve(nil)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", schemaFile, err)
	}
	v := &validator{whole: resolved, by: map[string]*jsonschema.Resolved{}}
	// Each way the schema gives for an entry is a schema of its own when a `status` is named in it: the same definitions
	// stand under it, so that what it refers to resolves.
	for _, way := range whole.Items.OneOf {
		target := way
		if way.Ref != "" {
			_, name, _ := strings.Cut(way.Ref, "#/$defs/")
			target = whole.Defs[name]
		}
		if target == nil || target.Properties["status"] == nil || target.Properties["status"].Const == nil {
			continue
		}
		status := fmt.Sprint(*target.Properties["status"].Const)
		lens := &jsonschema.Schema{Schema: whole.Schema, Defs: whole.Defs, Items: way}
		one, err := lens.Resolve(nil)
		if err != nil {
			return nil, fmt.Errorf("%s: the schema of an entry with status %q: %w", schemaFile, status, err)
		}
		v.by[status] = one
		v.first = append(v.first, one)
	}
	return v, nil
}

// validate answers the findings of the catalogue against the schema: none when it validates. An entry the schema
// refuses is named with where the refusal is in it and what the schema says.
func (v *validator) validate(catalogue []byte) []Finding {
	var instance any
	if err := json.Unmarshal(catalogue, &instance); err != nil {
		return []Finding{{File: catalogFile, What: "is not JSON: " + err.Error()}}
	}
	err := v.whole.Validate(instance)
	if err == nil {
		return nil
	}
	entries, ok := instance.([]any)
	if !ok {
		return []Finding{{File: catalogFile, What: "does not validate against " + schemaFile + ": " + err.Error()}}
	}
	if len(v.by) == 0 {
		return []Finding{{File: catalogFile, What: "does not validate against " + schemaFile + ": " + err.Error()}}
	}
	var findings []Finding
	for i, one := range entries {
		if v.whole.Validate([]any{one}) == nil {
			continue
		}
		lens := v.first[0]
		if e, is := one.(map[string]any); is {
			if status, is := e["status"].(string); is && v.by[status] != nil {
				lens = v.by[status]
			}
		}
		err := lens.Validate([]any{one})
		if err == nil {
			err = errors.New("validated against the schema of its status and against no other")
		}
		where, what := complaint(err)
		if where != "" {
			what = where + ": " + what
		}
		findings = append(findings, Finding{
			Entry: entryName(one, i),
			File:  catalogFile,
			What:  fmt.Sprintf("entry %d does not validate against %s: %s", i+1, schemaFile, what),
		})
	}
	return findings
}

// entryName is what a finding calls an entry: its ID when it has one, and otherwise its place in the catalogue.
func entryName(one any, i int) string {
	if e, is := one.(map[string]any); is {
		if id, is := e["id"].(string); is && id != "" {
			return id
		}
	}
	return fmt.Sprintf("(entry %d)", i+1)
}

// reProperty finds each property a schema's path names: the library walks the schema, and its path is from the root.
var reProperty = regexp.MustCompile(`/properties/([^/]+)`)

// complaint reads a refusal of the library into where it is in the entry and what it says: the properties the schema
// walked to refuse it, and the innermost message. The library wraps its message once per schema it walks, each wrap
// naming the schema by its path, so the wrappers are taken off and read.
func complaint(err error) (where, what string) {
	for inner := errors.Unwrap(err); inner != nil; inner = errors.Unwrap(err) {
		what = err.Error()
		err = inner
	}
	path := strings.TrimSuffix(strings.TrimSuffix(what, err.Error()), " ")
	path = strings.TrimPrefix(path, "validating ")
	path = strings.TrimSuffix(path, ":")
	var names []string
	for _, found := range reProperty.FindAllStringSubmatch(path, -1) {
		names = append(names, found[1])
	}
	return strings.Join(names, "."), err.Error()
}
