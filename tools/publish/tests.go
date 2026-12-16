// key-only: tools/publish/tests.go

package main

import (
	"fmt"
	"path"
)

// checkTests reads each _test.go file of the tree by the two rules on a test file (000a D-13, rules 7 and 8): one that
// gives a map, and one that names a counterpart and asserts a refusal. What no rule can tell is the reviewer's: a
// refusal asserted without the name, a containment, and a name, a comment or a grouping (000a D-20).
func checkTests(tests []*goTest, key Key) []Finding {
	var findings []Finding
	byDir := map[string][]*goTest{}
	for _, t := range tests {
		byDir[t.dir] = append(byDir[t.dir], t)
	}
	for _, s := range key.Sinks {
		pkg := key.Packages[path.Dir(s.File)]
		if pkg == nil {
			continue
		}
		for _, t := range byDir[pkg.Dir] {
			if !t.inPackage(pkg) {
				continue
			}
			if weak, ok := t.namesAny(s.Weak); ok {
				if _, safe := t.namesAny(s.Safe); !safe {
					findings = append(findings, Finding{
						Rule: "map-giving-test", File: t.file, Line: weak,
						Message: fmt.Sprintf("names %s of the package %s and none of the %d other operations it could name: a map of the weak ones", joinQuoted(s.Weak), pkg.Dir, len(s.Safe)),
					})
				}
			}
		}
	}
	for _, c := range key.Counterparts {
		pkg := key.Packages[path.Dir(c.File)]
		if pkg == nil {
			continue
		}
		for _, t := range tests {
			line, ok := t.namesFunction(pkg, c.Func())
			if !ok || len(t.refused) == 0 {
				continue
			}
			findings = append(findings, Finding{
				Rule: "counterpart-refusal-test", File: t.file, Line: line,
				Message: fmt.Sprintf("names %s of %s, which %s names as a counterpart, and asserts a refusal: %s on line %d",
					c.Func(), c.File, c.where(), t.refused[0].what, t.refused[0].line),
			})
		}
	}
	return findings
}

// inPackage says whether the file is one of the package's: its package, or the package's own external tests.
func (t *goTest) inPackage(pkg *Package) bool {
	return t.dir == pkg.Dir && (t.pkg == pkg.Name || t.pkg == pkg.Name+"_test")
}

// where is how a finding names the page that names a counterpart: the page and its line, or the catalogue alone.
func (c Counterpart) where() string {
	if c.Line == 0 {
		return c.Page
	}
	return fmt.Sprintf("%s line %d", c.Page, c.Line)
}

// joinQuoted lists names in quotes: `"a"`, or `"a" and "b"`.
func joinQuoted(names []string) string {
	out := ""
	for i, name := range names {
		switch i {
		case 0:
		case len(names) - 1:
			out += " and "
		default:
			out += ", "
		}
		out += `"` + name + `"`
	}
	return out
}
