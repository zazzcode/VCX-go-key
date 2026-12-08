package rpcauth

import (
	"context"
	"crypto/subtle"

	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

// InternalTokenHeader is the metadata key the gateway sets when it calls as the system.
const InternalTokenHeader = "x-internal-token"

// A systemKey marks a context as the system's call.
type systemKey struct{}

// SystemOf says whether the call was marked as the system's.
func SystemOf(ctx context.Context) bool {
	on, _ := ctx.Value(systemKey{}).(bool)
	return on
}

// asSystem reads the header of the run's token. A call carries it when the header holds one value, equal to the token;
// the comparison takes the same time whatever the two differ in.
func asSystem(ctx context.Context, token []byte) bool {
	if len(token) == 0 {
		return false
	}
	values := metadata.ValueFromIncomingContext(ctx, InternalTokenHeader)
	if len(values) != 1 {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(values[0]), token) == 1
}

// admitted marks the call as the system's when it carries the run's token, and refuses a gateway-only method to any
// other call. It is what enforces a service's gateway-only setting, which the service makes its own by listing the
// methods.
func admitted(ctx context.Context, token []byte, table Table) (context.Context, error) {
	stream := grpc.ServerTransportStreamFromContext(ctx)
	if stream == nil {
		return nil, forbidden.detailed()
	}
	if asSystem(ctx, token) {
		return context.WithValue(ctx, systemKey{}, true), nil
	}
	if table[stream.Method()].GatewayOnly {
		return nil, forbidden.detailed()
	}
	return ctx, nil
}

// InternalToken marks a call as the system's when it carries the run's token, and requires it on the methods the table
// lists as gateway-only.
func InternalToken(token []byte, table Table) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, _ *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		ctx, err := admitted(ctx, token, table)
		if err != nil {
			return nil, err
		}
		return handler(ctx, req)
	}
}

// InternalTokenStream is InternalToken for a stream's handler.
func InternalTokenStream(token []byte, table Table) grpc.StreamServerInterceptor {
	return func(srv any, ss grpc.ServerStream, _ *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
		ctx, err := admitted(ss.Context(), token, table)
		if err != nil {
			return err
		}
		return handler(srv, &wrapped{ServerStream: ss, ctx: ctx})
	}
}

// A wrapped is a server stream over another, with a context of its own: what an interceptor passes on.
type wrapped struct {
	grpc.ServerStream
	ctx context.Context
}

func (w *wrapped) Context() context.Context { return w.ctx }
