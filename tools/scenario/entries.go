// key-only: tools/scenario/entries.go

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"strings"

	"github.com/zazzcode/VCX-go/internal/launcher/marks"
)

// readMarker names an entry whose sink marker is not on a line of its source: on none of the file's lines, or, when
// the source names a function after its path, on none of the lines of that function. A source that is not a Go file
// carries no marker: the entry's weakness is in what the file holds. A source that is not there is named already.
func (st *state) readMarker(ctx context.Context, e *entry, source string) {
	if !strings.HasSuffix(source, ".go") {
		return
	}
	data := st.t.read(ctx, source)
	if data == nil {
		return
	}
	say := func(line int, what string) { st.add(Finding{Entry: e.ID, File: source, Line: line, What: what}) }
	var found []int
	for i, line := range linesOf(data) {
		if id, _, ok := marks.Sink(line); ok && id == e.ID {
			found = append(found, i+1)
		}
	}
	if len(found) == 0 {
		say(0, fmt.Sprintf("no line carries a sink marker naming the entry (%s / CWE-<number>:)", e.ID))
		return
	}
	_, function := fileOf(e.Source)
	if function == "" {
		return
	}
	// The file is read with go/parser, for the lines of each function and of each method it declares.
	fset := token.NewFileSet()
	parsed, err := parser.ParseFile(fset, source, data, parser.SkipObjectResolution)
	if err != nil {
		say(0, "does not parse: "+err.Error())
		return
	}
	first, last := functionLines(fset, parsed)
	span, declared := first[function]
	if !declared {
		say(0, fmt.Sprintf("declares no function %q", function))
		return
	}
	for _, line := range found {
		if span <= line && line <= last[function] {
			return
		}
	}
	say(found[0], fmt.Sprintf("the marker is on line(s) %s, and %s is on lines %d to %d", joinNumbers(found), function, span, last[function]))
}

// functionLines gives, for each function and each method a file declares, the line it begins on and the line it ends
// on. A method is named as the port map writes it, `(*Type).Method` or `(Type).Method`, and by its name alone.
func functionLines(fset *token.FileSet, file *ast.File) (first, last map[string]int) {
	first, last = map[string]int{}, map[string]int{}
	for _, decl := range file.Decls {
		fn, is := decl.(*ast.FuncDecl)
		if !is {
			continue
		}
		names := []string{fn.Name.Name}
		if fn.Recv != nil && len(fn.Recv.List) > 0 {
			names = append(names, "("+receiver(fn.Recv.List[0].Type)+")."+fn.Name.Name)
		}
		for _, name := range names {
			first[name], last[name] = fset.Position(fn.Pos()).Line, fset.Position(fn.End()).Line
		}
	}
	return first, last
}

// receiver writes a method's receiver as the port map does: the type, with the pointer's star.
func receiver(expr ast.Expr) string {
	switch t := expr.(type) {
	case *ast.StarExpr:
		return "*" + receiver(t.X)
	case *ast.IndexExpr:
		return receiver(t.X)
	case *ast.IndexListExpr:
		return receiver(t.X)
	case *ast.Ident:
		return t.Name
	}
	return ""
}

// joinNumbers lists numbers as a person reads two or more of them.
func joinNumbers(numbers []int) string {
	words := make([]string, len(numbers))
	for i, n := range numbers {
		words[i] = fmt.Sprint(n)
	}
	return strings.Join(words, ", ")
}

// requestNamed says whether a Postman collection holds a request whose name begins with the ID: under whatever folder
// the collection holds it. A collection that is not one holds none.
func requestNamed(collection []byte, id string) bool {
	var doc struct {
		Item []collectionItem `json:"item"`
	}
	if json.Unmarshal(collection, &doc) != nil {
		return false
	}
	return namedAmong(doc.Item, id)
}

// A collectionItem is an item of a Postman collection: a request, or a folder of items.
type collectionItem struct {
	Name    string           `json:"name"`
	Item    []collectionItem `json:"item"`
	Request json.RawMessage  `json:"request"`
}

func namedAmong(items []collectionItem, id string) bool {
	for _, item := range items {
		if len(item.Request) > 0 && strings.HasPrefix(item.Name, id) && !isIDText(item.Name[len(id):]) {
			return true
		}
		if namedAmong(item.Item, id) {
			return true
		}
	}
	return false
}

// isIDText says whether the rest of a name goes on making the ID: a letter, a digit, an underscore or a dash, as in
// AUTH-0010, which is not AUTH-001.
func isIDText(rest string) bool {
	if rest == "" {
		return false
	}
	b := rest[0]
	return ('a' <= b && b <= 'z') || ('A' <= b && b <= 'Z') || ('0' <= b && b <= '9') || b == '_' || b == '-'
}
