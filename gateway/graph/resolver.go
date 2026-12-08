// Package graph holds the gateway's GraphQL resolvers and error mapping over gqlgen's generated schema code.
package graph

import (
	"github.com/vektah/gqlparser/v2/gqlerror"
	"github.com/zazzcode/VCX-go/gateway/clients"
)

// Resolver holds the gateway's service clients shared across GraphQL resolvers. No per-request state is stored on it.
type Resolver struct {
	Clients *clients.Clients
}

// notImplemented returns the standard Step 1 stub error for operations not yet backed by a service RPC.
func notImplemented() error {
	return &gqlerror.Error{
		Message:    "Not implemented",
		Extensions: map[string]any{"code": "NOT_IMPLEMENTED"},
	}
}
