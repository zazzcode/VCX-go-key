package server

import (
	"strings"

	"github.com/vektah/gqlparser/v2/ast"
)

// maxRootAliasCount caps aliased root fields of one operation.
const maxRootAliasCount = 10

// introspectionComplexityLimit is the raised limit an introspection query is given: the full schema is long.
const introspectionComplexityLimit = 5000

// StrictQueryLimits is the hardened value of the run's query limits: a complexity budget of 200 and a nesting depth
// of 5, and a query past either refused.
var StrictQueryLimits = QueryLimits{Complexity: 200, Depth: 5}

// hasIntrospection reports whether a selection set queries __schema or __type (directly or through fragments).
func hasIntrospection(set ast.SelectionSet, fragments ast.FragmentDefinitionList) bool {
	return walkIntrospection(set, fragments, map[string]bool{})
}

func walkIntrospection(set ast.SelectionSet, fragments ast.FragmentDefinitionList, seen map[string]bool) bool {
	for _, sel := range set {
		switch s := sel.(type) {
		case *ast.Field:
			if strings.HasPrefix(s.Name, "__") && s.Name != "__typename" {
				return true
			}
			if walkIntrospection(s.SelectionSet, fragments, seen) {
				return true
			}
		case *ast.InlineFragment:
			if walkIntrospection(s.SelectionSet, fragments, seen) {
				return true
			}
		case *ast.FragmentSpread:
			if seen[s.Name] {
				continue
			}
			seen[s.Name] = true
			if def := fragments.ForName(s.Name); def != nil && walkIntrospection(def.SelectionSet, fragments, seen) {
				return true
			}
		}
	}
	return false
}

// rootAliases counts aliased selections at the root of an operation.
func rootAliases(set ast.SelectionSet) int {
	n := 0
	for _, sel := range set {
		if f, ok := sel.(*ast.Field); ok && f.Alias != "" && f.Alias != f.Name {
			n++
		}
	}
	return n
}

// selectionDepth returns the maximum field nesting depth of a selection set, resolving fragment spreads safely.
func selectionDepth(set ast.SelectionSet, fragments ast.FragmentDefinitionList, active map[string]bool) int {
	best := 0
	for _, sel := range set {
		var d int
		switch s := sel.(type) {
		case *ast.Field:
			if len(s.SelectionSet) == 0 {
				d = 1
			} else {
				d = 1 + selectionDepth(s.SelectionSet, fragments, active)
			}
		case *ast.InlineFragment:
			d = selectionDepth(s.SelectionSet, fragments, active)
		case *ast.FragmentSpread:
			if active[s.Name] {
				continue
			}
			if def := fragments.ForName(s.Name); def != nil {
				active[s.Name] = true
				d = selectionDepth(def.SelectionSet, fragments, active)
				delete(active, s.Name)
			}
		}
		if d > best {
			best = d
		}
	}
	return best
}
