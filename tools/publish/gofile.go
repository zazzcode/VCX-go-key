// key-only: tools/publish/gofile.go

package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// A goTest is a _test.go file of the tree as the two rules on a test file read it (000a D-13, rules 7 and 8): the name
// it gives its package and those it imports, each identifier it uses and does not declare itself, each name it writes
// with a package's name before it, and the refusals it asserts. A comment is never read, and what the file holds in a string is not a name: a test's name and its words are
// the reviewer's to read.
type goTest struct {
	file    string // from the root
	dir     string
	pkg     string            // its package clause
	names   []goIdent         // each identifier used and not declared in the file, in order: a function's name among them
	with    []goQualified     // each name written with a package's name before it, as pkg.Name or pkg.New().Name
	imports map[string]string // by import path, the name the file gives the package: "" where it gives none
	refused []refusal         // each refusal the file asserts
}

// A goIdent is an identifier and the line it stands on.
type goIdent struct {
	name string
	line int
}

// A goQualified is a name written with a package's name before it in the same expression, and the line it stands on.
type goQualified struct {
	root string // the package's name, as the file writes it
	name string
	line int
}

// A refusal is how a test file asserts a refusal: by what, and on what line.
type refusal struct {
	line int
	what string
}

var (
	// reAssertionName is how an assertion is named: a method of testing.T and testing.B, or a test's own helper.
	reAssertionName = regexp.MustCompile(`^(err|fatal|fail|assert|require|expect|want|must|check|ensure|should)`)
	// reRefusalWord is the word by which an assertion calls an error refused, denied, blocked or rejected: a noun is
	// none of them, so a block is not read as blocked.
	reRefusalWord = regexp.MustCompile(`\b(?:refus\w*|deni\w*|deny\w*|blocked|blocking|reject\w*)`)
	// reRefusalText is a refusal in VCX-nestjs's shape in a string: the two codes, and the two status numbers as whole
	// words.
	reRefusalText = regexp.MustCompile(`\b(?:UNAUTHENTICATED|FORBIDDEN|401|403)\b`)
	// reRefusalIdent is the same refusal in an identifier, in any case: a gRPC code, a method a test's own, and the name
	// net/http gives each of the two status numbers.
	reRefusalIdent = regexp.MustCompile(`(?i)unauthenticated|unauthorized|forbidden|permissiondenied|invalidargument`)
)

// readGoTest parses a _test.go file of the tree. A file that does not parse is one error naming it.
func readGoTest(rel string, data []byte) (*goTest, error) {
	fset := token.NewFileSet()
	parsed, err := parser.ParseFile(fset, rel, data, 0)
	if err != nil {
		return nil, fmt.Errorf("%s: does not parse: %w", rel, err)
	}
	t := &goTest{file: rel, dir: path.Dir(rel), pkg: parsed.Name.Name, imports: map[string]string{}}
	for _, spec := range parsed.Imports {
		if p, err := strconv.Unquote(spec.Path.Value); err == nil {
			t.imports[p] = ""
			if spec.Name != nil {
				t.imports[p] = spec.Name.Name
			}
		}
	}
	skip := map[ast.Node]bool{parsed.Name: true} // what is declared here is no use of a name
	var stack []ast.Node
	ast.Inspect(parsed, func(n ast.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
			return false
		}
		if !t.read(n, stack, skip, fset) {
			return false
		}
		stack = append(stack, n)
		return true
	})
	return t, nil
}

// read reads one node of the file and says whether its children are read.
func (t *goTest) read(n ast.Node, stack []ast.Node, skip map[ast.Node]bool, fset *token.FileSet) bool {
	line := func(n ast.Node) int { return fset.Position(n.Pos()).Line }
	refuse := func(n ast.Node, what string) { t.refused = append(t.refused, refusal{line: line(n), what: what}) }
	switch x := n.(type) {
	case *ast.ImportSpec:
		return false
	case *ast.FuncDecl:
		skip[x.Name] = true
	case *ast.KeyValueExpr: // the key of a literal names a field, not a function
		skip[x.Key] = true
	case *ast.SelectorExpr:
		if root := rooted(x.X); root != "" {
			t.with = append(t.with, goQualified{root: root, name: x.Sel.Name, line: line(x.Sel)})
		}
	case *ast.Ident:
		if !skip[x] && x.Obj == nil { // used, and not declared in this file
			t.names = append(t.names, goIdent{x.Name, line(x)})
		}
		if reRefusalIdent.MatchString(x.Name) {
			refuse(x, "names the code "+x.Name)
		}
	case *ast.BasicLit:
		if lit, what := refusalLiteral(x); lit {
			refuse(x, what)
		}
	case *ast.CallExpr:
		t.readCall(x, stack, refuse)
	}
	return true
}

// readCall reads one call: an assertion that calls an error refused, denied, blocked or rejected, and a recovered panic
// that is read.
func (t *goTest) readCall(call *ast.CallExpr, stack []ast.Node, refuse func(ast.Node, string)) {
	name := callee(call.Fun)
	if strings.HasPrefix(name, "Panics") {
		refuse(call, "asserts a panic ("+name+")")
	}
	if fun, is := call.Fun.(*ast.Ident); is && fun.Name == "recover" && fun.Obj == nil && len(stack) > 0 {
		if !discards(stack[len(stack)-1], call) {
			refuse(call, "reads a recovered panic")
		}
	}
	if !reAssertionName.MatchString(strings.ToLower(name)) {
		return
	}
	for _, arg := range call.Args {
		ast.Inspect(arg, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.Ident:
				if word := errWord(x.Name); word != "" {
					refuse(x, "an assertion calls an error "+word)
				}
			case *ast.BasicLit:
				if x.Kind == token.STRING {
					if text, err := strconv.Unquote(x.Value); err == nil {
						if word := reRefusalWord.FindString(strings.ToLower(text)); word != "" {
							refuse(x, "an assertion calls an error "+word)
						}
					}
				}
			}
			return true
		})
	}
}

// rooted is the identifier an expression is written on, when it is one: a selector's, a call's or a value's own.
func rooted(expr ast.Expr) string {
	for {
		switch x := expr.(type) {
		case *ast.Ident:
			return x.Name
		case *ast.SelectorExpr:
			expr = x.X
		case *ast.CallExpr:
			expr = x.Fun
		case *ast.IndexExpr:
			expr = x.X
		case *ast.IndexListExpr:
			expr = x.X
		case *ast.StarExpr:
			expr = x.X
		case *ast.ParenExpr:
			expr = x.X
		default:
			return ""
		}
	}
}

// errWord is the word by which an identifier names an error refused, denied, blocked or rejected, and "" when it names
// none: the identifier names an error, and one of the four words is in it, as ErrBlocked and errDenied are.
func errWord(name string) string {
	lower := strings.ToLower(name)
	if !strings.Contains(lower, "err") {
		return ""
	}
	for _, stem := range []string{"refus", "deni", "deny", "blocked", "reject"} {
		if strings.Contains(lower, stem) {
			return stem
		}
	}
	return ""
}

// discards says whether parent throws the value of call away: a call that stands as a statement, or one whose value goes
// to the blank identifier alone.
func discards(parent ast.Node, call *ast.CallExpr) bool {
	switch x := parent.(type) {
	case *ast.ExprStmt, *ast.GoStmt, *ast.DeferStmt:
		return true
	case *ast.AssignStmt:
		if len(x.Lhs) == 1 && len(x.Rhs) == 1 && x.Rhs[0] == call {
			if id, is := x.Lhs[0].(*ast.Ident); is && id.Name == "_" {
				return true
			}
		}
	}
	return false
}

// callee is the name a call is made by: the identifier, or the selector's.
func callee(fun ast.Expr) string {
	switch x := fun.(type) {
	case *ast.Ident:
		return x.Name
	case *ast.SelectorExpr:
		return x.Sel.Name
	}
	return ""
}

// refusalLiteral says whether a literal is a refusal in VCX-nestjs's shape: one of the two status numbers, or a string
// holding one of the two codes or one of the two numbers as a whole word.
func refusalLiteral(lit *ast.BasicLit) (bool, string) {
	switch lit.Kind {
	case token.INT:
		if lit.Value == "401" || lit.Value == "403" {
			return true, "names the status " + lit.Value
		}
	case token.STRING:
		if text, err := strconv.Unquote(lit.Value); err == nil {
			if word := reRefusalText.FindString(text); word != "" {
				return true, `names "` + word + `" in a string`
			}
		}
	}
	return false, ""
}

// namesAny is the first line on which the file names one of the names, and whether it names one.
func (t *goTest) namesAny(names []string) (int, bool) {
	for _, n := range t.names {
		if slices.Contains(names, n.name) {
			return n.line, true
		}
	}
	return 0, false
}

// namesFunction says whether the file names the function of a package of the key, as the eighth rule reads it (000a
// D-13): by its name in a file of that package, or, in a file of another package, with that package's name before it
// in the same expression, as pkg.Name is and heard.Name is not. It answers the line of the first naming.
func (t *goTest) namesFunction(pkg *Package, name string) (int, bool) {
	if t.inPackage(pkg) {
		return t.namesAny([]string{name})
	}
	local := t.imports[pkg.ImportPath]
	if local == "" {
		local = pkg.Name
	}
	if local == "_" || local == "." {
		return 0, false
	}
	for _, q := range t.with {
		if q.root == local && q.name == name {
			return q.line, true
		}
	}
	return 0, false
}
