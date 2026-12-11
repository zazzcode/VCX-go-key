package server

import (
	"context"
	"log/slog"
	"net/http"
	"runtime/debug"
	"strings"

	"github.com/99designs/gqlgen/graphql"
	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/extension"
	"github.com/99designs/gqlgen/graphql/handler/transport"
	"github.com/vektah/gqlparser/v2/ast"
	"github.com/vektah/gqlparser/v2/gqlerror"

	"github.com/zazzcode/VCX-go/gateway/graph"
	"github.com/zazzcode/VCX-go/gateway/rest"
)

const (
	maxQueryDepth     = 5
	maxQueryComplex   = 200
	maxRootAliasCount = 10
)

// strictSettings configures the GraphQL server with single-operation transport only (no JSON array batching),
// admin-only introspection and playground, query complexity and depth limits, root alias cap, and error/panic
// handling that logs details and never returns stack traces.
func strictSettings(srv *handler.Server, isAdmin func(context.Context) bool) http.Handler {
	srv.AddTransport(transport.Options{})
	srv.AddTransport(transport.POST{})
	srv.Use(extension.Introspection{})
	srv.Use(&extension.ComplexityLimit{
		// An introspection query is long: its limit is raised for the request, whoever sends it. Who may send one is
		// decided once, below, before anything is executed.
		Func: func(_ context.Context, rc *graphql.OperationContext) int {
			if rc != nil && rc.Operation != nil && hasIntrospection(rc.Operation.SelectionSet, rc.Doc.Fragments) {
				return 5000
			}
			return maxQueryComplex
		},
	})

	srv.AroundOperations(func(ctx context.Context, next graphql.OperationHandler) graphql.ResponseHandler {
		oc := graphql.GetOperationContext(ctx)
		if oc != nil && oc.Operation != nil {
			introspect := hasIntrospection(oc.Operation.SelectionSet, oc.Doc.Fragments)
			if introspect {
				if !isAdmin(ctx) {
					oc.DisableIntrospection = true
					return graphql.OneShot(&graphql.Response{
						Errors: gqlerror.List{&gqlerror.Error{
							Message:    "Introspection is restricted to administrators",
							Extensions: map[string]any{"code": "FORBIDDEN"},
						}},
					})
				}
			} else {
				if rootAliases(oc.Operation.SelectionSet) > maxRootAliasCount {
					return graphql.OneShot(&graphql.Response{
						Errors: gqlerror.List{&gqlerror.Error{
							Message:    "Too many aliased root fields",
							Extensions: map[string]any{"code": "BAD_USER_INPUT"},
						}},
					})
				}
				if selectionDepth(oc.Operation.SelectionSet, oc.Doc.Fragments, map[string]bool{}) > maxQueryDepth {
					return graphql.OneShot(&graphql.Response{
						Errors: gqlerror.List{&gqlerror.Error{
							Message:    "Query exceeds maximum nesting depth",
							Extensions: map[string]any{"code": "BAD_USER_INPUT"},
						}},
					})
				}
			}
		}
		return next(ctx)
	})

	srv.SetErrorPresenter(graph.PresentError)
	srv.SetRecoverFunc(func(ctx context.Context, recovered any) error {
		slog.ErrorContext(ctx, "graphql panic recovered", "panic", recovered, "stack", string(debug.Stack()))
		return &gqlerror.Error{
			Message:    "Something went wrong",
			Extensions: map[string]any{"code": "INTERNAL_SERVER_ERROR"},
		}
	})

	ui := playgroundPage()
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !isAdmin(r.Context()) {
			rest.WriteError(w, http.StatusForbidden, "Forbidden resource")
			return
		}
		ui.ServeHTTP(w, r)
	})
}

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
