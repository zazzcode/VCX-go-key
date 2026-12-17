// key-only: notifications/internal/api/safe_paths_test.go

package api

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"os"
	"os/exec"
	"reflect"
	"slices"
	"strings"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"

	"github.com/zazzcode/VCX-go/internal/labconfig"
	"github.com/zazzcode/VCX-go/internal/labconfig/labmode"
	"github.com/zazzcode/VCX-go/internal/labnet"
	"github.com/zazzcode/VCX-go/internal/rpcauth"
	"github.com/zazzcode/VCX-go/notifications/internal/seed"
	"github.com/zazzcode/VCX-go/notifications/internal/server"
	"github.com/zazzcode/VCX-go/notifications/internal/store"
	commonv1 "github.com/zazzcode/VCX-go/proto/common/v1"
	notificationsv1 "github.com/zazzcode/VCX-go/proto/notifications/v1"
)

// paths is an interface of this test's own: the operations the test calls on whichever handlers it is given, the
// handlers' own or the key-only type over them.
type paths interface {
	ListAnnouncements(ctx context.Context, req *notificationsv1.ListAnnouncementsRequest) (*notificationsv1.ListAnnouncementsResponse, error)
	UserAlerts(ctx context.Context, req *notificationsv1.UserAlertsRequest) (*notificationsv1.UserAlertsResponse, error)
}

// A call is one a caller makes to the handlers, as this test makes it on handlers over an empty store: an invalid
// request, which the operation refuses before the store is asked, or one the empty store answers.
type call struct {
	name string
	code codes.Code // what the handlers answer
	ask  func(ctx context.Context, h paths) (proto.Message, error)
}

// TestWithSafePaths: in each mode the function writes one line naming it. Told vulnerable, it answers the options it was
// given, the very handlers in them. Told safe or told nothing, it answers options whose handlers are of the key-only type,
// over the very handlers given, and they answer, through an interface of this test's own, what the handlers answer to the
// same call: the pattern's operation and one reached through the embedding. Every other field is as it came (001a AC4).
func TestWithSafePaths(t *testing.T) {
	kept, err := store.Open(t.Context())
	if err != nil {
		t.Fatalf("opening a store: %v", err)
	}
	t.Cleanup(func() { _ = kept.Close(context.Background()) })
	handlers, err := New(kept, labnet.NewRecorder(), seed.Receiver)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	given := server.Options{
		InternalToken: []byte("the token of the system, for the test"),
		Verifier:      rpcauth.NewVerifier([]byte("a secret of the test's own"), nil),
		Notifications: handlers,
		Lab:           handlers,
	}
	calls := []call{
		{"ListAnnouncements, the pattern's operation", codes.InvalidArgument, func(ctx context.Context, h paths) (proto.Message, error) {
			return h.ListAnnouncements(ctx, &notificationsv1.ListAnnouncementsRequest{Page: &commonv1.Page{Limit: 201}})
		}},
		{"UserAlerts, reached through the embedding", codes.OK, func(ctx context.Context, h paths) (proto.Message, error) {
			return h.UserAlerts(ctx, &notificationsv1.UserAlertsRequest{UserId: "u-alice"})
		}},
	}
	for _, c := range []struct {
		name       string
		values     labconfig.Values
		vulnerable bool
	}{
		{"nothing in the variable", labconfig.Values{}, false},
		{"safe", labconfig.Values{labmode.Var: labmode.Safe}, false},
		{"vulnerable", labconfig.Values{labmode.Var: labmode.Vulnerable}, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			var logged bytes.Buffer
			before := slog.Default()
			slog.SetDefault(slog.New(slog.NewTextHandler(&logged, nil)))
			t.Cleanup(func() { slog.SetDefault(before) })

			got := WithSafePaths(given, c.values)
			mode := labmode.Safe
			if c.vulnerable {
				mode = labmode.Vulnerable
			}
			if n := strings.Count(logged.String(), `msg="notifications runs" mode=`+mode); n != 1 || strings.Count(logged.String(), "notifications runs") != 1 {
				t.Errorf("%d line(s) of the log name the mode %s, where exactly one was expected; the log holds:\n%s", n, mode, logged.String())
			}
			safe, is := got.Notifications.(*safeServer)
			if c.vulnerable {
				if is || got.Notifications != notificationsv1.NotificationsServer(handlers) {
					t.Fatalf("told vulnerable, the handlers answered are %T; the very handlers given were expected", got.Notifications)
				}
			} else if !is || safe.Server != handlers {
				t.Fatalf("told %s, the handlers answered are %T; the key-only type over the very handlers given was expected", mode, got.Notifications)
			}
			// Every other field as it came.
			rest, want := got, given
			rest.Notifications, want.Notifications = nil, nil
			if !reflect.DeepEqual(rest, want) {
				t.Errorf("told %s, the options answered differ from those given beyond the handlers:\n%+v\n%+v", mode, rest, want)
			}
			if c.vulnerable {
				return
			}
			for _, one := range calls {
				fromHandlers, errHandlers := one.ask(t.Context(), handlers)
				if status.Code(errHandlers) != one.code {
					t.Fatalf("%s: the handlers answer %v; %s was expected, the call ending before the store", one.name, errHandlers, one.code)
				}
				fromSafe, errSafe := one.ask(t.Context(), safe)
				if status.Code(errSafe) != status.Code(errHandlers) || status.Convert(errSafe).Message() != status.Convert(errHandlers).Message() ||
					!proto.Equal(fromSafe, fromHandlers) {
					t.Errorf("%s: the key-only handlers answer %v, %v; the handlers answer %v, %v", one.name, fromSafe, errSafe, fromHandlers, errHandlers)
				}
			}
		})
	}
}

// endsNow is set on the run of go test that the test below starts: it tells the test in that run that it is the process
// to be ended.
const endsNow = "SAFE_PATHS_TEST_ENDS_NOW"

// notOurs stands for handlers that are not the service's own, which no start gives.
type notOurs struct {
	notificationsv1.UnimplementedNotificationsServer
}

// TestWithSafePathsEndsTheProcessWhenTheHandlersAreNotItsOwn: told safe, and given handlers of another type, the function
// ends the process with the status 1 after one line naming what it found, as a wrong value of the variable does (001a D-1).
// A process cannot be ended and its test go on, so it is proven on a process of its own, as labmode's test proves Read.
func TestWithSafePathsEndsTheProcessWhenTheHandlersAreNotItsOwn(t *testing.T) {
	if os.Getenv(endsNow) != "" {
		// The process to be ended, with a logger whose line holds no moment.
		slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, nil)))
		_ = WithSafePaths(server.Options{Notifications: notOurs{}}, labconfig.Values{})
		os.Exit(0) // the function answered: the test that started this run reads a status that is not 1
	}
	goBin, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(t.Context(), goBin, "test", "-count=1", "-run", "^TestWithSafePathsEndsTheProcessWhenTheHandlersAreNotItsOwn$", ".")
	// The run is told safe, whatever the environment of this process holds: a suite may run with the lab vulnerable.
	cmd.Env = append(slices.DeleteFunc(slices.Clone(os.Environ()), func(one string) bool {
		return strings.HasPrefix(one, "GOWORK=") || strings.HasPrefix(one, labmode.Var+"=")
	}), "GOWORK=off", labmode.Var+"="+labmode.Safe, endsNow+"=1")
	out, err := cmd.CombinedOutput()
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 1 {
		t.Fatalf("the run of go test answered %v, and its process was to end with the status 1; it wrote:\n%s", err, out)
	}
	if strings.Contains(string(out), "--- FAIL") {
		t.Fatalf("the test failed in the run instead of its process being ended; it wrote:\n%s", out)
	}
	// The line, once: what the process wrote of the refusal, naming what it found.
	want := `level=ERROR msg="notifications cannot start" error="the handlers are api.notOurs, and not the service's own"`
	if n := strings.Count(string(out), want); n != 1 {
		t.Errorf("%d line(s) of the run hold %q, where exactly one was expected; it wrote:\n%s", n, want, out)
	}
	if n := strings.Count(string(out), "notifications cannot start"); n != 1 {
		t.Errorf("%d line(s) of the run name the refusal, where one was expected; it wrote:\n%s", n, out)
	}
}
