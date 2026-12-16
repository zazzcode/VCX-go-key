// key-only: tools/scenario/check.go

package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// A Finding is one thing that is wrong: the entry it is of, when it is of one; the file, from the repository's root; the
// line, when one is named; and what is wrong. It is printed as one line.
type Finding struct {
	Entry string
	File  string
	Line  int
	What  string
}

func (f Finding) String() string {
	var b strings.Builder
	if f.Entry != "" {
		b.WriteString(f.Entry)
		b.WriteString(": ")
	}
	b.WriteString(f.File)
	if f.Line > 0 {
		fmt.Fprintf(&b, ":%d", f.Line)
	}
	b.WriteString(": ")
	b.WriteString(f.What)
	return b.String()
}

// A Report is what a check or an update read: its findings, and the counts that say what was read.
type Report struct {
	Findings   []Finding
	Entries    int  // every entry of the catalogue
	Active     int  // the entries that are scenarios of this lab
	NotPorted  int  // the IDs the other lab has and this one does not build
	Registered int  // the files whose hash the snapshot holds
	Rows       int  // the rows of the scanner findings
	Switches   int  // the switch lines the count read
	Requested  int  // the active entries that have a request under postman/
	Written    bool // for an update: whether the two files were written
}

// Check reads the catalogue and the two files written from it, and answers what is wrong, each thing once.
func Check(ctx context.Context, root string) (Report, error) {
	st, err := examine(ctx, root)
	if err != nil {
		return st.report, err
	}
	st.compareSnapshots(ctx)
	return st.report, nil
}

// Update writes the two files from what the catalogue gives, and writes nothing when anything is wrong with the
// catalogue: a snapshot must never capture a mistake.
func Update(ctx context.Context, root string) (Report, error) {
	st, err := examine(ctx, root)
	if err != nil {
		return st.report, err
	}
	if len(st.report.Findings) > 0 {
		return st.report, nil
	}
	dir := filepath.Join(root, "tests")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return st.report, fmt.Errorf("%s: %w", dir, err)
	}
	for _, file := range []struct {
		name string
		text []byte
	}{{hashesFile, hashesText(st.hashes)}, {findingsFile, findingsText(st.entries)}} {
		if err := os.WriteFile(filepath.Join(root, filepath.FromSlash(file.name)), file.text, 0o644); err != nil {
			return st.report, fmt.Errorf("write %s: %w", file.name, err)
		}
	}
	st.report.Written = true
	return st.report, nil
}

// state is one reading of the repository: the tree, the catalogue, the findings so far, and what each registered file
// hashes to.
type state struct {
	t         *tree
	entries   []entry
	actives   []*entry
	report    Report
	hashes    map[string]string
	registers map[string][]string // for each registered file, the active entries that register it, in the catalogue's order
	switches  int
}

// examine reads the catalogue against the schema and the tree: all that is asked of it, and nothing of the snapshots.
func examine(ctx context.Context, root string) (*state, error) {
	t, err := readTree(ctx, root)
	st := &state{t: t}
	if err != nil {
		return st, err
	}
	catalogue := t.read(ctx, catalogFile)
	if catalogue == nil {
		return st, fmt.Errorf("%s cannot be read under %s", catalogFile, root)
	}
	schema := t.read(ctx, schemaFile)
	if schema == nil {
		return st, fmt.Errorf("%s cannot be read under %s", schemaFile, root)
	}
	v, err := newValidator(schema)
	if err != nil {
		return st, err
	}
	st.report.Findings = append(st.report.Findings, v.validate(catalogue)...)
	if err := json.Unmarshal(catalogue, &st.entries); err != nil {
		st.add(Finding{File: catalogFile, What: "does not decode as a list of entries: " + err.Error()})
		return st, nil
	}
	st.readEntries(ctx)
	st.readSwitches(ctx)
	st.hash(ctx)
	return st, nil
}

func (st *state) add(f Finding) {
	st.report.Findings = append(st.report.Findings, f)
}

// readEntries reads each entry: whether its ID is there twice, and, of an active one, all that this repository asks
// beyond what the schema says. A retired ID is asked of nothing more.
func (st *state) readEntries(ctx context.Context) {
	st.report.Entries = len(st.entries)
	at := map[string]int{}
	for i := range st.entries {
		e := &st.entries[i]
		if e.ID != "" {
			if first, was := at[e.ID]; was {
				st.add(Finding{Entry: e.ID, File: catalogFile, What: fmt.Sprintf("the ID is that of entry %d too", first+1)})
			} else {
				at[e.ID] = i
			}
		}
		switch e.Status {
		case active:
			st.report.Active++
			st.actives = append(st.actives, e)
			st.readActive(ctx, e)
		case notPorted:
			st.report.NotPorted++
		}
	}
}

// readActive reads an active entry: a counterpart or a hardened value, a span, its sites and an end-to-end test; the
// files it names; the marker on a line of its source; and a request named after it under postman/.
func (st *state) readActive(ctx context.Context, e *entry) {
	say := func(file, what string) { st.add(Finding{Entry: e.ID, File: file, What: what}) }
	if len(e.counterparts()) == 0 && strings.TrimSpace(e.HardenedValue) == "" {
		say(catalogFile, "an active entry has neither a safeControl nor a hardenedValue")
	}
	if len(e.Span) == 0 {
		say(catalogFile, "an active entry has no span")
	}
	if e.Sites == nil {
		say(catalogFile, "an active entry has no sites")
	}
	if e.E2E == "" {
		say(catalogFile, "an active entry has no e2e test")
	}
	source, _ := fileOf(e.Source)
	named := []struct{ field, file string }{{"source", source}, {"documentation", e.Documentation}, {"test", e.Test}, {"e2e", e.E2E}}
	if file, _ := fileOf(e.SafeControl); file != "" {
		named = append(named, struct{ field, file string }{"safeControl", file})
	}
	for _, one := range e.SafeControls {
		if file, _ := fileOf(one); file != "" {
			named = append(named, struct{ field, file string }{"safeControls", file})
		}
	}
	for _, n := range named {
		if n.file != "" && !st.t.has(ctx, n.file) {
			say(n.file, fmt.Sprintf("%s names a file that is not there", n.field))
		}
	}
	st.readMarker(ctx, e, source)
	collection := fmt.Sprintf("postman/%s/VCX-go.%s.scenarios.postman_collection.json", e.Service, e.Service)
	if data := st.t.read(ctx, collection); data != nil && requestNamed(data, e.ID) {
		st.report.Requested++
	} else {
		say(collection, "no request is named after the entry")
	}
}

// hash reads what every registered file hashes to. A file a generator wrote is never registered: it is named, and left
// out of the snapshot.
func (st *state) hash(ctx context.Context) {
	st.hashes, st.registers = map[string]string{}, map[string][]string{}
	for _, e := range st.actives {
		for _, file := range e.registered() {
			st.registers[file] = append(st.registers[file], e.ID)
		}
	}
	for _, file := range slices.Sorted(maps.Keys(st.registers)) {
		data := st.t.read(ctx, file)
		if data == nil {
			continue // that it is not there is named already
		}
		if generated(data) {
			st.add(Finding{Entry: st.registers[file][0], File: file, What: "a file a generator wrote is registered, and is never hashed"})
			continue
		}
		sum := sha256.Sum256(data)
		st.hashes[file] = hex.EncodeToString(sum[:])
	}
	st.report.Registered = len(st.hashes)
	st.report.Rows = len(rowsOf(st.entries))
}

// compareSnapshots reads the two files against what the catalogue gives: each registered file against the hash the
// snapshot holds, and the scanner findings byte for byte.
func (st *state) compareSnapshots(ctx context.Context) {
	snapshot := st.t.read(ctx, hashesFile)
	var held map[string]string
	switch {
	case snapshot == nil:
		st.add(Finding{File: hashesFile, What: "is not there; write it with go tool scenario update"})
	case json.Unmarshal(snapshot, &held) != nil:
		st.add(Finding{File: hashesFile, What: "is not what update writes; write it with go tool scenario update"})
	default:
		for _, file := range slices.Sorted(maps.Keys(st.hashes)) {
			want := st.hashes[file]
			got, was := held[file]
			switch {
			case !was:
				st.add(Finding{Entry: st.registers[file][0], File: file, What: "is not in tests/expected-hashes.json"})
			case got != want:
				st.add(Finding{Entry: st.registers[file][0], File: file, What: fmt.Sprintf("changed: tests/expected-hashes.json holds %s, the file hashes to %s", short(got), short(want))})
			}
		}
		for _, file := range slices.Sorted(maps.Keys(held)) {
			if _, is := st.hashes[file]; !is {
				st.add(Finding{File: hashesFile, What: fmt.Sprintf("lists %s, which the catalogue no longer registers", file)})
			}
		}
	}
	written := st.t.read(ctx, findingsFile)
	if !bytes.Equal(written, findingsText(st.entries)) {
		if written == nil {
			st.add(Finding{File: findingsFile, What: "is not there; write it with go tool scenario update"})
		} else {
			st.add(Finding{File: findingsFile, What: "is not what the catalogue gives; write it with go tool scenario update"})
		}
	}
}

// short names a hash as a person reads it: its first twelve characters, and an ellipsis.
func short(hash string) string {
	if len(hash) <= 12 {
		return hash
	}
	return hash[:12] + "…"
}
