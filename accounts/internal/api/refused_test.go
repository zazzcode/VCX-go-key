// key-only: accounts/internal/api/refused_test.go

package api

import (
	"bytes"
	"errors"
	"log/slog"
	"strings"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/zazzcode/VCX-go/accounts/internal/store"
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

	err := mappedError(t.Context(), errors.New("server selection error: no server reachable at 127.0.0.1:1"))
	st, ok := status.FromError(err)
	if !ok || st.Code() != codes.Internal || st.Message() != "Internal server error" {
		t.Errorf("the failure is answered %v, and not Internal with the lab's message", err)
	}
	if strings.Contains(err.Error(), "127.0.0.1:1") || !strings.Contains(logged.String(), "127.0.0.1:1") {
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
		"NotFound":        rpcauth.NotFound("There is no user u-nobody"),
		"InvalidArgument": rpcauth.InvalidArgument("id: value length must be at least 1"),
	} {
		if got := mappedError(t.Context(), answered); got != answered {
			t.Errorf("%s is answered %v, and not as it was shaped", name, got)
		}
	}
	if got := mappedError(t.Context(), nil); got != nil {
		t.Errorf("no error is answered %v", got)
	}
}

// TestAPreferenceTheAPICannotCarryIsAnErrorWithoutTheValue: a record's preference of a type JSON does not have is not
// carried. The error names the type, never the value, and the record is not answered.
func TestAPreferenceTheAPICannotCarryIsAnErrorWithoutTheValue(t *testing.T) {
	record := &store.User{ID: "u-bob", Preferences: bson.M{"theme": make(chan int)}}
	got, err := userMessage(record)
	if err == nil || got != nil {
		t.Fatalf("a record with a preference JSON cannot carry is answered %v, %v", got, err)
	}
	if !strings.Contains(err.Error(), "chan int") {
		t.Errorf("the error %q does not name the type", err)
	}
	answer := mappedError(t.Context(), err)
	if st, ok := status.FromError(answer); !ok || st.Code() != codes.Internal || strings.Contains(answer.Error(), "chan int") {
		t.Errorf("the record is answered %v: not Internal, or with the reason in it", answer)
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
