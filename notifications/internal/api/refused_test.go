// key-only: notifications/internal/api/refused_test.go

package api

import (
	"bytes"
	"errors"
	"log/slog"
	"strings"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/zazzcode/VCX-go/internal/rpcauth"
	commonv1 "github.com/zazzcode/VCX-go/proto/common/v1"
)

// TestAFailureOfTheServiceIsAnsweredWithoutItsError: an error a handler did not shape is answered Internal, with the
// lab's detail and none of the error in it; the error is written to the log, where the service's own reads it.
func TestAFailureOfTheServiceIsAnsweredWithoutItsError(t *testing.T) {
	var logged bytes.Buffer
	before := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logged, nil)))
	t.Cleanup(func() { slog.SetDefault(before) })

	err := mappedError(t.Context(), errors.New("database is locked (5) (SQLITE_BUSY)"))
	st, ok := status.FromError(err)
	if !ok || st.Code() != codes.Internal || st.Message() != "Internal server error" {
		t.Errorf("the failure is answered %v, and not Internal with the lab's message", err)
	}
	if strings.Contains(err.Error(), "SQLITE_BUSY") || !strings.Contains(logged.String(), "SQLITE_BUSY") {
		t.Errorf("the answer carries the error (%v) or the log does not (%q)", err, logged.String())
	}
	if detail := detailOf(err); detail == nil || detail.GetStatusCode() != 500 || detail.GetCode() != "INTERNAL_SERVER_ERROR" ||
		detail.GetError() != "Internal Server Error" {
		t.Errorf("the failure's answer carries the detail %v", detail)
	}
}

// TestAnAnswerAShapedIsGivenAsItIs: what a handler answered on purpose, a missing record or a caller it refuses, is
// given as it is, code, message and detail.
func TestAnAnswerAShapedIsGivenAsItIs(t *testing.T) {
	for name, answered := range map[string]error{
		"NotFound":        rpcauth.NotFound("There is no announcement 2"),
		"InvalidArgument": rpcauth.InvalidArgument("page.limit: value must be less than or equal to 200"),
	} {
		if got := mappedError(t.Context(), answered); got != answered {
			t.Errorf("%s is answered %v, and not as it was shaped", name, got)
		}
	}
	if got := mappedError(t.Context(), nil); got != nil {
		t.Errorf("no error is answered %v", got)
	}
}

// detailOf is the lab's ErrorDetail a status carries, or nil when it carries none.
func detailOf(err error) *commonv1.ErrorDetail {
	st, ok := status.FromError(err)
	if !ok {
		return nil
	}
	for _, one := range st.Details() {
		if detail, ok := one.(*commonv1.ErrorDetail); ok {
			return detail
		}
	}
	return nil
}
