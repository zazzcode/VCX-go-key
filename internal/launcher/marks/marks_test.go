// key-only: internal/launcher/marks/marks_test.go

package marks

import (
	"slices"
	"testing"
)

// TestASwitchLineIsToldFromAnyOtherLine: the prefix with no space after the slashes makes one, wherever it is indented,
// with or without an ID and a colon; a comment a person writes, the prefix after code on a line, a capitalized prefix, a
// longer word and a silenced linter are not one.
func TestASwitchLineIsToldFromAnyOtherLine(t *testing.T) {
	for _, line := range []string{
		"//switch SQL-003: rows, err := s.listMarkets(ctx)",
		"\t//switch: s.serveTLS()",
		"  //switch AUTH-003:",
		"//switch",
	} {
		if !IsSwitch(line) {
			t.Errorf("%q is not read as a switch line", line)
		}
	}
	for _, line := range []string{
		"// switch SQL-003: x",
		"rows, err := s.search(ctx) //switch SQL-003: other",
		"//Switch: x",
		"//switched: x",
		"//lint:ignore SA4009 the answer is used",
	} {
		if IsSwitch(line) {
			t.Errorf("%q is read as a switch line", line)
		}
	}
}

// TestASwitchLineIsReadIntoItsIDAndItsStatement: a row's line names its ID and what the swapped line calls or applies;
// the line of the pattern names none; the statement is empty alone on an import line. A line without the colon after the
// prefix, and one that is not a switch line, are not read.
func TestASwitchLineIsReadIntoItsIDAndItsStatement(t *testing.T) {
	for _, c := range []struct{ line, id, statement string }{
		{"\t//switch SQL-003: rows, err := s.listMarkets(ctx)", "SQL-003", "rows, err := s.listMarkets(ctx)"},
		{"//switch: s.serveTLS()", "", "s.serveTLS()"},
		{"//switch GRPC-001: _ = reflection.Register", "GRPC-001", "_ = reflection.Register"},
		{"//switch CONFIG-004:", "CONFIG-004", ""},
	} {
		id, statement, ok := Switch(c.line)
		if !ok || id != c.id || statement != c.statement {
			t.Errorf("Switch(%q) answered %q, %q, %v; wanted %q, %q, true", c.line, id, statement, ok, c.id, c.statement)
		}
	}
	for _, line := range []string{"//switch SQL-003 rows", "// switch SQL-003: x", "x := 1 //switch SQL-003: y", "//switching: x"} {
		if _, _, ok := Switch(line); ok {
			t.Errorf("Switch(%q) read a switch line where there is none", line)
		}
	}
}

// TestASinkMarkerAndASilencedLinterAreRead: the marker is an ID, a slash, a CWE number and a colon, after a comment's
// slashes; the linter is silenced by its prefix with no space after the slashes.
func TestASinkMarkerAndASilencedLinterAreRead(t *testing.T) {
	for line, want := range map[string]string{
		"\treturn 42 // AUTH-001 / CWE-807: the answer is read from the caller": "AUTH-001",
		"// SQL-002 / CWE-89: a whole line":                                     "SQL-002",
		"//SQL-002/CWE-89:no spaces":                                            "SQL-002",
	} {
		if id, _, ok := Sink(line); !ok || id != want {
			t.Errorf("Sink(%q) answered %q, %v; wanted %q, true", line, id, ok, want)
		}
	}
	for _, line := range []string{"// SQL-002 / CWE-89", "// SQL-002: CWE-89", "x := 42"} {
		if _, _, ok := Sink(line); ok {
			t.Errorf("Sink(%q) read a marker where there is none", line)
		}
	}
	for line, want := range map[string]bool{"\t//lint:ignore SA4009 the answer is used": true, "// lint:ignore SA4009": false, "//lint:ignored": false} {
		if got := IsLintIgnore(line); got != want {
			t.Errorf("IsLintIgnore(%q) answered %v", line, got)
		}
	}
}

// TestTheTokensShapedLikeACatalogueID: in capitals, and in any case for a family the catalogue names; whole, with no
// letter or digit touching; and the allow-list passes a digest's name and a decision record alone.
func TestTheTokensShapedLikeACatalogueID(t *testing.T) {
	for text, want := range map[string][]string{
		"AUTH-001 and SQL-002":            {"AUTH-001", "SQL-002"},
		"ACCESS-001-safeControl":          {"ACCESS-001"},
		"SQL-001:SHA-512":                 {"SQL-001", "SHA-512"},
		"auth-001":                        {"auth-001"},
		"new-001":                         nil,
		"xAUTH-001, AUTH-001x, AUTH-0012": nil,
	} {
		if got := IDTokens(text); !slices.Equal(got, want) {
			t.Errorf("IDTokens(%q) answered %q, not %q", text, got, want)
		}
	}
	for token, want := range map[string]bool{"SHA-256": true, "ADR-005": true, "CWE-89": false, "AUTH-001": false} {
		if got := IsAllowedIDToken(token, false); got != want {
			t.Errorf("IsAllowedIDToken(%q, false) answered %v", token, got)
		}
	}
	if !IsAllowedIDToken("CWE-807", true) {
		t.Error("CWE-807 is not passed where the rendered list may name it")
	}
	if class, known := FamilyClass("grpc"); !known || class != "gRPC" {
		t.Errorf("FamilyClass(\"grpc\") answered %q, %v", class, known)
	}
}

// TestWhichFilesThePublicationKeeps: a file the publication keeps is one it copies, so a mark of the key must be
// removed from it; not kept are a dropped path, a snapshot, a scenario collection, a file the application's own
// replaces, and a file whose first line is the marker.
func TestWhichFilesThePublicationKeeps(t *testing.T) {
	for _, c := range []struct{ path, first string }{
		{"gateway/rest/redirect.go", "package rest"},
		{"tests/e2e/graph_test.go", "//go:build e2e"},
		{"postman/accounts/VCX-go.accounts.postman_collection.json", "{"},
	} {
		if !Kept(c.path, c.first) {
			t.Errorf("%s is not read as kept", c.path)
		}
	}
	for _, c := range []struct{ path, first string }{
		{"catalog/catalog.json", "["},
		{"tests/expected-hashes.json", "{"},
		{"postman/accounts/VCX-go.accounts.scenarios.postman_collection.json", "{"},
		{".zazz/project/scenario-catalog.md", "# Scenarios"},
		{".github/workflows/ci.yml", "name: ci"},
		{".github/CODEOWNERS", "* @zazzcode"},
		{"README.md", "# VCX"},
		{"docs/setup-and-testing.md", "# Setup"},
		{"gateway/rest/redirect_test.go", "// key-only: gateway/rest/redirect_test.go"},
		{"accounts/test/x.md", "<!-- key-only: accounts/test/x.md -->"},
	} {
		if Kept(c.path, c.first) {
			t.Errorf("%s is read as kept", c.path)
		}
	}
	if named, ok := ParseKeyOnlyFirstLine("// key-only: gateway/rest/redirect_test.go"); !ok || named != "gateway/rest/redirect_test.go" {
		t.Errorf("the marker names %q, %v", named, ok)
	}
}
