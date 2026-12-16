// key-only: tools/scenario/switches.go

package main

import (
	"bytes"
	"context"
	"fmt"
	"go/parser"
	"go/scanner"
	"go/token"
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/zazzcode/VCX-go/internal/launcher/marks"
)

// readSwitches counts the switch lines. For each active entry, each file of its sites holds as many as the sites name
// it, each directly under a live line, and no other tracked Go file holds one for it; and in a file the publication
// keeps, the entry's ID is written on a switch line of its own, on a sink marker of its own, or on a lint ignore over a
// sink line of its own, and nowhere else. A live line is one that holds code, a trailing comment notwithstanding; a
// switch line is read where it is a comment, and one inside a string of a Go file is text: the publication strips a file
// by its lines, so a fixture that holds one in a string is not counted.
func (st *state) readSwitches(ctx context.Context) {
	if len(st.actives) == 0 {
		return
	}
	wanted := map[string]map[string]int{} // for each active entry: for each file of its sites, how many switch lines it asks of the file
	for _, e := range st.actives {
		wanted[e.ID] = map[string]int{}
		for _, file := range e.Sites {
			wanted[e.ID][file]++
		}
	}
	found := map[string][]switchLine{} // for each active entry: where its switch lines are
	for _, file := range st.t.tracked {
		data := st.t.read(ctx, file)
		if data == nil || !strings.HasSuffix(file, ".go") || !bytes.Contains(data, []byte("//switch")) {
			continue
		}
		st.readGoSwitches(file, data, wanted, found)
	}
	for _, e := range st.actives {
		files := wanted[e.ID]
		for _, file := range slices.Sorted(maps.Keys(files)) {
			n := countIn(found[e.ID], file)
			switch {
			case n == files[file]:
			case n == 0:
				st.add(Finding{Entry: e.ID, File: file, What: "is a site of the entry and holds no switch line for it"})
			default:
				st.add(Finding{Entry: e.ID, File: file, What: fmt.Sprintf("is named %d time(s) by the sites of the entry and holds %d switch line(s) for it", files[file], n)})
			}
		}
		for _, s := range found[e.ID] {
			if _, is := files[s.file]; !is {
				st.add(Finding{Entry: e.ID, File: s.file, Line: s.line, What: "holds a switch line for the entry and is not one of its sites"})
			}
		}
	}
	ids := make([]string, 0, len(st.actives))
	for _, e := range st.actives {
		ids = append(ids, e.ID)
	}
	st.readIDs(ctx, ids)
}

// A switchLine is where a switch line of an active entry stands.
type switchLine struct {
	file string
	line int
}

// readGoSwitches reads the switch lines of a tracked Go file that holds the prefix.
func (st *state) readGoSwitches(file string, data []byte, wanted map[string]map[string]int, found map[string][]switchLine) {
	code, ok := st.codeLines(file, data)
	if !ok {
		return
	}
	lines := linesOf(data)
	for i, line := range lines {
		if !marks.IsCommentedSwitch(line) || code[i+1] {
			continue
		}
		id, _, is := marks.Switch(line)
		if !is {
			st.add(Finding{File: file, Line: i + 1, What: "a switch line that is neither //switch: <statement> nor //switch <ID>: <statement>"})
			continue
		}
		st.switches++
		if _, is := wanted[id]; !is {
			continue // the line of the pattern, which has no row
		}
		found[id] = append(found[id], switchLine{file: file, line: i + 1})
		if what, live := liveLine(lines, code, i); !live {
			st.add(Finding{Entry: id, File: file, Line: i + 1, What: "the switch line does not stand directly under a live line: " + what})
		}
	}
}

// codeLines gives the lines of a Go file that hold code, read with go/scanner: every line a token is on, from where
// it begins to where it ends, comments aside. A line that is blank or holds a comment alone is not one. Not ok when
// the file does not parse, which is named.
func (st *state) codeLines(file string, data []byte) (code map[int]bool, ok bool) {
	fset := token.NewFileSet()
	if _, err := parser.ParseFile(fset, file, data, parser.SkipObjectResolution); err != nil {
		st.add(Finding{File: file, What: "does not parse, so its switch lines are not counted: " + err.Error()})
		return nil, false
	}
	code = map[int]bool{}
	source := token.NewFileSet().AddFile(file, -1, len(data))
	var s scanner.Scanner
	s.Init(source, data, func(token.Position, string) {}, scanner.ScanComments)
	for {
		pos, tok, lit := s.Scan()
		if tok == token.EOF {
			return code, true
		}
		if tok == token.COMMENT || (tok == token.SEMICOLON && lit == "\n") {
			continue // the semicolon Go inserts is at the start of the comment that ends the line before it
		}
		for line := source.Position(pos).Line; line <= source.Position(pos+token.Pos(len(lit))).Line; line++ {
			code[line] = true
		}
	}
}

// liveLine says whether the line above the line at index i is a live line, one that holds code and so is neither blank
// nor a comment; when it is not, it says which of the two it is.
func liveLine(lines []string, code map[int]bool, i int) (what string, live bool) {
	switch {
	case i == 0:
		return "the switch line is the first line of the file", false
	case strings.TrimSpace(lines[i-1]) == "":
		return "the line above is blank", false
	case !code[i]:
		return "the line above is a comment", false
	}
	return "", true
}

// countIn says how many of the lines are in the file.
func countIn(lines []switchLine, file string) int {
	n := 0
	for _, s := range lines {
		if s.file == file {
			n++
		}
	}
	return n
}

// readIDs reads every tracked file the publication keeps for the IDs it is given: each is written on a switch line of
// its own, on a sink marker of its own, or on a lint ignore over a sink line of its own, and nowhere else. A token in
// another case is read too, as the publication reads one.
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
					st.add(Finding{Entry: id, File: file, Line: i + 1, What: "the ID is written in a file the publication keeps, and not on a switch line, a sink marker or a lint ignore over a sink"})
				}
			}
		}
	}
}

// idPlaced says whether the line is one of the three places an ID is written in a file the publication keeps.
func idPlaced(line string, lines []string, i int, id string) bool {
	if found, _, ok := marks.Switch(line); ok && found == id {
		return true
	}
	if marks.IsCommentedSwitch(line) && strings.Contains(strings.ToUpper(line), id) {
		return true // a switch line that is not well formed is named by the count, and is removed as any other
	}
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
