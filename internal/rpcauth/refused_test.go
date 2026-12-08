// key-only: internal/rpcauth/refused_test.go

package rpcauth

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"

	"github.com/zazzcode/VCX-go/internal/labtls"
	commonv1 "github.com/zazzcode/VCX-go/proto/common/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// carried is the lab's ErrorDetail a status carries, or nil when it carries none.
func carried(t *testing.T, err error) *commonv1.ErrorDetail {
	t.Helper()
	st, ok := status.FromError(err)
	if !ok {
		t.Fatalf("%v is not a status", err)
	}
	var found *commonv1.ErrorDetail
	for _, one := range st.Details() {
		if d, ok := one.(*commonv1.ErrorDetail); ok {
			found = d
		}
	}
	return found
}

// TestARequestRefusedAsInputCarriesWhatTheClientIsAnswered: InvalidArgument is the status InvalidArgument, and its
// detail is the body the first lab gave a bad request, 400, "Bad Request" and BAD_USER_INPUT, with the message given.
func TestARequestRefusedAsInputCarriesWhatTheClientIsAnswered(t *testing.T) {
	err := InvalidArgument("id: value length must be between 1 and 64")
	if code := status.Code(err); code != codes.InvalidArgument {
		t.Errorf("the code is %s, not InvalidArgument", code)
	}
	st, _ := status.FromError(err)
	if st.Message() != "id: value length must be between 1 and 64" {
		t.Errorf("the message is %q", st.Message())
	}
	d := carried(t, err)
	if d == nil || d.GetStatusCode() != 400 || d.GetMessage() != st.Message() || d.GetError() != "Bad Request" || d.GetCode() != "BAD_USER_INPUT" {
		t.Errorf("the detail is %v, not 400, the message, \"Bad Request\" and \"BAD_USER_INPUT\"", d)
	}
}

// TestAMissingRecordCarriesWhatTheClientIsAnswered: NotFound is the status NotFound, and its detail is 404, "Not Found"
// and NOT_FOUND, with the message given.
func TestAMissingRecordCarriesWhatTheClientIsAnswered(t *testing.T) {
	err := NotFound("There is no user u-nobody")
	if code := status.Code(err); code != codes.NotFound {
		t.Errorf("the code is %s, not NotFound", code)
	}
	st, _ := status.FromError(err)
	if st.Message() != "There is no user u-nobody" {
		t.Errorf("the message is %q", st.Message())
	}
	d := carried(t, err)
	if d == nil || d.GetStatusCode() != 404 || d.GetMessage() != st.Message() || d.GetError() != "Not Found" || d.GetCode() != "NOT_FOUND" {
		t.Errorf("the detail is %v, not 404, the message, \"Not Found\" and \"NOT_FOUND\"", d)
	}
}

// TestAFailureKeepsItsErrorFromTheAnswerAndLogsIt: Internal answers Internal with the lab's detail, 500 and
// INTERNAL_SERVER_ERROR, and none of the error in it; the error is what the log holds.
func TestAFailureKeepsItsErrorFromTheAnswerAndLogsIt(t *testing.T) {
	var logged bytes.Buffer
	before := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logged, nil)))
	t.Cleanup(func() { slog.SetDefault(before) })

	err := errors.New("the engine did not answer: dial tcp 127.0.0.1:1: connection refused")
	answer := Internal(context.Background(), err)
	if code := status.Code(answer); code != codes.Internal {
		t.Errorf("the code is %s, not Internal", code)
	}
	st, _ := status.FromError(answer)
	if st.Message() != "Internal server error" || strings.Contains(answer.Error(), "127.0.0.1:1") {
		t.Errorf("the answer is %q: it is not the lab's own message, or it holds the error", answer.Error())
	}
	d := carried(t, answer)
	if d == nil || d.GetStatusCode() != 500 || d.GetMessage() != "Internal server error" || d.GetError() != "Internal Server Error" ||
		d.GetCode() != "INTERNAL_SERVER_ERROR" {
		t.Errorf("the detail is %v, not 500, the message, \"Internal Server Error\" and \"INTERNAL_SERVER_ERROR\"", d)
	}
	if !strings.Contains(logged.String(), "127.0.0.1:1") {
		t.Errorf("the log holds %q, and not the error", logged.String())
	}
}

// TestACallThatNamesNoCallerIsAnsweredAlike: Unauthenticated is the status Unauthenticated with the lab's detail, 401 and
// UNAUTHENTICATED, and two of them are the same answer: nothing tells a caller why its token was not taken.
func TestACallThatNamesNoCallerIsAnsweredAlike(t *testing.T) {
	err := Unauthenticated()
	if code := status.Code(err); code != codes.Unauthenticated {
		t.Errorf("the code is %s, not Unauthenticated", code)
	}
	st, _ := status.FromError(err)
	d := carried(t, err)
	if st.Message() != "Unauthorized" || d.GetStatusCode() != 401 || d.GetError() != "Unauthorized" || d.GetCode() != "UNAUTHENTICATED" {
		t.Errorf("the answer is %q with the detail %v", err.Error(), d)
	}
	if err.Error() != Unauthenticated().Error() {
		t.Errorf("two of the same answer differ: %q and %q", err.Error(), Unauthenticated().Error())
	}
}

// TestACallerAMethodIsNotForIsAnsweredForbidden: PermissionDenied is the status PermissionDenied with the lab's detail,
// 403 and FORBIDDEN, and it is the answer the chain gives a caller the table does not list: a handler's own answer and the
// chain's are one shape.
func TestACallerAMethodIsNotForIsAnsweredForbidden(t *testing.T) {
	err := PermissionDenied()
	if code := status.Code(err); code != codes.PermissionDenied {
		t.Errorf("the code is %s, not PermissionDenied", code)
	}
	st, _ := status.FromError(err)
	d := carried(t, err)
	if st.Message() != "Forbidden resource" || d.GetStatusCode() != 403 || d.GetError() != "Forbidden" || d.GetCode() != "FORBIDDEN" {
		t.Errorf("the answer is %q with the detail %v", err.Error(), d)
	}
	// The package's own service, called with the tool's certificate on a method its row keeps to another name.
	l := startRefused(t)
	chain := call(t.Context(), l.as(t, labtls.Tool), false, "Unary")
	if chain == nil || chain.Error() != err.Error() {
		t.Errorf("the chain answers %v, and the handler's answer is %v", chain, err)
	}
}
