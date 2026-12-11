// key-only: notifications/test/refused_test.go

//go:build integration

package test

import (
	"slices"
	"strings"
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/encoding/protowire"
	"google.golang.org/protobuf/proto"

	"github.com/zazzcode/VCX-go/internal/labtls"
	"github.com/zazzcode/VCX-go/internal/rpcauth"
	"github.com/zazzcode/VCX-go/notifications/internal/server"
	commonv1 "github.com/zazzcode/VCX-go/proto/common/v1"
	notificationsv1 "github.com/zazzcode/VCX-go/proto/notifications/v1"
)

// TestTheToolsCertificateIsRefused: the tool is a stranger to the service. Its certificate is valid, and the run's
// token in its hand changes nothing, since the table reads the certificate: PermissionDenied, with the lab's detail, on
// the service's own call, on the lab's two and on the probe's, the probe's stream included, which the stream chain
// answers as the unary chain answers a call.
func TestTheToolsCertificateIsRefused(t *testing.T) {
	h := start(t)
	notifications := notificationsv1.NewNotificationsClient(h.Tool())
	lab := commonv1.NewLabClient(h.Tool())
	probe := grpc_health_v1.NewHealthClient(h.Tool())
	plain, system := t.Context(), h.AsGateway(t.Context())
	watch := func() error {
		stream, err := probe.Watch(t.Context(), &grpc_health_v1.HealthCheckRequest{})
		if err != nil {
			return err
		}
		_, err = stream.Recv()
		return err
	}
	for name, call := range map[string]func() error{
		"Notifications/ListAnnouncements": func() error {
			_, err := notifications.ListAnnouncements(plain, &notificationsv1.ListAnnouncementsRequest{})
			return err
		},
		"Notifications/UserAlerts": func() error {
			_, err := notifications.UserAlerts(system, &notificationsv1.UserAlertsRequest{UserId: "u-alice"})
			return err
		},
		"Lab/Health":                  func() error { _, err := lab.Health(system, &commonv1.HealthRequest{}); return err },
		"Lab/Reset":                   func() error { _, err := lab.Reset(system, &commonv1.ResetRequest{}); return err },
		"grpc.health.v1.Health/Check": func() error { _, err := probe.Check(t.Context(), &grpc_health_v1.HealthCheckRequest{}); return err },
		"grpc.health.v1.Health/Watch": watch,
	} {
		assertRefused(t, name, call(), codes.PermissionDenied, 403, "FORBIDDEN")
	}
	h.closed(t)
}

// TestTheLabsCallsAskForTheRunsToken: the gateway's certificate does not make a call the gateway's. Lab/Health and
// Lab/Reset without the token, and with a token that is not the run's, are refused PermissionDenied, with the lab's
// detail.
func TestTheLabsCallsAskForTheRunsToken(t *testing.T) {
	h := start(t)
	lab := commonv1.NewLabClient(h.Gateway())
	plain := t.Context()
	other := metadata.AppendToOutgoingContext(t.Context(), rpcauth.InternalTokenHeader, "not-the-run's-token")
	for name, call := range map[string]func() error{
		"Lab/Health without the token":  func() error { _, err := lab.Health(plain, &commonv1.HealthRequest{}); return err },
		"Lab/Reset without the token":   func() error { _, err := lab.Reset(plain, &commonv1.ResetRequest{}); return err },
		"Lab/Health with another token": func() error { _, err := lab.Health(other, &commonv1.HealthRequest{}); return err },
		"Lab/Reset with another token":  func() error { _, err := lab.Reset(other, &commonv1.ResetRequest{}); return err },
		"Notifications/UserAlerts without the token": func() error {
			_, err := notificationsv1.NewNotificationsClient(h.Gateway()).UserAlerts(plain, &notificationsv1.UserAlertsRequest{UserId: "u-alice"})
			return err
		},
		"Notifications/UserAlerts with another token": func() error {
			_, err := notificationsv1.NewNotificationsClient(h.Gateway()).UserAlerts(other, &notificationsv1.UserAlertsRequest{UserId: "u-alice"})
			return err
		},
	} {
		assertRefused(t, name, call(), codes.PermissionDenied, 403, "FORBIDDEN")
	}
	for name, userID := range map[string]string{
		"empty user_id":      "",
		"sixty-five letters": strings.Repeat("a", 65),
	} {
		_, err := notificationsv1.NewNotificationsClient(h.Gateway()).UserAlerts(h.AsGateway(t.Context()), &notificationsv1.UserAlertsRequest{UserId: userID})
		assertRefused(t, "UserAlerts with "+name, err, codes.InvalidArgument, 400, "BAD_USER_INPUT")
	}
	h.closed(t)
}

// TestAPageOutsideTheRulesIsRefused: the page is validated before anything reads it. A limit over two hundred and a
// negative offset are answered InvalidArgument, with the lab's detail and a message that names the field.
func TestAPageOutsideTheRulesIsRefused(t *testing.T) {
	h := start(t)
	notifications := notificationsv1.NewNotificationsClient(h.Gateway())
	for name, page := range map[string]*commonv1.Page{
		"a limit of two hundred and one": {Limit: 201},
		"a limit of minus one":           {Limit: -1},
		"an offset of minus one":         {Offset: -1},
	} {
		err := func() error {
			_, err := notifications.ListAnnouncements(t.Context(), &notificationsv1.ListAnnouncementsRequest{Page: page})
			return err
		}()
		assertRefused(t, "ListAnnouncements, "+name, err, codes.InvalidArgument, 400, "BAD_USER_INPUT")
		if st, ok := status.FromError(err); !ok || !strings.Contains(st.Message(), "page") {
			t.Errorf("%s is answered %v, whose message does not name the field", name, err)
		}
	}
	h.closed(t)
}

// TestNoReflectionIsServed: the server holds the three services a service of the lab serves and no other. On the
// wire, the reflection stream is answered Unimplemented, as a method nobody serves is.
func TestNoReflectionIsServed(t *testing.T) {
	authority, err := labtls.NewAuthority()
	if err != nil {
		t.Fatal(err)
	}
	material, err := authority.Issue(labtls.Notifications)
	if err != nil {
		t.Fatal(err)
	}
	srv := server.New(server.Options{
		Material: material, InternalToken: []byte("the-run's-token"), Verifier: rpcauth.NewVerifier([]byte("the-run's-secret"), nil),
	})
	var served []string
	for name := range srv.GetServiceInfo() {
		served = append(served, name)
	}
	slices.Sort(served)
	want := []string{"grpc.health.v1.Health", "vcx.common.v1.Lab", "vcx.notifications.v1.Notifications"}
	if !slices.Equal(served, want) {
		t.Errorf("the server serves %q, and not the lab's three services %q", served, want)
	}

	h := start(t)
	stream, err := h.Gateway().NewStream(h.AsGateway(t.Context()), &grpc.StreamDesc{
		StreamName: "ServerReflectionInfo", ServerStreams: true, ClientStreams: true,
	}, "/grpc.reflection.v1.ServerReflection/ServerReflectionInfo")
	if err != nil {
		t.Fatalf("opening the reflection stream: %v", err)
	}
	err = stream.SendMsg(&grpc_health_v1.HealthCheckRequest{})
	if err == nil {
		err = stream.RecvMsg(&grpc_health_v1.HealthCheckRequest{})
	}
	if st, ok := status.FromError(err); !ok || st.Code() != codes.Unimplemented || !strings.Contains(st.Message(), "unknown service") {
		t.Errorf("the reflection stream is answered %v, and not Unimplemented for an unknown service", err)
	}
	h.closed(t)
}

// TestAMessageOverTheLimitIsRefused: a service takes no message over four mebibytes. The service's one request has two
// numbers, so the message is five mebibytes in a field no schema of the API has: a caller's own writing, which the call
// carries as it is, and which is answered ResourceExhausted before a handler sees it.
func TestAMessageOverTheLimitIsRefused(t *testing.T) {
	h := start(t)
	request := &notificationsv1.ListAnnouncementsRequest{}
	raw := protowire.AppendBytes(protowire.AppendTag(nil, 9999, protowire.BytesType), make([]byte, 5<<20))
	if err := proto.Unmarshal(raw, request); err != nil {
		t.Fatalf("the request by hand: %v", err)
	}
	_, err := notificationsv1.NewNotificationsClient(h.Gateway()).ListAnnouncements(t.Context(), request)
	if st, ok := status.FromError(err); !ok || st.Code() != codes.ResourceExhausted || !strings.Contains(st.Message(), "larger than max") {
		t.Errorf("a message of five mebibytes is answered %v, and not ResourceExhausted", err)
	}
	h.closed(t)
}

// assertRefused fails unless the call is answered with the code, carrying the lab's detail: the status, the class and
// the API's code the first lab gave a client for it.
func assertRefused(t *testing.T, call string, err error, want codes.Code, httpStatus int32, code string) {
	t.Helper()
	st, ok := status.FromError(err)
	detail := detailOf(err)
	if !ok || st.Code() != want || detail == nil || detail.GetStatusCode() != httpStatus || detail.GetCode() != code {
		t.Errorf("%s is answered %v (detail %v), and not %s, %d, %s", call, err, detail, want, httpStatus, code)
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
