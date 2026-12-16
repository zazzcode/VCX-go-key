package api

import (
	"context"

	"google.golang.org/grpc/status"

	"github.com/zazzcode/VCX-go/internal/rpcauth"
)

// mappedError is a handler's error as the caller receives it. A status a handler answered is given as it is, its refusal
// or its missing record included. Any other error is a failure of the service's own: Internal, with none of the error in
// the answer, and the error in the log.
func mappedError(ctx context.Context, err error) error {
	if err == nil {
		return nil
	}
	if _, ok := status.FromError(err); ok {
		return err
	}
	return rpcauth.Internal(ctx, err)
}
