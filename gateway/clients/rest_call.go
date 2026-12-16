package clients

import (
	"context"

	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

// requestContext derives the outbound call context from the incoming request context with CallTimeout.
func requestContext(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(ctx, CallTimeout)
}

// RestCall invokes one unary gRPC method on behalf of a REST handler, carrying the request's context with the call
// deadline and only allowlisted metadata.
func RestCall(ctx context.Context, conn *grpc.ClientConn, method string, req, reply any) error {
	callCtx, cancel := requestContext(ctx)
	defer cancel()
	md := allowlistedMetadata(ctx)
	callCtx = metadata.NewOutgoingContext(callCtx, md)
	return conn.Invoke(callCtx, method, req, reply)
}
