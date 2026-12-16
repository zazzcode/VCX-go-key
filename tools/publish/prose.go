// key-only: tools/publish/prose.go

package main

import (
	"encoding/json"
	"fmt"
	"maps"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// The files of the tree the sixth rule reads beside the four prose files of application/: the schema, for every field
// of it, and the two lists of routes.
var (
	schemaFiles = [...]string{"gql/schema.graphql", "gql/go-only.graphql"}
	routeFiles  = [...]string{"gql/go-only-routes.txt", "gql/vcx-nestjs.routes.json"}
)

// A treeFacts is what the check keeps of the tree for the prose files (000a D-13, rule 6): every path in it, and the
// fields and the routes the tree itself names.
type treeFacts struct {
	Paths  map[string]bool // every file and every directory, from the root
	Fields []string        // of the schema the tree holds
	Routes []string        // of the two lists of routes the tree holds
}

var (
	reSchemaBlock = regexp.MustCompile(`^(?:extend\s+)?(?:type|input|interface)\s`)
	reSchemaField = regexp.MustCompile(`^([A-Za-z_][A-Za-z0-9_]*)\s*(\([^)]*\))?\s*:`)
	reRouteLine   = regexp.MustCompile(`^[A-Z]+ +(/\S*)$`)
)

// readTreeFacts reads what the tree names itself: its paths, the fields of its schema and the routes of its two lists.
// A list that cannot be read is one error naming the file and the line.
func readTreeFacts(paths []string, files map[string][]byte) (treeFacts, error) {
	facts := treeFacts{Paths: map[string]bool{}}
	for _, p := range paths {
		facts.Paths[p] = true
		for dir := path.Dir(p); dir != "." && dir != "/"; dir = path.Dir(dir) {
			facts.Paths[dir] = true
		}
	}
	for _, f := range schemaFiles {
		if data, held := files[f]; held {
			facts.Fields = append(facts.Fields, schemaFields(data)...)
		}
	}
	if data, held := files[routeFiles[0]]; held {
		for i, line := range strings.Split(string(data), "\n") {
			line = strings.TrimSpace(line)
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			m := reRouteLine.FindStringSubmatch(line)
			if m == nil {
				return facts, fmt.Errorf("%s:%d: a line that is neither a route nor a comment", routeFiles[0], i+1)
			}
			facts.Routes = append(facts.Routes, strings.TrimSuffix(m[1], "*"))
		}
	}
	if data, held := files[routeFiles[1]]; held {
		var list struct {
			Routes []struct {
				Method string `json:"method"`
				Path   string `json:"path"`
			} `json:"routes"`
		}
		if err := json.Unmarshal(data, &list); err != nil {
			return facts, fmt.Errorf("%s:1: not the list of routes the tool expects: %w", routeFiles[1], err)
		}
		for _, r := range list.Routes {
			facts.Routes = append(facts.Routes, strings.TrimSuffix(r.Path, "*"))
		}
	}
	return facts, nil
}

// schemaFields lists the fields of a schema written in GraphQL's own language: of each type, each input and each
// interface, a description between three quotes left aside.
func schemaFields(data []byte) []string {
	var fields []string
	inBlock, quoted := false, false
	for _, line := range strings.Split(string(data), "\n") {
		s := strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(s, `"""`):
			quoted = !quoted
		case quoted, strings.HasPrefix(s, "#"):
		case reSchemaBlock.MatchString(s):
			inBlock = true
		case s == "}":
			inBlock = false
		case inBlock:
			if m := reSchemaField.FindStringSubmatch(s); m != nil {
				fields = append(fields, m[1])
			}
		}
	}
	return fields
}

var (
	rePathToken  = regexp.MustCompile(`[A-Za-z0-9_.][A-Za-z0-9_.@+-]*(?:/[A-Za-z0-9_.@+-]+)+/?`)
	reRouteToken = regexp.MustCompile(`(^|[^A-Za-z0-9_.~:-])((?:/[A-Za-z0-9_.~{}@+-]+)+/?)`)
	reCodeSpan   = regexp.MustCompile("(^|[^`])`([^`]+)`")
	reMixedCase  = regexp.MustCompile(`[a-z][A-Z]`)
)

// checkProse reads the four prose files of application/ by the sixth rule (000a D-13, D-18). The README may name no
// path of the published tree, no route of the application and no field of its schema, and its list of weaknesses must
// be the catalogue's, class for class and count for count. AGENTS.md, SECURITY.md and docs/setup-and-testing.md name no
// weakness at all, and so may name no file of a sink, no weak operation, and no route and no field of an operation that
// carries a row: another path they may name, to say how the application is built, started and tested.
func checkProse(prose map[string][]byte, tree treeFacts, key Key) []Finding {
	var findings []Finding
	sinkFiles, weak := map[string]bool{}, []string{}
	for _, e := range key.Entries {
		if file, function := sourceOf(e.Source); e.active() && file != "" {
			sinkFiles[file] = true
			if function != "" {
				weak = append(weak, Function{Name: function}.Func())
			}
		}
	}
	var allRoutes, rowRoutes, allFields, rowFields []string
	for _, op := range key.Operations {
		if op.Path {
			allRoutes = append(allRoutes, op.Name)
		} else {
			allFields = append(allFields, op.Name)
		}
		if op.Row {
			if op.Path {
				rowRoutes = append(rowRoutes, op.Name)
			} else {
				rowFields = append(rowFields, op.Name)
			}
		}
	}
	allRoutes, allFields = append(allRoutes, tree.Routes...), append(allFields, tree.Fields...)
	for _, file := range slices.Sorted(maps.Keys(prose)) {
		routes, fields, routeRule, fieldRule := rowRoutes, rowFields, "prose-route", "prose-field"
		if file == readmeFile {
			routes, fields, routeRule, fieldRule = allRoutes, allFields, "readme-route", "readme-field"
		}
		for i, line := range linesOf(prose[file]) {
			n := i + 1
			for _, p := range pathTokens(line) {
				switch {
				case file == readmeFile && tree.Paths[p]:
					findings = append(findings, Finding{Rule: "readme-path", File: file, Line: n, Message: "names the path " + p + " of the published tree"})
				case file != readmeFile && sinkFiles[p]:
					findings = append(findings, Finding{Rule: "prose-sink-path", File: file, Line: n, Message: "names " + p + ", the file of a sink"})
				}
			}
			if file != readmeFile {
				for _, name := range weak {
					if namesInProse(line, name) {
						findings = append(findings, Finding{Rule: "prose-weak-operation", File: file, Line: n, Message: "names the operation " + name + ", which is weak"})
					}
				}
			}
			for _, p := range routeTokens(line) {
				if r, ok := routeNamed(p, routes); ok {
					findings = append(findings, Finding{Rule: routeRule, File: file, Line: n, Message: "names the route " + r})
				}
			}
			for _, name := range fields {
				if namesInProse(line, name) {
					findings = append(findings, Finding{Rule: fieldRule, File: file, Line: n, Message: "names the field " + name})
				}
			}
		}
	}
	return append(findings, checkWeaknesses(prose[readmeFile], key.Entries)...)
}

// linesOf splits a file's text into its lines, without their ends.
func linesOf(data []byte) []string {
	out := strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
	for i, line := range out {
		out[i] = strings.TrimSuffix(line, "\r")
	}
	return out
}

// pathTokens lists the paths a line of prose names: each run of path characters with a bar in it, of at least two
// components. A name of one component, a module's directory or a file of the root, is not read as a path: it says what
// the application is made of and not where anything is in it.
func pathTokens(line string) []string {
	var out []string
	for _, m := range rePathToken.FindAllString(line, -1) {
		p := strings.TrimSuffix(m, "/")
		p = strings.TrimLeft(strings.TrimPrefix(p, "./"), "/")
		if strings.Contains(p, "/") {
			out = append(out, p)
		}
	}
	return out
}

// routeTokens lists the paths of the routes a line of prose names: each path that stands on its own, a method before
// it or none.
func routeTokens(line string) []string {
	var out []string
	for _, m := range reRouteToken.FindAllStringSubmatch(line, -1) {
		p := strings.TrimRight(m[2], ".,;:")
		if out == nil || out[len(out)-1] != p {
			out = append(out, p)
		}
	}
	return out
}

// routeNamed says whether a path written in prose is one of the routes, and which: the same path, a path under one the
// table writes with a bar at its end, or one whose segments in braces take any segment.
func routeNamed(p string, routes []string) (string, bool) {
	want := strings.Split(strings.Trim(p, "/"), "/")
	for _, r := range routes {
		route := strings.TrimSuffix(r, "/")
		if route == "" {
			continue
		}
		have := strings.Split(strings.Trim(route, "/"), "/")
		if len(want) != len(have) && !(strings.HasSuffix(r, "/") && len(want) >= len(have)) {
			continue
		}
		same := true
		for i, seg := range have {
			if seg != want[i] && !(strings.HasPrefix(seg, "{") && strings.HasSuffix(seg, "}")) {
				same = false
				break
			}
		}
		if same {
			return r, true
		}
	}
	return "", false
}

// namesInProse says whether a line of prose names a name: by a word of mixed case anywhere, which prose does not write,
// or in a code span, whole or with what follows a field in GraphQL after it: its arguments, its type or a selection set.
// A name of one case in plain words is not read as named: it is a word of the language as much as of the schema, and is
// the reviewer's to find.
func namesInProse(line, name string) bool {
	if reMixedCase.MatchString(name) && hasWord(line, name) {
		return true
	}
	for _, m := range reCodeSpan.FindAllStringSubmatch(line, -1) {
		code := strings.TrimSpace(m[2])
		if strings.HasPrefix(code, "(") {
			if _, rest, ok := strings.Cut(code, ")."); ok {
				code = rest
			}
		}
		if code == name {
			return true
		}
		for _, after := range []string{"(", ":", "{", " "} {
			if strings.HasPrefix(code, name+after) {
				return true
			}
		}
	}
	return false
}

// hasWord says whether name stands in the line as a whole word.
func hasWord(line, name string) bool {
	for at := 0; ; {
		i := strings.Index(line[at:], name)
		if i < 0 {
			return false
		}
		i += at
		if (i == 0 || !isWordByte(line[i-1])) && (i+len(name) == len(line) || !isWordByte(line[i+len(name)])) {
			return true
		}
		at = i + 1
	}
}

// isWordByte says whether b continues a word: a letter, a digit or an underscore.
func isWordByte(b byte) bool {
	return 'a' <= b && b <= 'z' || 'A' <= b && b <= 'Z' || '0' <= b && b <= '9' || b == '_'
}

var (
	reWeakness = regexp.MustCompile(`^- ([^,]+), ((?:CWE-[0-9]+(?:, )?)+): ([0-9]+) scenarios?$`)
	reCounted  = regexp.MustCompile(`^- [^,]+: [0-9]+ scenarios?$`)
	reCWE      = regexp.MustCompile(`\bCWE-[0-9]+\b`)
)

// checkWeaknesses reads the README's list of weaknesses against the catalogue, class for class and count for count
// (000a D-18). A line of the README that holds a CWE, or a list item that counts scenarios, names a weakness; each must
// be as the list is rendered, a class, its CWEs and its count, and each class the catalogue holds must be named once.
func checkWeaknesses(readme []byte, entries []catalogEntry) []Finding {
	groups, err := groupWeaknesses(entries)
	if err != nil {
		return []Finding{{Rule: "readme-weakness", File: readmeFile, Line: 1, Message: "its list cannot be compared with the catalogue: " + err.Error()}}
	}
	held := map[string]weaknessGroup{}
	seen := map[string]bool{}
	for _, g := range groups {
		held[g.Class] = g
	}
	var findings []Finding
	for i, line := range linesOf(readme) {
		line = strings.TrimSpace(line)
		if !reCWE.MatchString(line) && !reCounted.MatchString(line) {
			continue
		}
		n := i + 1
		m := reWeakness.FindStringSubmatch(line)
		if m == nil {
			findings = append(findings, Finding{Rule: "readme-weakness", File: readmeFile, Line: n, Message: fmt.Sprintf("names a weakness as %q, and not as the list writes one: a class, its CWEs and a count", line)})
			continue
		}
		g, ok := held[m[1]]
		switch {
		case !ok:
			findings = append(findings, Finding{Rule: "readme-weakness", File: readmeFile, Line: n, Message: fmt.Sprintf("names the weakness %q, which the catalogue does not hold", m[1])})
		case seen[m[1]]:
			findings = append(findings, Finding{Rule: "readme-weakness", File: readmeFile, Line: n, Message: fmt.Sprintf("names the weakness %q a second time", m[1])})
		default:
			seen[m[1]] = true
			if want := strings.Join(g.CWEs, ", "); m[2] != want {
				findings = append(findings, Finding{Rule: "readme-weakness", File: readmeFile, Line: n, Message: fmt.Sprintf("gives %q the CWEs %s, where the catalogue gives it %s", m[1], m[2], want)})
			}
			if m[3] != strconv.Itoa(g.Count) {
				findings = append(findings, Finding{Rule: "readme-weakness", File: readmeFile, Line: n, Message: fmt.Sprintf("counts %s scenarios for %q, where the catalogue holds %s", m[3], m[1], strconv.Itoa(g.Count))})
			}
		}
	}
	for _, g := range groups {
		if !seen[g.Class] {
			findings = append(findings, Finding{Rule: "readme-weakness", File: readmeFile, Line: 1, Message: fmt.Sprintf("does not name %q, which the catalogue holds: %s, %s scenarios", g.Class, strings.Join(g.CWEs, ", "), strconv.Itoa(g.Count))})
		}
	}
	return findings
}
