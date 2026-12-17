// key-only: internal/launcher/marks/marks_test.go

package marks

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// TestASwitchLineIsToldFromAnyOtherLine: a switch line is live code whose line comment is exactly //switch, wherever it
// is indented and with blanks after it too; the commented line of Step 1's pattern, a comment a person writes, a longer
// word and a silenced linter are not one (001a D-3).
func TestASwitchLineIsToldFromAnyOtherLine(t *testing.T) {
	for _, line := range []string{
		"x = f(y) //switch",
		"\toptions = api.WithSafePaths(options, labconfig.Environ()) //switch",
		"  x = f(y) //switch \t",
		"//switch",
	} {
		if !IsSwitch(line) {
			t.Errorf("%q is not read as a switch line", line)
		}
	}
	for _, line := range []string{
		"//switch: x = 2",
		"//switch AUTH-001: x = 3",
		"// switch",
		"//switched",
		"x //switchery",
		"//Switch: x",
		"//lint:ignore SA4009 the answer is used",
	} {
		if IsSwitch(line) {
			t.Errorf("%q is read as a switch line", line)
		}
	}
}

// TestRootsNameTheFourStarts: the files that hold a switch line are four, in the order of their paths, and each is a file
// the key holds: the start of a process of the lab.
func TestRootsNameTheFourStarts(t *testing.T) {
	if len(Roots) != 4 || !slices.IsSorted(Roots) {
		t.Errorf("Roots are %q; four, in the order of their paths, were expected", Roots)
	}
	for _, file := range Roots {
		if _, err := os.Stat(filepath.Join("..", "..", "..", filepath.FromSlash(file))); err != nil {
			t.Errorf("%s is not a file of the key: %v", file, err)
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
