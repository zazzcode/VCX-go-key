// Package rest holds the gateway's REST handlers: health, reset, pass-through endpoints, and stubs for the routes not
// answering yet.
package rest

import (
	"encoding/json"
	"net/http"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/zazzcode/VCX-go/gateway/clients"
	commonv1 "github.com/zazzcode/VCX-go/proto/common/v1"
)

// Handlers holds the shared service clients for REST endpoints. No per-request state is stored on it.
type Handlers struct {
	Clients *clients.Clients
}

// errorBody is VCX-nestjs's REST error payload.
type errorBody struct {
	StatusCode int    `json:"statusCode"`
	Message    string `json:"message"`
	Error      string `json:"error,omitempty"`
}

// nodeReasons are the reason phrases of the HTTP statuses where Node's table, which VCX-nestjs writes, differs from Go's.
var nodeReasons = map[int]string{
	http.StatusRequestEntityTooLarge:        "Payload Too Large",
	http.StatusRequestURITooLong:            "URI Too Long",
	http.StatusRequestedRangeNotSatisfiable: "Range Not Satisfiable",
}

// StatusText is the reason phrase VCX-nestjs writes with an HTTP status, Node's table: "Payload Too Large" for 413,
// where Go's table holds the older phrase.
func StatusText(code int) string {
	if reason, ok := nodeReasons[code]; ok {
		return reason
	}
	return http.StatusText(code)
}

// WriteError answers an error of the gateway's own in VCX-nestjs's REST shape: the status, the message and the reason
// phrase. It is the one writer of that shape beside writeGRPCError.
func WriteError(w http.ResponseWriter, code int, message string) {
	writeJSON(w, code, errorBody{StatusCode: code, Message: message, Error: StatusText(code)})
}

// writeJSON serializes body as JSON with the given HTTP status code.
func writeJSON(w http.ResponseWriter, statusCode int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(statusCode)
	_ = json.NewEncoder(w).Encode(body)
}

// NotImplemented answers 501 Not Implemented in VCX-nestjs's REST error shape without calling any backend service.
func NotImplemented(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusNotImplemented, errorBody{
		StatusCode: http.StatusNotImplemented,
		Message:    "Not implemented",
		Error:      StatusText(http.StatusNotImplemented),
	})
}

// writeGRPCError maps a gRPC error to VCX-nestjs's HTTP status and JSON error body, preferring an attached
// vcx.common.v1.ErrorDetail when present and never writing a stack trace.
func writeGRPCError(w http.ResponseWriter, err error) {
	st, ok := status.FromError(err)
	if !ok {
		writeJSON(w, http.StatusInternalServerError, errorBody{
			StatusCode: http.StatusInternalServerError,
			Message:    "Something went wrong",
		})
		return
	}
	for _, one := range st.Details() {
		if detail, ok := one.(*commonv1.ErrorDetail); ok {
			code := int(detail.GetStatusCode())
			if code == 0 {
				code = httpStatusForGRPC(st.Code())
			}
			msg := detail.GetMessage()
			if msg == "" {
				msg = st.Message()
			}
			errText := detail.GetError()
			if errText == "" && code != http.StatusInternalServerError {
				errText = StatusText(code)
			}
			writeJSON(w, code, errorBody{StatusCode: code, Message: msg, Error: errText})
			return
		}
	}
	code := httpStatusForGRPC(st.Code())
	switch st.Code() {
	case codes.Unavailable, codes.DeadlineExceeded:
		writeJSON(w, code, errorBody{
			StatusCode: code,
			Message:    "Service unavailable",
			Error:      StatusText(code),
		})
	case codes.Unauthenticated, codes.PermissionDenied, codes.InvalidArgument, codes.NotFound, codes.AlreadyExists, codes.FailedPrecondition, codes.ResourceExhausted:
		msg := st.Message()
		if msg == "" {
			msg = StatusText(code)
		}
		writeJSON(w, code, errorBody{
			StatusCode: code,
			Message:    msg,
			Error:      StatusText(code),
		})
	default:
		writeJSON(w, http.StatusInternalServerError, errorBody{
			StatusCode: http.StatusInternalServerError,
			Message:    "Something went wrong",
		})
	}
}

func httpStatusForGRPC(c codes.Code) int {
	switch c {
	case codes.Unauthenticated:
		return http.StatusUnauthorized
	case codes.PermissionDenied:
		return http.StatusForbidden
	case codes.InvalidArgument:
		return http.StatusBadRequest
	case codes.NotFound:
		return http.StatusNotFound
	case codes.AlreadyExists, codes.FailedPrecondition:
		return http.StatusConflict
	case codes.Unavailable, codes.DeadlineExceeded:
		return http.StatusServiceUnavailable
	case codes.ResourceExhausted:
		return http.StatusTooManyRequests
	default:
		return http.StatusInternalServerError
	}
}
