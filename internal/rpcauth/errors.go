package rpcauth

import (
	"context"
	"log/slog"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	commonv1 "github.com/zazzcode/VCX-go/proto/common/v1"
)

// A refusal is one the lab answers a caller: the gRPC code, and the fields of the body the first lab gave a client, which
// the gateway answers again (service-communication, section 9).
type refusal struct {
	code    codes.Code
	status  int32
	message string // what the client is told
	error   string // the first lab's class of the error
	name    string // the API's code of the error
}

var (
	unauthenticated = refusal{codes.Unauthenticated, 401, "Unauthorized", "Unauthorized", "UNAUTHENTICATED"}
	forbidden       = refusal{codes.PermissionDenied, 403, "Forbidden resource", "Forbidden", "FORBIDDEN"}
	invalid         = refusal{codes.InvalidArgument, 400, "", "Bad Request", "BAD_USER_INPUT"}
	missing         = refusal{codes.NotFound, 404, "", "Not Found", "NOT_FOUND"}
	internal        = refusal{codes.Internal, 500, "Internal server error", "Internal Server Error", "INTERNAL_SERVER_ERROR"}
)

// plain is the refusal as a status alone, carrying the message given.
func (r refusal) plain(message string) error {
	return status.New(r.code, message).Err()
}

// detailed is the refusal as a status with the lab's ErrorDetail attached: what a service answers, never a stack.
func (r refusal) detailed() error {
	return r.withMessage(r.message)
}

// withMessage is the refusal as a status carrying the message given and the lab's ErrorDetail.
func (r refusal) withMessage(message string) error {
	detail, err := status.New(r.code, message).WithDetails(&commonv1.ErrorDetail{
		StatusCode: r.status, Message: message, Error: r.error, Code: r.name,
	})
	if err != nil {
		return r.plain(message)
	}
	return detail.Err()
}

// InvalidArgument answers a request the service cannot take as it came: InvalidArgument, with the body the first lab
// gave a bad request. The message is for the client and says what is wrong with the request.
func InvalidArgument(message string) error {
	return invalid.withMessage(message)
}

// NotFound answers that the record asked for is not there: NotFound, with the body the first lab gave for a missing
// record. The message is for the client.
func NotFound(message string) error {
	return missing.withMessage(message)
}

// Unauthenticated answers a call that names no caller: Unauthenticated, with the body the first lab gave for one. The
// reason is not told, here any more than in the interceptors: a token missing, wrongly signed, out of its time or of a
// revoked session is refused alike.
func Unauthenticated() error {
	return unauthenticated.detailed()
}

// PermissionDenied answers a caller the method is not for, as a role check does: PermissionDenied, with the body the
// first lab gave for one.
func PermissionDenied() error {
	return forbidden.detailed()
}

// Internal answers a failure of the service's own: Internal, with the body the first lab gave for one, and none of the
// error in it. The error goes to the log, where a reader of the run finds it; a handler answers through this and never
// with the error as it came.
func Internal(ctx context.Context, err error) error {
	slog.ErrorContext(ctx, "a call failed", "error", err)
	return internal.detailed()
}
