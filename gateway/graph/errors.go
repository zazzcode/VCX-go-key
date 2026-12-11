package graph

import (
	"context"
	"errors"

	"github.com/99designs/gqlgen/graphql"
	"github.com/vektah/gqlparser/v2/gqlerror"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	commonv1 "github.com/zazzcode/VCX-go/proto/common/v1"
)

// PresentError converts resolver and gRPC errors into GraphQL errors carrying VCX-nestjs's extensions.code values and
// never exposing a stack trace.
func PresentError(ctx context.Context, err error) *gqlerror.Error {
	var gqlErr *gqlerror.Error
	cause := err
	if errors.As(err, &gqlErr) && gqlErr.Err != nil {
		cause = gqlErr.Err
	}
	if st, ok := status.FromError(cause); ok {
		code, message := mapGRPCStatus(st)
		presented := graphql.DefaultErrorPresenter(ctx, err)
		presented.Message = message
		presented.Extensions = map[string]any{"code": code}
		return presented
	}
	if gqlErr != nil {
		presented := graphql.DefaultErrorPresenter(ctx, err)
		if presented.Extensions == nil {
			presented.Extensions = map[string]any{}
		}
		if _, ok := presented.Extensions["code"]; !ok {
			presented.Extensions["code"] = "INTERNAL_SERVER_ERROR"
		}
		delete(presented.Extensions, "stacktrace")
		return presented
	}
	return &gqlerror.Error{
		Message:    "Something went wrong",
		Path:       graphql.GetPath(ctx),
		Extensions: map[string]any{"code": "INTERNAL_SERVER_ERROR"},
	}
}

// mapGRPCStatus extracts VCX-nestjs's GraphQL extensions.code and message from a gRPC status, preferring an attached
// vcx.common.v1.ErrorDetail when present and falling back to the gRPC code table.
func mapGRPCStatus(st *status.Status) (code, message string) {
	if detail := errorDetailOf(st); detail != nil {
		msg := detail.GetMessage()
		if msg == "" {
			msg = st.Message()
		}
		if c := detail.GetCode(); c != "" {
			return c, msg
		}
		if sc := detail.GetStatusCode(); sc != 0 {
			return gqlCodeForHTTP(sc), msg
		}
		return gqlCodeForGRPC(st.Code()), msg
	}

	code = gqlCodeForGRPC(st.Code())
	switch st.Code() {
	case codes.Unavailable, codes.DeadlineExceeded:
		return code, "Service unavailable"
	case codes.Internal, codes.Unknown, codes.DataLoss, codes.Aborted, codes.Canceled, codes.OutOfRange, codes.Unimplemented:
		return code, "Something went wrong"
	default:
		if st.Message() != "" {
			return code, st.Message()
		}
		return code, "Something went wrong"
	}
}

// errorDetailOf returns the first vcx.common.v1.ErrorDetail attached to st, or nil when none is present.
func errorDetailOf(st *status.Status) *commonv1.ErrorDetail {
	for _, one := range st.Details() {
		if detail, ok := one.(*commonv1.ErrorDetail); ok {
			return detail
		}
	}
	return nil
}

// gqlCodeForHTTP matches VCX-nestjs's CODE_BY_STATUS in libs/graphql/src/errors.ts: 400/422 -> BAD_USER_INPUT,
// 401 -> UNAUTHENTICATED, 403 -> FORBIDDEN, 404 -> NOT_FOUND, 409 -> CONFLICT, 503 -> SERVICE_UNAVAILABLE, and any
// other status (including 429) -> INTERNAL_SERVER_ERROR.
func gqlCodeForHTTP(httpStatus int32) string {
	switch httpStatus {
	case 400, 422:
		return "BAD_USER_INPUT"
	case 401:
		return "UNAUTHENTICATED"
	case 403:
		return "FORBIDDEN"
	case 404:
		return "NOT_FOUND"
	case 409:
		return "CONFLICT"
	case 503:
		return "SERVICE_UNAVAILABLE"
	default:
		return "INTERNAL_SERVER_ERROR"
	}
}

// gqlCodeForGRPC maps a gRPC status code without an ErrorDetail to VCX-nestjs's extensions.code.
func gqlCodeForGRPC(c codes.Code) string {
	switch c {
	case codes.Unauthenticated:
		return "UNAUTHENTICATED"
	case codes.PermissionDenied:
		return "FORBIDDEN"
	case codes.InvalidArgument:
		return "BAD_USER_INPUT"
	case codes.NotFound:
		return "NOT_FOUND"
	case codes.AlreadyExists, codes.FailedPrecondition:
		return "CONFLICT"
	case codes.Unavailable, codes.DeadlineExceeded:
		return "SERVICE_UNAVAILABLE"
	default:
		return "INTERNAL_SERVER_ERROR"
	}
}
