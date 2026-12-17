// key-only: tools/scenario/switches.go

package main

import (
	"bytes"
	"context"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/zazzcode/VCX-go/internal/launcher/marks"
)

// readSwitches reads the switch lines and the sites of the active entries (001a D-9). The count: exactly one switch line in
// each start of the lab, the files marks.Roots names, and none in any other file the publication keeps; the fixtures of the
// tools' own tests stand in files only the key keeps, which the publication does not keep. Then, for each active entry: each
// file of its sites is there, is a file only the key keeps whose marker names its own path, and holds the entry's ID as a
// whole word; and the entry's ID is written in a file the publication keeps on a sink marker of its own, or on a lint ignore
// over a sink line of its own, and nowhere else. That the sink's file holds the marker on a line is read by readEntries.
//
// A line is read as text, one physical line without its end, as the publication reads a file: the count and the step that
// drops the line read the same line, and one inside a string of a Go file is one to both.
func (st *state) readSwitches(ctx context.Context) {
	st.countSwitchLines(ctx)
	ids := make([]string, 0, len(st.actives))
	for _, e := range st.actives {
		st.readSites(ctx, e)
		ids = append(ids, e.ID)
	}
	if len(ids) > 0 {
		st.readIDs(ctx, ids)
	}
}

// countSwitchLines reads every file git tracks that the publication keeps, and counts the switch lines of each: a start of
// the lab holds exactly one; any other file holds none. A start that is not tracked, or that the publication does not keep,
// is named by its file.
func (st *state) countSwitchLines(ctx context.Context) {
	starts := map[string]bool{}
	for _, file := range marks.Roots {
		starts[file] = true
	}
	for _, file := range st.t.tracked {
		data := st.t.read(ctx, file)
		if data == nil || !marks.Kept(file, firstLine(data)) {
			continue
		}
		var found []int // the lines that hold a switch line
		if bytes.Contains(data, []byte("//switch")) {
			for i, line := range linesOf(data) {
				if marks.IsSwitch(line) {
					found = append(found, i+1)
				}
			}
		}
		st.report.Switches += len(found)
		if !starts[file] {
			for _, line := range found {
				st.add(Finding{File: file, Line: line, What: "holds a switch line and is not a start of the lab"})
			}
			continue
		}
		delete(starts, file)
		switch {
		case len(found) == 1:
		case len(found) == 0:
			st.add(Finding{File: file, What: "is a start of the lab and holds no switch line, where exactly one was expected"})
		default:
			st.add(Finding{File: file, Line: found[1], What: fmt.Sprintf("is a start of the lab and holds %d switch lines, on lines %s, where exactly one was expected", len(found), joinNumbers(found))})
		}
	}
	for _, file := range slices.Sorted(maps.Keys(starts)) {
		what := "is a start of the lab and is not a file git tracks"
		if st.t.read(ctx, file) != nil {
			what = "is a start of the lab and is not a file the publication keeps"
		}
		st.add(Finding{File: file, What: what})
	}
}

// readSites reads each site of an active entry: the file is there; it is a file only the key keeps, whose first line is the
// marker naming its own path; and it holds the entry's ID as a whole word, in any case as the ID is read.
func (st *state) readSites(ctx context.Context, e *entry) {
	for _, file := range e.Sites {
		data := st.t.read(ctx, file)
		if data == nil {
			st.add(Finding{Entry: e.ID, File: file, What: "sites names a file that is not there"})
			continue
		}
		named, is := marks.ParseKeyOnlyFirstLine(firstLine(data))
		switch {
		case !is:
			st.add(Finding{Entry: e.ID, File: file, What: "is a site of the entry and is not a file only the key keeps: its first line is not the key-only marker"})
			continue
		case named != file:
			st.add(Finding{Entry: e.ID, File: file, What: fmt.Sprintf("is a site of the entry and its key-only marker names %q, and not the file", named)})
		}
		if !holdsID(string(data), e.ID) {
			st.add(Finding{Entry: e.ID, File: file, What: "is a site of the entry and holds its ID nowhere as a whole word"})
		}
	}
}

// holdsID says whether text holds the ID as a whole word: as a token shaped like a catalogue ID, in any case, with no letter
// or digit touching it.
func holdsID(text, id string) bool {
	for _, token := range marks.IDTokens(text) {
		if strings.EqualFold(token, id) {
			return true
		}
	}
	return false
}

// readIDs reads every tracked file the publication keeps for the IDs it is given: each is written on a sink marker of its
// own, or on a lint ignore over a sink line of its own, and nowhere else (001a D-8). A token in another case is read too,
// as the publication reads one. In a file only the key keeps an ID may be written anywhere.
func (st *state) readIDs(ctx context.Context, ids []string) {
	quoted := make([]string, len(ids))
	known := map[string]bool{}
	for i, id := range ids {
		quoted[i] = regexp.QuoteMeta(id)
		known[id] = true
	}
	any := regexp.MustCompile(`(?i)(?:` + strings.Join(quoted, "|") + `)`)
	for _, file := range st.t.trackedKept(ctx) {
		data := st.t.read(ctx, file)
		if !any.Match(data) {
			continue
		}
		lines := linesOf(data)
		for i, line := range lines {
			for _, token := range marks.IDTokens(line) {
				id := strings.ToUpper(token)
				if known[id] && !idPlaced(line, lines, i, id) {
					st.add(Finding{Entry: id, File: file, Line: i + 1, What: "the ID is written in a file the publication keeps, and not on a sink marker or a lint ignore over a sink"})
				}
			}
		}
	}
}

// idPlaced says whether the line is one of the two places an ID is written in a file the publication keeps: on a sink
// marker, or on a lint ignore over a sink line.
func idPlaced(line string, lines []string, i int, id string) bool {
	if found, _, ok := marks.Sink(line); ok && strings.ToUpper(found) == id {
		return true
	}
	if marks.IsLintIgnore(line) && i+1 < len(lines) {
		if found, _, ok := marks.Sink(lines[i+1]); ok && strings.ToUpper(found) == id {
			return true
		}
	}
	return false
}
