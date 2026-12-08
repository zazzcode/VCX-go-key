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

// droppedTopDirs are top-level directories removed whole before reading any file inside them (000a D-15, plus
// application/ whose contents are written to their target paths in step 6).
var droppedTopDirs = []string{
	".zazz",
	".agents",
	".zcode",
	"catalog",
	".github",
	"application",
}

// droppedNestedDirs are nested directories removed whole (000a D-15).
var droppedNestedDirs = []string{
	"docs/vulnerabilities",
}

// keyOnlyPrefixes are the three comment forms a key-only first-line marker takes (000a D-5).
var (
	reKeyOnlyLine = regexp.MustCompile(`^(?://|#|<!--)\s*key-only:\s*(.*)$`)
	reSwitchLine  = regexp.MustCompile(`^\s*//switch(?:\b|:)`)
	reLintIgnore  = regexp.MustCompile(`^\s*//lint:ignore\b`)
	reSinkMarker  = regexp.MustCompile(`//\s*[A-Za-z]{2,10}-[0-9]{3}\s*/\s*CWE-[0-9]+:.*$`)
	reIDShape     = regexp.MustCompile(`(?:^|[^A-Za-z0-9])([A-Z]{2,10}-[0-9]{3})(?:$|[^A-Za-z0-9])`)
	reFamilyID    = regexp.MustCompile(`(?i)(?:^|[^A-Za-z0-9])((?:SQL|MONGO|OS|INJECT|XSS|FS|SSRF|DESER|AUTH|ACCESS|COOKIE|CRYPTO|CONFIG|INFO|REDIR|LOGIC|INT|ERR|RE|RES|SHARED|GQL|GRPC|TLS|PROTO)-[0-9]{3})(?:$|[^A-Za-z0-9])`)
	reCounterpart = regexp.MustCompile(`(?i)(?:^|[^A-Za-z0-9_])counterpart(?:$|[^A-Za-z0-9_])`)
	reADRToken    = regexp.MustCompile(`^ADR-[0-9]{3}$`)
	reCWEToken    = regexp.MustCompile(`^CWE-[0-9]{3}$`)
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

// dropReason returns the rule name if relPath (slash-separated, repo-relative) is dropped by path during make, or ""
// if it is kept for inspection.
func dropReason(relPath string) string {
	relPath = path.Clean(relPath)
	for _, d := range droppedTopDirs {
		if relPath == d || strings.HasPrefix(relPath, d+"/") {
			if d == "application" {
				return "application"
			}
			return "path:" + d + "/"
		}
	}
	for _, d := range droppedNestedDirs {
		if relPath == d || strings.HasPrefix(relPath, d+"/") {
			return "path:" + d + "/"
		}
	}
	if strings.HasPrefix(relPath, "tests/expected-") && strings.HasSuffix(relPath, ".json") {
		return "path:tests/expected-*.json"
	}
	if parts := strings.Split(relPath, "/"); len(parts) == 3 && parts[0] == "postman" &&
		parts[2] == "VCX-go."+parts[1]+".scenarios.postman_collection.json" {
		return "path:postman/<service>/scenarios collection"
	}
	return ""
}

// forbiddenDirectory names a folder the published tree must not hold at all: the key's working material (000a D-15's
// second table) and the folder of the application's own files, which is written at its files' paths and never as a folder.
func forbiddenDirectory(relPath string) string {
	relPath = path.Clean(relPath)
	for _, d := range []string{".zazz", ".agents", ".zcode", "catalog", "application", "docs/vulnerabilities"} {
		if relPath == d || strings.HasPrefix(relPath, d+"/") {
			return "a folder of the key's own, dropped whole: " + d + "/"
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
	if strings.HasPrefix(relPath, "tests/expected-") && strings.HasSuffix(relPath, ".json") {
		return "an expected-finding snapshot"
	}
	if parts := strings.Split(relPath, "/"); len(parts) == 3 && parts[0] == "postman" &&
		parts[2] == "VCX-go."+parts[1]+".scenarios.postman_collection.json" {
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

// isAllowedIDToken reports whether token (matched by reIDShape) is on the allowlist. When allowCWE is true (used only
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

// isApplicationFile reports whether relPath is one of the six files written from application/.
func isApplicationFile(relPath string) bool {
	for _, f := range ApplicationFiles {
		if relPath == f {
			return true
		}
	}
	return false
}
