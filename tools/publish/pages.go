// key-only: tools/publish/pages.go

package main

import (
	"fmt"
	"regexp"
	"strings"
)

// A table is one Markdown table of a page: the cells of its header, and the cells of each row under it, with the line
// each stands on.
type table struct {
	cells []string   // the header's cells
	rows  [][]string // each row's cells
	lines []int      // the line of each row
}

// tables lists the tables of a page: a header of cells, a line of dashes under it, and the rows that follow.
func tables(text string) []table {
	lines := strings.Split(text, "\n")
	var out []table
	for i := 0; i+1 < len(lines); i++ {
		head := cellsOf(lines[i])
		if len(head) == 0 || !isRule(cellsOf(lines[i+1])) {
			continue
		}
		t := table{cells: head}
		for i += 2; i < len(lines) && strings.HasPrefix(strings.TrimSpace(lines[i]), "|"); i++ {
			t.rows = append(t.rows, cellsOf(lines[i]))
			t.lines = append(t.lines, i+1)
		}
		i--
		out = append(out, t)
	}
	return out
}

// isRule says whether cells are a table's line of dashes under its header.
func isRule(cells []string) bool {
	if len(cells) == 0 {
		return false
	}
	for _, c := range cells {
		if strings.Trim(c, "-: ") == "" {
			continue
		}
		if !strings.HasPrefix(strings.TrimSpace(c), "-") {
			return false
		}
	}
	return true
}

// cellsOf splits a row of a table into its cells, trimmed: on each bar that no backslash escapes, with the bars at the
// two ends left out. It answers nil for a line that is no row.
func cellsOf(line string) []string {
	line = strings.TrimSpace(line)
	if !strings.HasPrefix(line, "|") {
		return nil
	}
	var cells []string
	start := 1
	for i := 1; i <= len(line); i++ {
		if i < len(line) && !(line[i] == '|' && line[i-1] != '\\') {
			continue
		}
		cell := strings.TrimSpace(line[start:i])
		if i == len(line) && cell == "" {
			break // the bar at the end
		}
		cells = append(cells, strings.ReplaceAll(cell, `\|`, `|`))
		start = i + 1
	}
	return cells
}

// at is where a header names a cell by the word it begins with, and -1 when it does not.
func (t table) at(word string) int {
	for i, c := range t.cells {
		if strings.HasPrefix(c, word) {
			return i
		}
	}
	return -1
}

// readCounterparts reads the functions the Counterparts cells of a map page name, from its table of rows: the one whose
// header names ID, Sink and Counterparts (000a D-13, rule 8).
func readCounterparts(page, text string) ([]Counterpart, error) {
	for _, t := range tables(text) {
		if t.at("ID") != 0 || t.at("Sink") < 0 || t.at("Counterparts") < 0 {
			continue
		}
		var out []Counterpart
		for i, row := range t.rows {
			if len(row) != len(t.cells) {
				return nil, pageError(page, t.lines[i], "a row of %d cells under a header of %d", len(row), len(t.cells))
			}
			found, err := counterpartsIn(row[t.at("Counterparts")])
			if err != nil {
				return nil, pageError(page, t.lines[i], "%v", err)
			}
			for _, f := range found {
				out = append(out, Counterpart{Function: f, Page: page, Line: t.lines[i]})
			}
		}
		return out, nil
	}
	return nil, pageError(page, 1, "no table whose header names ID, Sink and Counterparts")
}

var (
	reQuoted = regexp.MustCompile("`([^`]+)`")
	// reKeyFile is a file of the key as a cell writes it: a path from the root whose last part is a file's name.
	reKeyFile = regexp.MustCompile(`^[\w.-]+(?:/.+)*/[\w.-]+\.[A-Za-z0-9]+$`)
	// reFunction is a function as a cell writes its name: `Name`, `(*Type).Method`, `Type.Method`.
	reFunction   = regexp.MustCompile(`^(?:\(\*?[A-Za-z_][A-Za-z0-9_]*\)\.)?[A-Za-z_][A-Za-z0-9_]*(?:\.[A-Za-z_][A-Za-z0-9_]*)*$`)
	reMiddleDot  = regexp.MustCompile(`^[ ·]*$`)
	reSeparators = regexp.MustCompile(`^[\s,;]*(?:(?:→|and)[\s,;]*)*$`)
)

// counterpartsIn reads the functions a Counterparts cell names. A cell writes a file and its function over a middle
// dot, `file` · `(*Type).Method`, then a bare function of the same file after a separator, and prose. A token in
// backticks is a function of the file named before it when nothing stands between them but a middle dot and blanks or,
// after a function of that file, but a separator; every other token in backticks is prose and is left alone. A file
// named with no function after it cannot be read, and neither can a token that is no function where one is looked for.
func counterpartsIn(cell string) ([]Function, error) {
	var out []Function
	file, named, end := "", false, 0
	for _, m := range reQuoted.FindAllStringSubmatchIndex(cell, -1) {
		between, quoted := cell[end:m[0]], cell[m[2]:m[3]]
		end = m[1]
		switch {
		case reKeyFile.MatchString(quoted):
			if file != "" && !named {
				return nil, fmt.Errorf("the file %s is named with no function after it", file)
			}
			file, named = quoted, false
		case file == "": // prose before any file is named
		case !named && reMiddleDot.MatchString(between), named && reSeparators.MatchString(between):
			if !reFunction.MatchString(quoted) {
				return nil, fmt.Errorf("after the file %s, %q is no function", file, quoted)
			}
			out = append(out, Function{File: file, Name: quoted})
			named = true
		}
	}
	if file != "" && !named {
		return nil, fmt.Errorf("the file %s is named with no function after it", file)
	}
	return out, nil
}

// readOperations reads what the operation tables of a service specification name: each table whose header begins with
// Operation or Route and names Scenario. The first cell of a row names a route, when a method stands before its path,
// and otherwise a GraphQL field, the name before its arguments and its type; the row carries a scenario when its
// Scenario cell is filled (000a D-13, rule 6).
func readOperations(page, text string) ([]Operation, error) {
	var out []Operation
	read := 0
	for _, t := range tables(text) {
		if t.cells[0] != "Operation" && t.cells[0] != "Route" {
			continue
		}
		scenario := t.at("Scenario")
		if scenario < 0 {
			continue
		}
		read++
		for i, row := range t.rows {
			if len(row) != len(t.cells) {
				return nil, pageError(page, t.lines[i], "a row of %d cells under a header of %d", len(row), len(t.cells))
			}
			op, err := operationIn(row[0])
			if err != nil {
				return nil, pageError(page, t.lines[i], "%v", err)
			}
			op.Row, op.Page, op.Line = row[scenario] != "", page, t.lines[i]
			out = append(out, op)
		}
	}
	if read == 0 {
		return nil, pageError(page, 1, "no table whose header begins with Operation or Route and names Scenario")
	}
	return out, nil
}

var (
	reMethod = regexp.MustCompile(`^[A-Z]+ +(/.*)$`)
	reField  = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
)

// operationIn reads what the first cell of a row names: the first token in backticks. A method before a path makes a
// route, by its path alone, with what follows a question mark left out; anything else is a GraphQL field, by its name
// alone: its type's name before it, its arguments and its type are left out.
func operationIn(cell string) (Operation, error) {
	quoted := reQuoted.FindStringSubmatch(cell)
	if quoted == nil {
		return Operation{}, fmt.Errorf("the cell %q names no route and no field in backticks", cell)
	}
	if m := reMethod.FindStringSubmatch(quoted[1]); m != nil {
		p := strings.TrimSuffix(strings.SplitN(m[1], "?", 2)[0], "*")
		return Operation{Name: p, Path: true}, nil
	}
	name, _, _ := strings.Cut(quoted[1], "(")
	name, _, _ = strings.Cut(name, ":")
	name = name[strings.LastIndex(name, ".")+1:]
	if !reField.MatchString(name) {
		return Operation{}, fmt.Errorf("the cell %q names no field", cell)
	}
	return Operation{Name: name}, nil
}
