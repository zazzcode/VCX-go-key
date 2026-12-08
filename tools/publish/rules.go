// key-only: tools/publish/rules.go

package main

import (
	"path"
	"regexp"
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

// ReadmeWeaknessesMarker is the placeholder line in application/README.md where make writes the weakness list rendered
// from catalog/catalog.json (000a D-18).
const ReadmeWeaknessesMarker = "<!-- publish:weaknesses -->"

// A droppedDirectory is a directory of the key that make removes whole before any file inside it is read (000a D-15's
// second table, and application/ and .github/, whose files are written at their paths in the published tree).
type droppedDirectory struct {
	path string // from the repository's root
	// countedAs is how make's summary counts the files dropped under it.
	countedAs string
	// refusedWhole says whether the published tree may hold nothing under it. Under .github/ the application's own
	// workflow stands, and each other file there is refused by checkForbiddenPath.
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

// The patterns a file is read with: the three comment forms a key-only first-line marker takes (000a D-5), a switch
// line, a silenced linter, a sink marker, and the two shapes of a catalogue ID.
var (
	reKeyOnlyLine = regexp.MustCompile(`^(?://|#|<!--)\s*key-only:\s*(.*)$`)
	reSwitchLine  = regexp.MustCompile(`^\s*//switch(?:\b|:)`)
	reLintIgnore  = regexp.MustCompile(`^\s*//lint:ignore\b`)
	reSinkMarker  = regexp.MustCompile(`//\s*[A-Za-z]{2,10}-[0-9]{3}\s*/\s*CWE-[0-9]+:.*$`)
	// reIDShape and reFamilyID match the ID alone. The character beside it is read by idTokens and never consumed with
	// the match: an allowed token then hides no ID written over one separator from it (000a D-13, rule 5).
	reIDShape  = regexp.MustCompile(`[A-Z]{2,10}-[0-9]{3}`)
	reFamilyID = regexp.MustCompile(`(?i)(?:SQL|MONGO|OS|INJECT|XSS|FS|SSRF|DESER|AUTH|ACCESS|COOKIE|CRYPTO|CONFIG|INFO|REDIR|LOGIC|INT|ERR|RE|RES|SHARED|GQL|GRPC|TLS|PROTO)-[0-9]{3}`)
	reADRToken = regexp.MustCompile(`^ADR-[0-9]{3}$`)
	reCWEToken = regexp.MustCompile(`^CWE-[0-9]{3}$`)
)

// allowedIDTokens holds tokens shaped like a catalogue ID ([A-Z]{2,10}-[0-9]{3}) that are legitimate in the published
// application (000a D-13; brief §4 step 3). Every exception carries its reason:
//   - SHA-256, SHA-512: cryptographic digest names (engine archive verification, standard hashing).
//   - ADR-<nnn> (checked via reADRToken): architectural decision record citations already present in kept files
//     (ADR-001, ADR-005, ADR-009, ADR-011).
var allowedIDTokens = map[string]bool{
	"SHA-256": true,
	"SHA-512": true,
}

// familyClasses maps each scenario family prefix from the catalogue to its human-readable weakness class for the
// published README (000a D-18).
var familyClasses = map[string]string{
	"SQL":    "SQL injection",
	"MONGO":  "MongoDB injection",
	"OS":     "Command execution",
	"INJECT": "Output injection",
	"XSS":    "Cross-site scripting",
	"FS":     "Files and paths",
	"SSRF":   "Request forgery",
	"DESER":  "Deserialization and template evaluation",
	"AUTH":   "Authentication",
	"ACCESS": "Broken access control",
	"COOKIE": "Cookies and CSRF",
	"CRYPTO": "Cryptography",
	"CONFIG": "Configuration",
	"INFO":   "Information exposure",
	"REDIR":  "Redirects",
	"LOGIC":  "Business logic",
	"INT":    "Integer handling",
	"ERR":    "Error handling",
	"RE":     "Regular expressions",
	"RES":    "Resource consumption",
	"SHARED": "Shared state",
	"GQL":    "GraphQL",
	"GRPC":   "gRPC",
	"TLS":    "Transport security",
	"PROTO":  "Prototype pollution",
}

// under says whether relPath is the directory dir or lies under it.
func under(relPath, dir string) bool {
	return relPath == dir || strings.HasPrefix(relPath, dir+"/")
}

// dropReason returns the rule name if relPath (slash-separated, repo-relative) is dropped by path during make, or ""
// if it is kept for inspection.
func dropReason(relPath string) string {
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

// forbiddenDirectory names a folder the published tree must not hold at all: the key's working material (000a D-15's
// second table) and the folder of the application's own files, which is written at its files' paths and never as a folder.
func forbiddenDirectory(relPath string) string {
	relPath = path.Clean(relPath)
	for _, d := range droppedDirectories {
		if d.refusedWhole && under(relPath, d.path) {
			return "a folder of the key's own, dropped whole: " + d.path + "/"
		}
	}
	return ""
}

// checkForbiddenPath names a file the published tree must not hold: anything in a forbidden folder; anything under
// .github/ but the application's own workflow, since the key's are written over; an expected-finding snapshot; and a
// service's scenario collection, the exploit requests.
func checkForbiddenPath(relPath string) string {
	relPath = path.Clean(relPath)
	if reason := forbiddenDirectory(relPath); reason != "" {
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

// parseKeyOnlyFirstLine inspects line 1 of a file. If it begins with a key-only marker (000a D-5), it returns
// (namedPath, true). Exact valid forms:
//   - // key-only: <path>
//   - # key-only: <path>
//   - <!-- key-only: <path> -->
func parseKeyOnlyFirstLine(line string) (namedPath string, isMarker bool) {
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
		if reKeyOnlyLine.MatchString(strings.TrimSpace(line)) {
			return "", true
		}
		return "", false
	}
}

// isAllowedIDToken reports whether token (one of idTokens) is on the allow-list. When allowCWE is true (used only
// for the rendered weakness list in README.md), CWE-<nnn> tokens are permitted.
func isAllowedIDToken(token string, allowCWE bool) bool {
	if allowedIDTokens[token] || reADRToken.MatchString(token) {
		return true
	}
	if allowCWE && reCWEToken.MatchString(token) {
		return true
	}
	return false
}

// isASCIIAlnum says whether b is an ASCII letter or digit: what no ID may touch (000a D-13, rule 5b).
func isASCIIAlnum(b byte) bool {
	return 'A' <= b && b <= 'Z' || 'a' <= b && b <= 'z' || '0' <= b && b <= '9'
}

// idTokens lists the tokens of text shaped like a catalogue ID: in capitals by reIDShape, and in any case when a
// family of the catalogue is named by reFamilyID. Each is whole: no ASCII letter or digit touches it. The character
// beside a token is looked at and never consumed with the match, so an allowed token takes no separator with it: an ID
// that follows it over one separator is still found, and two IDs over one separator are both found.
func idTokens(text string) []string {
	var tokens []string
	for _, re := range []*regexp.Regexp{reIDShape, reFamilyID} {
		for _, at := range re.FindAllStringIndex(text, -1) {
			if (at[0] == 0 || !isASCIIAlnum(text[at[0]-1])) && (at[1] == len(text) || !isASCIIAlnum(text[at[1]])) {
				tokens = append(tokens, text[at[0]:at[1]])
			}
		}
	}
	return tokens
}

// isApplicationFile reports whether relPath is one of the six files written from application/.
func isApplicationFile(relPath string) bool {
	for _, f := range ApplicationFiles {
		if relPath == f {
			return true
		}
	}
	return false
}
