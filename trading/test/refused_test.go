// key-only: trading/test/refused_test.go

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

	"github.com/zazzcode/VCX-go/internal/labnet"
	"github.com/zazzcode/VCX-go/internal/labtls"
	"github.com/zazzcode/VCX-go/internal/rpcauth"
	commonv1 "github.com/zazzcode/VCX-go/proto/common/v1"
	tradingv1 "github.com/zazzcode/VCX-go/proto/trading/v1"
	"github.com/zazzcode/VCX-go/trading/internal/server"
	"github.com/zazzcode/VCX-go/trading/internal/store"
)

// TestTheToolsCertificateIsRefused: the tool is a stranger to the service. Its certificate is valid, and the run's
// token in its hand changes nothing, since the table reads the certificate: PermissionDenied, with the lab's detail, on
// the service's own call, on the lab's two and on the probe's, the probe's stream included, which the stream chain
// answers as the unary chain answers a call.
func TestTheToolsCertificateIsRefused(t *testing.T) {
	h := start(t)
	trading := tradingv1.NewTradingClient(h.Tool())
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
		"Trading/ListMarkets": func() error { _, err := trading.ListMarkets(plain, &tradingv1.ListMarketsRequest{}); return err },
		"Trading/UserOrders": func() error {
			_, err := trading.UserOrders(system, &tradingv1.UserOrdersRequest{UserId: "u-alice"})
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

// TestTheStoresConnectionsAreTheDialers: every connection the store opens to the engine goes through the dialer it is
// given. A record of its own in the test's hand holds the engine's address for each, and nothing else.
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
	if _, err := other.List(t.Context(), "BTC"); err != nil {
		t.Fatalf("reading the markets: %v", err)
	}
	if err := other.Close(t.Context()); err != nil {
		t.Fatalf("closing the store: %v", err)
	}
	dialed := record.Dialed()
	if len(dialed) < 3 {
		t.Fatalf("the record holds %d addresses dialed, and the store opened three connections at least: %q", len(dialed), dialed)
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
		"Trading/UserOrders without the token": func() error {
			_, err := tradingv1.NewTradingClient(h.Gateway()).UserOrders(plain, &tradingv1.UserOrdersRequest{UserId: "u-alice"})
			return err
		},
		"Trading/UserOrders with another token": func() error {
			_, err := tradingv1.NewTradingClient(h.Gateway()).UserOrders(other, &tradingv1.UserOrdersRequest{UserId: "u-alice"})
			return err
		},
	} {
		assertRefused(t, name, call(), codes.PermissionDenied, 403, "FORBIDDEN")
	}
	for name, userID := range map[string]string{
		"empty user_id":      "",
		"sixty-five letters": strings.Repeat("a", 65),
	} {
		_, err := tradingv1.NewTradingClient(h.Gateway()).UserOrders(h.AsGateway(t.Context()), &tradingv1.UserOrdersRequest{UserId: userID})
		assertRefused(t, "UserOrders with "+name, err, codes.InvalidArgument, 400, "BAD_USER_INPUT")
	}
	h.closed(t)
}

// TestASymbolOutsideTheRulesIsRefused: the text is validated before anything reads it. Longer than the API takes, it is
// answered InvalidArgument, with the lab's detail and a message that names the field.
func TestASymbolOutsideTheRulesIsRefused(t *testing.T) {
	h := start(t)
	trading := tradingv1.NewTradingClient(h.Gateway())
	err := func() error {
		_, err := trading.ListMarkets(t.Context(), &tradingv1.ListMarketsRequest{Symbol: strings.Repeat("a", 33)})
		return err
	}()
	assertRefused(t, "ListMarkets for thirty-three characters", err, codes.InvalidArgument, 400, "BAD_USER_INPUT")
	if st, ok := status.FromError(err); !ok || !strings.Contains(st.Message(), "symbol") {
		t.Errorf("the call is answered %v, whose message does not name the field", err)
	}
	h.closed(t)
}

// TestTheWildcardsOfTheTextAreCharacters: the text asked for is matched as it is. A wildcard of a LIKE pattern in it
// is a character, and no symbol of the lab holds one: each of these answers no market, where the pattern read as a
// pattern would answer one or more.
func TestTheWildcardsOfTheTextAreCharacters(t *testing.T) {
	h := start(t)
	trading := tradingv1.NewTradingClient(h.Gateway())
	for _, text := range []string{"%", "_", `\`, "%%", "%USD%", "BTC%", "___", `\_`, "%' OR '1'='1' -- "} {
		answer, err := trading.ListMarkets(t.Context(), &tradingv1.ListMarketsRequest{Symbol: text})
		if err != nil {
			t.Errorf("ListMarkets for %q: %v", text, err)
		} else if len(answer.GetMarkets()) != 0 {
			t.Errorf("ListMarkets for %q answers %d markets, and no symbol holds that text: %v", text, len(answer.GetMarkets()), answer.GetMarkets())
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
	material, err := authority.Issue(labtls.Trading)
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
	want := []string{"grpc.health.v1.Health", "vcx.common.v1.Lab", "vcx.trading.v1.Trading"}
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
	_, err := tradingv1.NewTradingClient(h.Gateway()).ListMarkets(t.Context(), &tradingv1.ListMarketsRequest{Symbol: strings.Repeat("a", 5<<20)})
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
