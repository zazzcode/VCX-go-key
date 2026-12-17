package test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"strconv"
	"syscall"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"

	"github.com/zazzcode/VCX-go/gateway/graph"
	"github.com/zazzcode/VCX-go/gateway/rest"
	"github.com/zazzcode/VCX-go/gateway/server"
	"github.com/zazzcode/VCX-go/internal/labconfig"
	"github.com/zazzcode/VCX-go/internal/labtest"
	"github.com/zazzcode/VCX-go/internal/labtls"
	"github.com/zazzcode/VCX-go/internal/launcher"
	"github.com/zazzcode/VCX-go/internal/rpcauth"
	accountsv1 "github.com/zazzcode/VCX-go/proto/accounts/v1"
	commonv1 "github.com/zazzcode/VCX-go/proto/common/v1"
	notificationsv1 "github.com/zazzcode/VCX-go/proto/notifications/v1"
	tradingv1 "github.com/zazzcode/VCX-go/proto/trading/v1"
)

type running struct {
	*labtest.GatewayHarness
	folder        string
	open          bool
	accounts      *accountsStub
	trading       *tradingStub
	notifications *notificationsStub
}

// routeDependencies assembles the value the mux is read from, with the handlers and the resolver of no run: the routes
// are listed and no backend is called.
func routeDependencies() server.Dependencies {
	h := &rest.Handlers{}
	return server.Dependencies{
		Routes:   h,
		Resolver: &graph.Resolver{},
	}
}

type startOption func(labconfig.Values)

func withCallTimeout(d time.Duration) startOption {
	return func(v labconfig.Values) {
		v["GATEWAY_CALL_TIMEOUT"] = d.String()
	}
}

// startStubGRPC starts a stub service behind the chains of the lab, on a free port of the loopback, and stops it when
// the test ends. Each RPC that reaches it is counted before its chains decide anything.
func startStubGRPC(t *testing.T, run *launcher.Run, stub *stubBase, name labtls.Name, table rpcauth.Table, register func(*grpc.Server)) (*grpc.Server, int) {
	t.Helper()
	mat, err := run.Material(name)
	if err != nil {
		t.Fatalf("Material(%s): %v", name, err)
	}
	chains := rpcauth.NewChains(table, run.InternalToken(), rpcauth.NewVerifier(run.JWTSecret(), nil))
	srv := grpc.NewServer(
		grpc.Creds(credentials.NewTLS(labtls.ServerConfig(mat))),
		grpc.ChainUnaryInterceptor(append([]grpc.UnaryServerInterceptor{stub.arriving()}, chains.Unary...)...),
		grpc.ChainStreamInterceptor(chains.Stream...),
	)
	register(srv)
	ln, err := net.Listen("tcp", net.JoinHostPort(labconfig.Loopback, "0"))
	if err != nil {
		t.Fatalf("listen %s: %v", name, err)
	}
	go func() { _ = srv.Serve(ln) }()
	t.Cleanup(func() { srv.Stop() })
	return srv, ln.Addr().(*net.TCPAddr).Port
}

func startGateway(t *testing.T, opts ...startOption) *running {
	t.Helper()
	folder := labtest.OwnFolder(t)
	labtest.HoldsNothing(t, folder, "before the start")

	acc := &accountsStub{stubBase: newStubBase("accounts", "mongodb")}
	trd := &tradingStub{stubBase: newStubBase("trading", "mysql")}
	ntf := &notificationsStub{stubBase: newStubBase("notifications", "sqlite")}

	h, err := labtest.StartGateway(t.Context(), labtest.GatewaySpec{
		Backends: func(run *launcher.Run) (labconfig.Values, error) {
			acc.server, acc.port = startStubGRPC(t, run, &acc.stubBase, labtls.Accounts, rpcauth.Table{
				"/vcx.common.v1.Lab/Health":             {Callers: []labtls.Name{labtls.Gateway}, GatewayOnly: true},
				"/vcx.common.v1.Lab/Reset":              {Callers: []labtls.Name{labtls.Gateway}, GatewayOnly: true},
				"/vcx.accounts.v1.Accounts/CurrentUser": {Callers: []labtls.Name{labtls.Gateway}},
				"/vcx.accounts.v1.Accounts/GetUser":     {Callers: []labtls.Name{labtls.Gateway}},
			}, func(s *grpc.Server) {
				commonv1.RegisterLabServer(s, acc)
				accountsv1.RegisterAccountsServer(s, acc)
			})
			trd.server, trd.port = startStubGRPC(t, run, &trd.stubBase, labtls.Trading, rpcauth.Table{
				"/vcx.common.v1.Lab/Health":           {Callers: []labtls.Name{labtls.Gateway}, GatewayOnly: true},
				"/vcx.common.v1.Lab/Reset":            {Callers: []labtls.Name{labtls.Gateway}, GatewayOnly: true},
				"/vcx.trading.v1.Trading/ListMarkets": {Callers: []labtls.Name{labtls.Gateway}, Public: true},
				"/vcx.trading.v1.Trading/UserOrders":  {Callers: []labtls.Name{labtls.Gateway}, GatewayOnly: true},
			}, func(s *grpc.Server) {
				commonv1.RegisterLabServer(s, trd)
				tradingv1.RegisterTradingServer(s, trd)
			})
			ntf.server, ntf.port = startStubGRPC(t, run, &ntf.stubBase, labtls.Notifications, rpcauth.Table{
				"/vcx.common.v1.Lab/Health":                             {Callers: []labtls.Name{labtls.Gateway}, GatewayOnly: true},
				"/vcx.common.v1.Lab/Reset":                              {Callers: []labtls.Name{labtls.Gateway}, GatewayOnly: true},
				"/vcx.notifications.v1.Notifications/ListAnnouncements": {Callers: []labtls.Name{labtls.Gateway}, Public: true},
				"/vcx.notifications.v1.Notifications/UserAlerts":        {Callers: []labtls.Name{labtls.Gateway}, GatewayOnly: true},
			}, func(s *grpc.Server) {
				commonv1.RegisterLabServer(s, ntf)
				notificationsv1.RegisterNotificationsServer(s, ntf)
			})
			vals := labconfig.Values{
				"ACCOUNTS_PORT":      strconv.Itoa(acc.port),
				"TRADING_PORT":       strconv.Itoa(trd.port),
				"NOTIFICATIONS_PORT": strconv.Itoa(ntf.port),
			}
			for _, o := range opts {
				o(vals)
			}
			return vals, nil
		},
	}, labtest.Options{})
	if err != nil {
		t.Fatalf("StartGateway: %v", err)
	}
	r := &running{GatewayHarness: h, folder: folder, open: true, accounts: acc, trading: trd, notifications: ntf}
	t.Cleanup(func() {
		if !r.open {
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		if err := r.Close(ctx); err != nil {
			t.Errorf("cleanup Close: %v", err)
		}
	})
	return r
}

func (r *running) closed(t *testing.T) {
	t.Helper()
	pid, addr := r.Pid(), r.Addr()
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	err := r.Close(ctx)
	r.open = false
	if err != nil {
		t.Fatalf("Close: %v", err)
	}
	r.accounts.server.Stop()
	r.trading.server.Stop()
	r.notifications.server.Stop()
	if syscall.Kill(pid, 0) == nil {
		t.Errorf("gateway pid %d is still running after close", pid)
	}
	for _, dialed := range r.Record().Dialed() {
		if dialed != addr {
			t.Errorf("outbound record dialed %s, expected only %s", dialed, addr)
		}
	}
	if looked := r.Record().LookedUp(); len(looked) != 0 {
		t.Errorf("outbound record looked up %v, expected none", looked)
	}
	labtest.HoldsNothing(t, r.folder, "after the close")
}

type gqlResponse struct {
	Data   json.RawMessage `json:"data"`
	Errors []struct {
		Message    string         `json:"message"`
		Extensions map[string]any `json:"extensions"`
	} `json:"errors"`
}

func (r *running) doRequest(t *testing.T, ctx context.Context, method, path string, headers map[string]string, body []byte) (int, http.Header, []byte) {
	t.Helper()
	var reader io.Reader
	if body != nil {
		reader = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, r.URL()+path, reader)
	if err != nil {
		t.Fatalf("NewRequest %s %s: %v", method, path, err)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := r.Client().Do(req)
	if err != nil {
		t.Fatalf("Do %s %s: %v", method, path, err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("ReadAll %s %s: %v", method, path, err)
	}
	return resp.StatusCode, resp.Header, data
}

func (r *running) doGraphQL(t *testing.T, token, query string, vars map[string]any) (int, gqlResponse) {
	t.Helper()
	payload := map[string]any{"query": query}
	if vars != nil {
		payload["variables"] = vars
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	headers := map[string]string{"Content-Type": "application/json"}
	if token != "" {
		headers["Authorization"] = "Bearer " + token
	}
	code, _, data := r.doRequest(t, t.Context(), http.MethodPost, "/graphql", headers, raw)
	var parsed gqlResponse
	if err := json.Unmarshal(data, &parsed); err != nil {
		t.Fatalf("unmarshal GraphQL response (HTTP %d): %v\nbody: %s", code, err, data)
	}
	return code, parsed
}
