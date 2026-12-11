package rpcauth

import (
	"context"
	"fmt"
	"log/slog"
	"runtime/debug"

	"google.golang.org/grpc"
)

// Recover turns a panic in a unary handler into a status of codes.Internal, with the lab's detail and none of the panic
// in it, and logs the panic with its stack. It cannot catch a fatal error.
func Recover(ctx context.Context, req any, _ *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (response any, err error) {
	defer func() {
		if r := recover(); r != nil {
			slog.ErrorContext(ctx, "a handler panicked", "panic", fmt.Sprint(r), "stack", string(debug.Stack()))
			response, err = nil, internal.detailed()
		}
	}()
	return handler(ctx, req)
}

// RecoverStream is Recover for a stream's handler.
func RecoverStream(srv any, ss grpc.ServerStream, _ *grpc.StreamServerInfo, handler grpc.StreamHandler) (err error) {
	defer func() {
		if r := recover(); r != nil {
			slog.ErrorContext(ss.Context(), "a handler panicked", "panic", fmt.Sprint(r), "stack", string(debug.Stack()))
			err = internal.detailed()
		}
	}()
	return handler(srv, ss)
}
