package server

import (
	"context"
	"net/http"

	"github.com/99designs/gqlgen/graphql/handler"

	"github.com/zazzcode/VCX-go/gateway/graph"
	"github.com/zazzcode/VCX-go/gateway/graph/generated"
)

// newGraphQL constructs the gateway's POST /graphql execution handler and GET /graphql playground handler with strict
// settings applied.
func newGraphQL(resolver *graph.Resolver, isAdmin func(context.Context) bool) (post, get http.Handler) {
	srv := handler.New(generated.NewExecutableSchema(generated.Config{Resolvers: resolver}))
	get = strictSettings(srv, isAdmin)
	return srv, get
}
