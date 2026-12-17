package server

import (
	"context"
	"log/slog"
	"net/http"
	"runtime/debug"

	"github.com/99designs/gqlgen/graphql"
	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/extension"
	"github.com/99designs/gqlgen/graphql/handler/transport"
	"github.com/vektah/gqlparser/v2/gqlerror"

	"github.com/zazzcode/VCX-go/gateway/graph"
	"github.com/zazzcode/VCX-go/gateway/graph/generated"
	"github.com/zazzcode/VCX-go/gateway/rest"
)

// GraphQLSettings is the run's setting of the GraphQL server, each field read where its scenario names: the openness
// of introspection and the playground in defaultSettings, the query limits there, the batch rule in (batchTransport).Do,
// and the stacks of an error in presentError and recoverPanic.
type GraphQLSettings struct {
	// OpenIntrospection serves introspection and the playground to any caller.
	OpenIntrospection bool
	// Limits caps the complexity and the nesting depth of one operation; zero, neither.
	Limits QueryLimits
	// BatchedRequests lets one request carry an array of operations.
	BatchedRequests bool
	// StackExtensions carries the runtime stack of an error in its extensions.
	StackExtensions bool
}

// QueryLimits caps the complexity and the nesting depth of one GraphQL operation.
type QueryLimits struct {
	Complexity int
	Depth      int
}

// newGraphQL constructs the gateway's POST /graphql execution handler and GET /graphql playground handler, configured
// by the run's settings.
func newGraphQL(resolver generated.ResolverRoot, isAdmin func(context.Context) bool, s GraphQLSettings) (post, get http.Handler) {
	srv := handler.New(generated.NewExecutableSchema(generated.Config{Resolvers: resolver}))
	return defaultSettings(srv, isAdmin, s)
}

// defaultSettings configures the GraphQL server as the run's settings say and answers its POST execution handler and
// GET playground handler.
func defaultSettings(srv *handler.Server, isAdmin func(context.Context) bool, s GraphQLSettings) (post, get http.Handler) {
	srv.AddTransport(transport.Options{})
	srv.AddTransport(batchTransport{POST: transport.POST{}, Arrays: s.BatchedRequests})
	srv.Use(extension.Introspection{})
	if s.Limits.Complexity > 0 {
		srv.Use(&extension.ComplexityLimit{
			// An introspection query is long: its limit is raised for the request, whoever sends it. Who may send one is
			// decided once, below, before anything is executed.
			Func: func(_ context.Context, rc *graphql.OperationContext) int {
				if rc != nil && rc.Operation != nil && hasIntrospection(rc.Operation.SelectionSet, rc.Doc.Fragments) {
					return introspectionComplexityLimit
				}
				return s.Limits.Complexity
			},
		})
	}

	srv.AroundOperations(func(ctx context.Context, next graphql.OperationHandler) graphql.ResponseHandler {
		oc := graphql.GetOperationContext(ctx)
		if oc != nil && oc.Operation != nil {
			introspect := hasIntrospection(oc.Operation.SelectionSet, oc.Doc.Fragments)
			if introspect {
				if !s.OpenIntrospection && !isAdmin(ctx) {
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
				if s.Limits.Depth > 0 && selectionDepth(oc.Operation.SelectionSet, oc.Doc.Fragments, map[string]bool{}) > s.Limits.Depth {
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

	srv.SetErrorPresenter(presentError(s.StackExtensions))
	srv.SetRecoverFunc(recoverPanic(s.StackExtensions))

	ui := playgroundPage()
	get = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !s.OpenIntrospection && !isAdmin(r.Context()) {
			rest.WriteError(w, http.StatusForbidden, "Forbidden resource")
			return
		}
		ui.ServeHTTP(w, r)
	})
	return srv, get
}

// presentError is the run's GraphQL error presenter: the runtime stack of the error in its extensions when the settings
// say so, and the default presenter with VCX-nestjs's codes otherwise.
func presentError(stacks bool) graphql.ErrorPresenterFunc {
	if !stacks {
		return graph.PresentError
	}
	return func(ctx context.Context, err error) *gqlerror.Error {
		presented := graph.PresentError(ctx, err)
		if presented.Extensions == nil {
			presented.Extensions = map[string]any{}
		}
		presented.Extensions["stacktrace"] = string(debug.Stack())
		return presented
	}
}

// recoverPanic is the run's recover of a resolver's panic: the detail in the log alone when the settings say so, and
// the runtime stack in the error it returns besides.
func recoverPanic(stacks bool) func(ctx context.Context, recovered any) error {
	return func(ctx context.Context, recovered any) error {
		slog.ErrorContext(ctx, "graphql panic recovered", "panic", recovered, "stack", string(debug.Stack()))
		err := &gqlerror.Error{
			Message:    "Something went wrong",
			Extensions: map[string]any{"code": "INTERNAL_SERVER_ERROR"},
		}
		if stacks {
			err.Extensions["stacktrace"] = string(debug.Stack())
		}
		return err
	}
}
