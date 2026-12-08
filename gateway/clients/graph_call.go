package clients

import (
	"context"
	"net/http"
	"time"

	"github.com/zazzcode/VCX-go/internal/rpcauth"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

// CallTimeout is the deadline placed on every outbound gRPC call from the gateway. A variable so tests can shorten it
// while proving the default is ten seconds.
var CallTimeout = 10 * time.Second

type (
	headersKey struct{}
	systemKey  struct{}
)

// WithIncomingHeaders attaches the client's HTTP headers to ctx so the call helpers can forward allowed credentials.
func WithIncomingHeaders(ctx context.Context, headers http.Header) context.Context {
	return context.WithValue(ctx, headersKey{}, headers.Clone())
}

// WithSystem marks ctx as a system call carrying the run's internal token. Client-supplied x-internal-token headers
// are never forwarded; only this function adds the header.
func WithSystem(ctx context.Context, token []byte) context.Context {
	return context.WithValue(ctx, systemKey{}, string(token))
}

// allowlistedMetadata builds outgoing gRPC metadata containing only the allowlisted caller headers (authorization,
// cookie) and, when the gateway asks for a system call via WithSystem, the run's internal token.
func allowlistedMetadata(ctx context.Context) metadata.MD {
	md := metadata.MD{}
	if headers, ok := ctx.Value(headersKey{}).(http.Header); ok {
		for _, name := range []string{"authorization", "cookie"} {
			if values := headers.Values(name); len(values) > 0 {
				md.Append(name, values...)
			}
		}
	}
	if token, ok := ctx.Value(systemKey{}).(string); ok && token != "" {
		md.Set(rpcauth.InternalTokenHeader, token)
	}
	return md
}

// GraphCall invokes one unary gRPC method on behalf of a GraphQL resolver, carrying the request's context with the
// call deadline and only allowlisted metadata.
func GraphCall(ctx context.Context, conn *grpc.ClientConn, method string, req, reply any) error {
	callCtx, cancel := requestContext(ctx)
	defer cancel()
	md := allowlistedMetadata(ctx)
	callCtx = metadata.NewOutgoingContext(callCtx, md)
	return conn.Invoke(callCtx, method, req, reply)
}
