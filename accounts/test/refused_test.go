// key-only: accounts/test/refused_test.go

//go:build integration

package test

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	"github.com/zazzcode/VCX-go/accounts/internal/server"
	"github.com/zazzcode/VCX-go/accounts/internal/store"
	"github.com/zazzcode/VCX-go/internal/labdata"
	"github.com/zazzcode/VCX-go/internal/labnet"
	"github.com/zazzcode/VCX-go/internal/labtls"
	"github.com/zazzcode/VCX-go/internal/rpcauth"

	accountsv1 "github.com/zazzcode/VCX-go/proto/accounts/v1"
	commonv1 "github.com/zazzcode/VCX-go/proto/common/v1"
)

// TestTheToolsCertificateIsRefused: the tool is a stranger to the service. Its certificate is valid, and neither the
// run's token nor a user's changes anything, since the table reads the certificate: PermissionDenied, with the lab's
// detail, on the service's own calls, on the lab's and on the probe's, the probe's stream included, which the stream
// chain answers as the unary chain answers a call.
func TestTheToolsCertificateIsRefused(t *testing.T) {
	h := start(t)
	accounts := accountsv1.NewAccountsClient(h.Tool())
	lab := commonv1.NewLabClient(h.Tool())
	probe := grpc_health_v1.NewHealthClient(h.Tool())
	user, admin, system := asUser(t, h, "u-bob"), asUser(t, h, "u-admin"), h.AsGateway(t.Context())
	watch := func() error {
		stream, err := probe.Watch(t.Context(), &grpc_health_v1.HealthCheckRequest{})
		if err != nil {
			return err
		}
		_, err = stream.Recv()
		return err
	}
	for name, call := range map[string]func() error{
		"Accounts/CurrentUser":        func() error { _, err := accounts.CurrentUser(user, &accountsv1.CurrentUserRequest{}); return err },
		"Accounts/GetUser":            func() error { _, err := accounts.GetUser(admin, &accountsv1.GetUserRequest{Id: "u-bob"}); return err },
		"Lab/Health":                  func() error { _, err := lab.Health(system, &commonv1.HealthRequest{}); return err },
		"Lab/Reset":                   func() error { _, err := lab.Reset(system, &commonv1.ResetRequest{}); return err },
		"grpc.health.v1.Health/Check": func() error { _, err := probe.Check(t.Context(), &grpc_health_v1.HealthCheckRequest{}); return err },
		"grpc.health.v1.Health/Watch": watch,
	} {
		assertRefused(t, name, call(), codes.PermissionDenied, 403, "FORBIDDEN")
	}
	h.closed(t)
}

// TestTheStoresConnectionsAreTheDialers: every connection the store opens to the engine goes through the dialer it is
// given. A record of its own in the test's hand holds the engine's address, and nothing else.
func TestTheStoresConnectionsAreTheDialers(t *testing.T) {
	h := start(t)
	record := labnet.NewRecorder()
	origins, err := labnet.OriginsOf(h.Engine())
	if err != nil {
		t.Fatal(err)
	}
	other, err := store.Open(t.Context(), h.Engine(), record.Dialer(origins...))
	if err != nil {
		t.Fatalf("opening the store: %v", err)
	}
	if _, err := other.User(t.Context(), "u-bob"); err != nil {
		t.Fatalf("reading a user: %v", err)
	}
	if err := other.Close(t.Context()); err != nil {
		t.Fatalf("closing the store: %v", err)
	}
	dialed := record.Dialed()
	if len(dialed) == 0 {
		t.Fatalf("the record holds no address, and the store reached the engine")
	}
	for _, address := range dialed {
		if address != h.Engine() {
			t.Errorf("the record holds %q, and the store was to reach the engine alone, %s", address, h.Engine())
		}
	}
	if looked := record.LookedUp(); len(looked) != 0 {
		t.Errorf("the record holds names looked up, %q, and the engine's address is a number", looked)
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
	} {
		assertRefused(t, name, call(), codes.PermissionDenied, 403, "FORBIDDEN")
	}
	h.closed(t)
}

// TestACallWithoutATokenIsAnsweredUnauthenticated: the service's own calls are the gateway's to make for a caller a
// token names. Without a token, and with a token another secret signed, the caller is answered Unauthenticated, with
// the lab's detail, before any record is read.
func TestACallWithoutATokenIsAnsweredUnauthenticated(t *testing.T) {
	h := start(t)
	accounts := accountsv1.NewAccountsClient(h.Gateway())
	plain := t.Context()
	now := time.Now()
	foreign, err := rpcauth.Issue([]byte("another-secret"), &rpcauth.Claims{
		Subject: "u-bob", Session: "another-session", Role: string(labdata.RoleUser), ExpiresAt: now.Add(time.Hour),
	}, now)
	if err != nil {
		t.Fatal(err)
	}
	signed := metadata.AppendToOutgoingContext(t.Context(), "authorization", "Bearer "+foreign)
	for name, call := range map[string]func() error{
		"Accounts/CurrentUser without a token":  func() error { _, err := accounts.CurrentUser(plain, &accountsv1.CurrentUserRequest{}); return err },
		"Accounts/GetUser without a token":      func() error { _, err := accounts.GetUser(plain, &accountsv1.GetUserRequest{Id: "u-bob"}); return err },
		"Accounts/CurrentUser, another's token": func() error { _, err := accounts.CurrentUser(signed, &accountsv1.CurrentUserRequest{}); return err },
		"Accounts/GetUser, another's token":     func() error { _, err := accounts.GetUser(signed, &accountsv1.GetUserRequest{Id: "u-bob"}); return err },
	} {
		assertRefused(t, name, call(), codes.Unauthenticated, 401, "UNAUTHENTICATED")
	}
	h.closed(t)
}

// TestGetUserIsRefusedToAUser: GetUser is an administrator's call. A user's token, and a token whose role the lab does
// not have, are answered PermissionDenied, with the lab's detail, for a user who is there as for one who is not.
func TestGetUserIsRefusedToAUser(t *testing.T) {
	h := start(t)
	accounts := accountsv1.NewAccountsClient(h.Gateway())
	user := asUser(t, h, "u-bob")
	stranger, err := h.AsUser(t.Context(), "u-bob", "OWNER")
	if err != nil {
		t.Fatal(err)
	}
	for name, call := range map[string]func() error{
		"GetUser as a user, for a user who is there": func() error { _, err := accounts.GetUser(user, &accountsv1.GetUserRequest{Id: "u-alice"}); return err },
		"GetUser as a user, for a user who is not":   func() error { _, err := accounts.GetUser(user, &accountsv1.GetUserRequest{Id: "u-nobody"}); return err },
		"GetUser as a user, for the caller":          func() error { _, err := accounts.GetUser(user, &accountsv1.GetUserRequest{Id: "u-bob"}); return err },
		"GetUser as a role the lab does not have": func() error {
			_, err := accounts.GetUser(stranger, &accountsv1.GetUserRequest{Id: "u-alice"})
			return err
		},
	} {
		assertRefused(t, name, call(), codes.PermissionDenied, 403, "FORBIDDEN")
	}
	h.closed(t)
}

// TestAnIdentifierOutsideTheRulesIsRefused: the identifier is validated before anything reads it. Empty, and longer
// than the API takes, it is answered InvalidArgument, with the lab's detail and a message that names the field.
func TestAnIdentifierOutsideTheRulesIsRefused(t *testing.T) {
	h := start(t)
	accounts := accountsv1.NewAccountsClient(h.Gateway())
	admin := asUser(t, h, "u-admin")
	for name, call := range map[string]func() error{
		"GetUser for no identifier": func() error { _, err := accounts.GetUser(admin, &accountsv1.GetUserRequest{}); return err },
		"GetUser for sixty-five characters": func() error {
			_, err := accounts.GetUser(admin, &accountsv1.GetUserRequest{Id: strings.Repeat("a", 65)})
			return err
		},
	} {
		err := call()
		assertRefused(t, name, err, codes.InvalidArgument, 400, "BAD_USER_INPUT")
		if st, ok := status.FromError(err); !ok || !strings.Contains(st.Message(), "id") {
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
	material, err := authority.Issue(labtls.Accounts)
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
	want := []string{"grpc.health.v1.Health", "vcx.accounts.v1.Accounts", "vcx.common.v1.Lab"}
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

// TestAMessageOverTheLimitIsRefused: a service takes no message over four mebibytes. The call is answered
// ResourceExhausted before a handler sees it.
func TestAMessageOverTheLimitIsRefused(t *testing.T) {
	h := start(t)
	_, err := accountsv1.NewAccountsClient(h.Gateway()).GetUser(asUser(t, h, "u-admin"), &accountsv1.GetUserRequest{Id: strings.Repeat("a", 5<<20)})
	if st, ok := status.FromError(err); !ok || st.Code() != codes.ResourceExhausted || !strings.Contains(st.Message(), "larger than max") {
		t.Errorf("a message of five mebibytes is answered %v, and not ResourceExhausted", err)
	}
	h.closed(t)
}

// asUser is a context carrying the fake user's token, signed by the run's secret: the caller is that user, in the
// role the fake data gives.
func asUser(t *testing.T, h *running, id string) context.Context {
	t.Helper()
	user, _ := labdata.ByID(id)
	ctx, err := h.AsUser(t.Context(), id, string(user.Role))
	if err != nil {
		t.Fatalf("AsUser %s: %v", id, err)
	}
	return ctx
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
