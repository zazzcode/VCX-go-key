// key-only: internal/launcher/marks/paths.go

package marks

import (
	"path"
	"strings"
)

// ApplicationFiles are the six files of VCX-go that live under application/ in the key and replace the key's own root
// files in the published tree (000a D-14).
var ApplicationFiles = []string{
	"README.md",
	"AGENTS.md",
	"SECURITY.md",
	"LICENSE",
	".github/workflows/ci.yml",
	"docs/setup-and-testing.md",
}

// A droppedDirectory is a directory of the key that make removes whole before any file inside it is read (000a D-15's
// second table, and application/ and .github/, whose files are written at their paths in the published tree).
type droppedDirectory struct {
	path string // from the repository's root
	// countedAs is how make's summary counts the files dropped under it.
	countedAs string
	// refusedWhole says whether the published tree may hold nothing under it. Under .github/ the application's own
	// workflow stands, and each other file there is refused by CheckForbiddenPath.
	refusedWhole bool
}

// droppedDirectories is read by make, which drops each, and by the check, which refuses each it must: one list, so the
// two cannot drift.
var droppedDirectories = []droppedDirectory{
	{path: ".zazz", countedAs: "path:.zazz/", refusedWhole: true},
	{path: ".agents", countedAs: "path:.agents/", refusedWhole: true},
	{path: ".zcode", countedAs: "path:.zcode/", refusedWhole: true},
	{path: "catalog", countedAs: "path:catalog/", refusedWhole: true},
	{path: ".github", countedAs: "path:.github/", refusedWhole: false},
	{path: "application", countedAs: "application", refusedWhole: true},
	{path: "docs/vulnerabilities", countedAs: "path:docs/vulnerabilities/", refusedWhole: true},
}

// under says whether relPath is the directory dir or lies under it.
func under(relPath, dir string) bool {
	return relPath == dir || strings.HasPrefix(relPath, dir+"/")
}

// DropReason returns the rule name if relPath (slash-separated, repo-relative) is dropped by path during make, or ""
// if it is kept for inspection.
func DropReason(relPath string) string {
	relPath = path.Clean(relPath)
	for _, d := range droppedDirectories {
		if under(relPath, d.path) {
			return d.countedAs
		}
	}
	switch {
	case isExpectedFindingsSnapshot(relPath):
		return "path:tests/expected-*.json"
	case isScenarioCollection(relPath):
		return "path:postman/<service>/scenarios collection"
	}
	return ""
}

// isExpectedFindingsSnapshot says whether relPath is one of the generated expected-finding snapshots (000a D-15).
func isExpectedFindingsSnapshot(relPath string) bool {
	return strings.HasPrefix(relPath, "tests/expected-") && strings.HasSuffix(relPath, ".json")
}

// isScenarioCollection says whether relPath is a service's collection of the exploit requests (000a D-15): postman/<service>/
// VCX-go.<service>.scenarios.postman_collection.json. The service's other collection, of functional requests, is published.
func isScenarioCollection(relPath string) bool {
	parts := strings.Split(relPath, "/")
	return len(parts) == 3 && parts[0] == "postman" && parts[2] == "VCX-go."+parts[1]+".scenarios.postman_collection.json"
}

// ForbiddenDirectory names a folder the published tree must not hold at all: the key's working material (000a D-15's
// second table) and the folder of the application's own files, which is written at its files' paths and never as a folder.
func ForbiddenDirectory(relPath string) string {
	relPath = path.Clean(relPath)
	for _, d := range droppedDirectories {
		if d.refusedWhole && under(relPath, d.path) {
			return "a folder of the key's own, dropped whole: " + d.path + "/"
		}
	}
	return ""
}

// CheckForbiddenPath names a file the published tree must not hold: anything in a forbidden folder; anything under
// .github/ but the application's own workflow, since the key's are written over; an expected-finding snapshot; and a
// service's scenario collection, the exploit requests.
func CheckForbiddenPath(relPath string) string {
	relPath = path.Clean(relPath)
	if reason := ForbiddenDirectory(relPath); reason != "" {
		return reason
	}
	if strings.HasPrefix(relPath, ".github/") && relPath != ".github/workflows/ci.yml" {
		return "a file under .github/ that is not the application's own workflow"
	}
	switch {
	case isExpectedFindingsSnapshot(relPath):
		return "an expected-finding snapshot"
	case isScenarioCollection(relPath):
		return "a service's scenario collection, the exploit requests"
	}
	return ""
}

// ParseKeyOnlyFirstLine inspects line 1 of a file. If it begins with a key-only marker (000a D-5), it returns
// (namedPath, true). Exact valid forms:
//   - // key-only: <path>
//   - # key-only: <path>
//   - <!-- key-only: <path> -->
func ParseKeyOnlyFirstLine(line string) (namedPath string, isMarker bool) {
	line = strings.TrimSuffix(line, "\r")
	switch {
	case strings.HasPrefix(line, "// key-only: "):
		return strings.TrimSpace(strings.TrimPrefix(line, "// key-only: ")), true
	case strings.HasPrefix(line, "# key-only: "):
		return strings.TrimSpace(strings.TrimPrefix(line, "# key-only: ")), true
	case strings.HasPrefix(line, "<!-- key-only: ") && strings.HasSuffix(line, " -->"):
		inner := strings.TrimPrefix(line, "<!-- key-only: ")
		inner = strings.TrimSuffix(inner, " -->")
		return strings.TrimSpace(inner), true
	default:
		// Also catch malformed markers on line 1 (e.g. missing trailing --> or extra space) so make refuses them.
		return "", reKeyOnlyLine.MatchString(strings.TrimSpace(line))
	}
}

// IsKeyOnlyLine says whether line, anywhere in a file, is a key-only marker: one the publication refuses in what would
// be published, since a marker anywhere but the first line marks nothing.
func IsKeyOnlyLine(line string) bool {
	return reKeyOnlyLine.MatchString(line)
}

// IsApplicationFile reports whether relPath is one of the six files written from application/.
func IsApplicationFile(relPath string) bool {
	for _, f := range ApplicationFiles {
		if relPath == f {
			return true
		}
	}
	return false
}

// Kept says whether the publication keeps a file, as the path it has from the repository's root and the first line of
// its text are given: the file is copied to the published tree, so a mark of the key must be removed from it line by
// line, and an answer may be written in it nowhere. Not kept: a file under a folder the publication drops whole, an
// expected-finding snapshot, a service's scenario collection, a file under .github/ that the application's own does not
// replace, one of the six files the application's own replace, and a file whose first line is the key-only marker.
func Kept(relPath, firstLine string) bool {
	if CheckForbiddenPath(relPath) != "" || IsApplicationFile(relPath) {
		return false
	}
	_, isMarker := ParseKeyOnlyFirstLine(firstLine)
	return !isMarker
}
