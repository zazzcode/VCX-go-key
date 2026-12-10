// key-only: tools/audit/rows.go

package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
)

// A message is one object of what govulncheck writes with -json, a stream of objects each of one kind. The findings
// alone are read: each names an advisory, the version that fixes it, and a trace whose first frame is the vulnerable
// module, with its package and, when the vulnerable symbol is called, the function. The other kinds, the configuration,
// the advisories' texts, the progress and the list of modules, carry what the reduction keeps nothing of.
type message struct {
	Finding *struct {
		Advisory string `json:"osv"`
		Fixed    string `json:"fixed_version"`
		Trace    []struct {
			Module   string `json:"module"`
			Version  string `json:"version"`
			Package  string `json:"package"`
			Function string `json:"function"`
		} `json:"trace"`
	} `json:"finding"`
}

// reduce reads one module's answer into its rows: one for each dependency's module and advisory, with the highest
// reachability any finding of it has, ordered by module and then by advisory. The standard library's versions are
// written as the Go version. Nothing of a platform is kept: no file and no position. An answer that is not the tool's
// JSON, or where the tool wrote nothing, is an error.
func reduce(answer []byte) ([]Row, error) {
	decoder := json.NewDecoder(bytes.NewReader(answer))
	best := map[string]*Row{}
	messages := 0
	for {
		var one message
		err := decoder.Decode(&one)
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("govulncheck wrote what is not its JSON: %w", err)
		}
		messages++
		finding := one.Finding
		if finding == nil || len(finding.Trace) == 0 || finding.Trace[0].Module == "" || finding.Advisory == "" {
			continue
		}
		first := finding.Trace[0]
		row := best[first.Module+"\x00"+finding.Advisory]
		if row == nil {
			row = &Row{Module: first.Module, Version: goVersion(first.Module, first.Version), Advisory: finding.Advisory, Fixed: goVersion(first.Module, finding.Fixed)}
			best[first.Module+"\x00"+finding.Advisory] = row
		}
		if level := reach(first); rank(level) > rank(row.Reachability) {
			row.Reachability = level
		}
	}
	if messages == 0 {
		return nil, errors.New("govulncheck wrote nothing")
	}
	rows := make([]Row, 0, len(best))
	for _, row := range best {
		rows = append(rows, *row)
	}
	slices.SortFunc(rows, func(a, b Row) int {
		if a.Module != b.Module {
			return strings.Compare(a.Module, b.Module)
		}
		return strings.Compare(a.Advisory, b.Advisory)
	})
	return rows, nil
}

// reach is the reachability of a finding's first frame: called when it names the function, imported when it names the
// package alone, required when it names the module alone.
func reach(frame struct {
	Module   string `json:"module"`
	Version  string `json:"version"`
	Package  string `json:"package"`
	Function string `json:"function"`
}) string {
	switch {
	case frame.Function != "":
		return called
	case frame.Package != "":
		return imported
	}
	return required
}

// rank orders the reachabilities, the least first; one that is none of them is less than the least.
func rank(level string) int {
	switch level {
	case required:
		return 1
	case imported:
		return 2
	case called:
		return 3
	}
	return 0
}

// goVersion writes a version of the standard library as the Go version: go1.27.3, and go1.27.4 for the one that fixes it.
func goVersion(module, version string) string {
	if module == standard && strings.HasPrefix(version, "v") {
		return "go" + strings.TrimPrefix(version, "v")
	}
	return version
}

// rowKey is what makes a row the row it is in a module of the repository: the dependency's module and the advisory.
func rowKey(row Row) string {
	return row.Module + "\x00" + row.Advisory
}

// written encodes the snapshot as the file holds it: indented by two spaces, a newline at the end.
func written(snapshot *Snapshot) []byte {
	var b bytes.Buffer
	encoder := json.NewEncoder(&b)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(snapshot); err != nil {
		panic("audit: a snapshot that cannot be encoded: " + err.Error())
	}
	return b.Bytes()
}
