// key-only: tools/publish/tests_test.go

package main

import (
	"strings"
	"testing"
)

const (
	// A test file of the package of the fixture's sinks that names the counterpart on its tenth line, with what asserts
	// on the line after.
	lookupHead = "package example\n\nimport (\n\t\"testing\"\n\n\t\"google.golang.org/grpc/codes\"\n)\n\nfunc TestLookup(t *testing.T) {\n\t_ = Lookup()\n"
)

// TestCheckNamesATestFileThatGivesAMap: a test file of a sink's package that exercises weak operations and no safe one
// is refused naming the file and the line, and the tree without it passes (000a AC12, AC19; rule 7).
func TestCheckNamesATestFileThatGivesAMap(t *testing.T) {
	cases := []struct {
		name, file string
		line       int
		text       string
	}{
		{"one weak operation", "pkg/example/alone_test.go", 6, "package example\n\nimport \"testing\"\n\nfunc TestFilter(t *testing.T) {\n\t_ = Filter()\n}\n"},
		{"two weak operations", "pkg/example/both_test.go", 6, "package example\n\nimport \"testing\"\n\nfunc TestFilters(t *testing.T) {\n\tFilter()\n\tFilterAll()\n}\n"},
		{"the weak operation the source names by its file alone", "pkg/example/by_file_test.go", 6, "package example\n\nimport \"testing\"\n\nfunc TestByFile(t *testing.T) {\n\t_ = FilterAll()\n}\n"},
		{"in the package's external tests", "pkg/example/alone_test.go", 6, "package example_test\n\nimport \"testing\"\n\nfunc TestFilter(t *testing.T) {\n\t_ = Filter()\n}\n"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			add := map[string]string{c.file: c.text}
			root := writeTree(t, proseTree())
			writeOver(t, root, add)
			if found := checkWith(t, root, ruleKey()); !named(found, "map-giving-test", c.file, c.line) {
				t.Fatalf("no finding names %s:%d by rule map-giving-test; the findings: %v", c.file, c.line, found)
			}
			removeTo(t, root, proseTree(), add)
			if found := checkWith(t, root, ruleKey()); len(found) != 0 {
				t.Errorf("the same tree with the file gone: %v", found)
			}
		})
	}
}

// TestCheckPassesATestFileThatNamesNoWeakOperationAlone: one that exercises the weak and the safe of its package alike,
// one of another package, one that names none of the package's operations, and one that names a safe one alone (rule 7).
func TestCheckPassesATestFileThatNamesNoWeakOperationAlone(t *testing.T) {
	texts := map[string]string{
		// the weak and the safe alike
		"pkg/example/both_test.go": "package example\n\nimport \"testing\"\n\nfunc TestBoth(t *testing.T) {\n\tFilter()\n\tPlain()\n}\n",
		// one of another package
		"pkg/other/other_test.go": "package other\n\nimport \"testing\"\n\nfunc TestOther(t *testing.T) {\n\tFilter()\n}\n",
		// none of the package's operations
		"pkg/example/none_test.go": "package example\n\nimport \"testing\"\n\nfunc TestNone(t *testing.T) {\n\tt.Fatal(\"nothing\")\n}\n",
		// a safe one alone
		"pkg/example/safe_test.go": "package example\n\nimport \"testing\"\n\nfunc TestSafe(t *testing.T) {\n\tPlain()\n}\n",
	}
	for file, text := range texts {
		t.Run(file, func(t *testing.T) {
			tree := proseWith(map[string]string{file: text})
			if found := checkWith(t, writeTree(t, tree), ruleKey()); len(found) != 0 {
				t.Errorf("findings where none was expected: %v", found)
			}
		})
	}
}

// TestCheckNamesATestFileThatNamesACounterpartAndAssertsARefusal: by an assertion's word, by a code, by a number and by
// VCX-nestjs's shape, and by a recovered panic that is read (000a AC12, AC19; rule 8).
func TestCheckNamesATestFileThatNamesACounterpartAndAssertsARefusal(t *testing.T) {
	const line = 10 // _ = Lookup()
	refused := []string{
		`_ = codes.PermissionDenied`, `_ = codes.Unauthenticated`, `_ = codes.InvalidArgument`,
		`_ = 401`, `_ = 403`, `_ = "UNAUTHENTICATED"`, `_ = "FORBIDDEN"`, `_ = x.StatusForbidden`,
		`t.Errorf("the call was refused")`, `t.Fatal("denied")`, `t.Fatalf("blocked at %d", 1)`, `t.Error("rejected")`,
		`require.ErrorIs(t, err, labnet.ErrBlocked)`, `t.Fatalf("Load refused: %v", err)`,
		"if r := recover(); r != nil {\n\t\tt.Fatal(\"a panic\")\n\t}",
		`assert.Panics(t, func() {})`,
	}
	for _, snippet := range refused {
		t.Run(snippet, func(t *testing.T) {
			file := "pkg/example/third_test.go"
			add := map[string]string{file: lookupHead + "\t" + snippet + "\n}\n"}
			root := writeTree(t, proseTree())
			writeOver(t, root, add)
			found := checkWith(t, root, ruleKey())
			if !named(found, "counterpart-refusal-test", file, line) || !strings.Contains(found[0].Message, "Lookup") {
				t.Fatalf("no finding names %s:%d by rule counterpart-refusal-test, of Lookup; the findings: %v", file, line, found)
			}
			removeTo(t, root, proseTree(), add)
			if found := checkWith(t, root, ruleKey()); len(found) != 0 {
				t.Errorf("the same tree with the file gone: %v", found)
			}
		})
	}
	// In a file of another package, with the package's name before it.
	file := "pkg/other/other_test.go"
	add := map[string]string{file: "package other\n\nimport \"example.com/key/pkg/example\"\n\nfunc TestLookup(t *testing.T) {\n\tif err := example.Lookup(); err == nil {\n\t\tt.Fatal(\"a refusal was expected\")\n\t}\n}\n"}
	root := writeTree(t, proseTree())
	writeOver(t, root, add)
	if found := checkWith(t, root, ruleKey()); !named(found, "counterpart-refusal-test", file, 6) {
		t.Errorf("a file of another package: %v; a finding naming %s:6 was expected", found, file)
	}
	removeTo(t, root, proseTree(), add)
	// A method, on what the package gives.
	add = map[string]string{file: "package other\n\nimport \"example.com/svc/internal/api\"\n\nfunc TestLookup(t *testing.T) {\n\tif err := api.NewServer().WhoAmI(); err == nil {\n\t\tt.Fatal(\"denied\")\n\t}\n}\n"}
	writeOver(t, root, add)
	if found := checkWith(t, root, Key{Counterparts: []Counterpart{{Function: Function{File: "svc/internal/api/who.go", Name: "(*Server).WhoAmI"}, Page: mapPages[0], Line: 4}}, Packages: ruleKey().Packages}); !named(found, "counterpart-refusal-test", file, 6) {
		t.Errorf("a method named with its package's name before it: %v; a finding naming %s:6 was expected", found, file)
	}
}

// TestCheckPassesATestFileThatNamesACounterpartAndAssertsNoRefusal: one that asserts its honest answer, one that
// asserts a refusal and names no counterpart, one whose method of the same name is another's, and one that throws a
// recovered panic away (rule 8).
func TestCheckPassesATestFileThatNamesACounterpartAndAssertsNoRefusal(t *testing.T) {
	passes := []string{
		`t.Errorf("another answer: %d", 1)`,
		`defer func() { _ = recover() }()`,
		`t.Errorf("the block was read")`,
		`_ = codes.Internal`, `_ = codes.NotFound`, `_ = 404`,
	}
	for _, snippet := range passes {
		t.Run(snippet, func(t *testing.T) {
			tree := proseWith(map[string]string{"pkg/example/third_test.go": lookupHead + "\t" + snippet + "\n}\n"})
			if found := checkWith(t, writeTree(t, tree), ruleKey()); len(found) != 0 {
				t.Errorf("findings where none was expected: %v", found)
			}
		})
	}
	tree := proseWith(map[string]string{
		// the honest answer
		"pkg/example/honest_test.go": "package example\n\nimport \"testing\"\n\nfunc TestLookup(t *testing.T) {\n\tif err := Lookup(); err != nil {\n\t\tt.Fatalf(\"Lookup answered %%v\", err)\n\t}\n}\n",
		// a refusal asserted, and no counterpart named
		"pkg/example/unnamed_test.go": "package example\n\nimport (\n\t\"testing\"\n\n\t\"google.golang.org/grpc/codes\"\n)\n\nfunc TestAnswer(t *testing.T) {\n\t_ = codes.PermissionDenied\n}\n",
		// a method named as the counterpart is, on a value of another package
		"pkg/other/other_test.go": "package other\n\nimport (\n\t\"sync/atomic\"\n\t\"testing\"\n\n\t\"example.com/key/internal/cold\"\n)\n\nfunc TestHeard(t *testing.T) {\n\tvar heard atomic.Int64\n\t_ = cold.Name\n\tif got := heard.Load(); got != 0 {\n\t\tt.Fatalf(\"%%d calls were refused\", got)\n\t}\n}\n",
	})
	if found := checkWith(t, writeTree(t, tree), ruleKey()); len(found) != 0 {
		t.Errorf("findings where none was expected: %v", found)
	}
}
