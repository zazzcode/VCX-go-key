// key-only: internal/launcher/marks/marks.go

// Package marks reads the marks a file of the key carries, which the key alone defines and the publication removes: a
// switch line, a sink marker, a silenced linter, the first-line marker of a key-only file, and the shape of a catalogue
// ID. The publication and the check of the ground truth read them here, so that one definition serves both.
//
// It lives in the launcher's module, and not in a package of the root module, because the launcher is the one
// library that the root and the harness both require: it builds a binary of the lab from a module directory, for
// the harness and for the lab's start. The harness is a module of its own. To import a package of the root it
// would have to require the root, and a replace is read only in the module a command runs from, so every module
// that requires the harness would carry one too, and the root's requirements, which are the tools', would enter
// each service's build and could lift a pin that is low on purpose. The other way round, the root requiring the
// harness, would put the harness's requirements into the root's two files, which the published root module loses.
//
// A line is read as text: what these functions are given is one physical line, without its end, as the publication
// reads a file. A mark inside a string of a Go file is read the same as one in a comment, for the publication strips a
// file line by line.
package marks

import (
	"regexp"
	"strings"
)

// The line patterns, the marker of a key-only file, and the two shapes of a catalogue ID.
var (
	reKeyOnlyLine = regexp.MustCompile(`^(?://|#|<!--)\s*key-only:\s*(.*)$`)
	// reSwitchLine reads a switch line, one physical line of live code whose line comment is exactly `//switch`: the comment
	// ends the line, over a blank after the code, or is the line's alone (001a D-3).
	reSwitchLine = regexp.MustCompile(`^\s*(?:.*[ \t])?//switch[ \t\r]*$`)
	// reCommentedSwitch and reSwitch read the commented line of Step 1's pattern, the form 001a replaces: a comment that
	// begins with `//switch`. They are read while a tool still reads that line, and go with Switch when nothing does.
	reCommentedSwitch = regexp.MustCompile(`^\s*//switch(?:\b|:)`)
	reSwitch          = regexp.MustCompile(`^\s*//switch(?:[ \t]+([A-Z]+-[0-9]{3}))?[ \t]*:(.*)$`)
	reLintIgnore      = regexp.MustCompile(`^\s*//lint:ignore\b`)
	reSinkMarker      = regexp.MustCompile(`//\s*([A-Za-z]{2,10}-[0-9]{3})\s*/\s*CWE-[0-9]+:.*$`)
	// reIDShape and reFamilyID match the ID alone. The character beside it is read by IDTokens and never consumed with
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

// Roots are the files that hold a switch line: the start of each process of the lab, one line in each. The count of the
// ground truth reads them; the publication drops the line and never reads the list.
var Roots = []string{
	"accounts/cmd/accounts/main.go",
	"gateway/cmd/gateway/main.go",
	"notifications/cmd/notifications/main.go",
	"trading/cmd/trading/main.go",
}

// IsSwitch says whether line is a switch line: live code whose line comment is exactly `//switch`, with no space after
// the slashes (001a D-3). A comment a person writes begins with a space, and so is never one; nor is the commented line
// of Step 1's pattern, which goes on with an ID, a colon and a statement. A line that holds the comment alone is read as
// one: nothing of it is code.
func IsSwitch(line string) bool {
	return reSwitchLine.MatchString(line)
}

// IsCommentedSwitch says whether line begins with the prefix of the commented line of Step 1's pattern, with no space
// after the slashes: the form 001a replaces, in which no switch line is written any more. It is read by a tool that still
// reads the old line, and goes with Switch.
func IsCommentedSwitch(line string) bool {
	return reCommentedSwitch.MatchString(line)
}

// Switch reads the commented line of Step 1's pattern into the ID of its row and its statement, what the line swaps in
// for the one above it. A line of the pattern has no row, so its ID is empty. The statement is empty only on an import
// line, where nothing can take the import's place. A line that is not a commented switch line, or one that names no colon
// after its prefix, is not one here.
func Switch(line string) (id, statement string, ok bool) {
	found := reSwitch.FindStringSubmatch(line)
	if found == nil {
		return "", "", false
	}
	return found[1], strings.TrimSpace(found[2]), true
}

// IsLintIgnore says whether line is a silenced linter: it begins with `//lint:ignore`, with no space after the slashes.
func IsLintIgnore(line string) bool {
	return reLintIgnore.MatchString(line)
}

// Sink reads the sink marker of a line: a comment holding an ID, then `/ CWE-`, a number and a colon (000a D-13, rule 4).
// It gives the ID as it is written and the position in line where the marker begins.
func Sink(line string) (id string, at int, ok bool) {
	found := reSinkMarker.FindStringSubmatchIndex(line)
	if found == nil {
		return "", 0, false
	}
	return line[found[2]:found[3]], found[0], true
}

// isASCIIAlnum says whether b is an ASCII letter or digit: what no ID may touch (000a D-13, rule 5b).
func isASCIIAlnum(b byte) bool {
	return 'A' <= b && b <= 'Z' || 'a' <= b && b <= 'z' || '0' <= b && b <= '9'
}

// IDTokens lists the tokens of text shaped like a catalogue ID: in capitals by reIDShape, and in any case when a
// family of the catalogue is named by reFamilyID. Each is whole: no ASCII letter or digit touches it, and one that both
// shapes find is listed once. The character beside a token is looked at and never consumed with the match, so an allowed
// token takes no separator with it: an ID that follows it over one separator is still found, and two IDs over one
// separator are both found.
func IDTokens(text string) []string {
	var tokens []string
	seen := map[string]bool{}
	for _, re := range []*regexp.Regexp{reIDShape, reFamilyID} {
		for _, at := range re.FindAllStringIndex(text, -1) {
			if (at[0] == 0 || !isASCIIAlnum(text[at[0]-1])) && (at[1] == len(text) || !isASCIIAlnum(text[at[1]])) && !seen[text[at[0]:at[1]]] {
				seen[text[at[0]:at[1]]] = true
				tokens = append(tokens, text[at[0]:at[1]])
			}
		}
	}
	return tokens
}

// IsAllowedIDToken reports whether token (one of IDTokens) is on the allow-list. When allowCWE is true (used only
// for the rendered weakness list in README.md), CWE-<nnn> tokens are permitted.
func IsAllowedIDToken(token string, allowCWE bool) bool {
	if allowedIDTokens[token] || reADRToken.MatchString(token) {
		return true
	}
	return allowCWE && reCWEToken.MatchString(token)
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

// FamilyClass gives the weakness class a family of the catalogue is published under, when the catalogue names the
// family: the first name of the ID of each of its entries, in capitals.
func FamilyClass(family string) (class string, known bool) {
	class, known = familyClasses[strings.ToUpper(family)]
	return class, known
}
