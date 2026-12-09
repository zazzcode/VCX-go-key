// key-only: gateway/test/auth_test.go

package test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/zazzcode/VCX-go/internal/labdata"
	"github.com/zazzcode/VCX-go/internal/rpcauth"
	accountsv1 "github.com/zazzcode/VCX-go/proto/accounts/v1"
)

// TestAuthRefusalsThroughGateway proves AC7 through the gateway: me and GET /api/v1/profile/me without a token answer
// UNAUTHENTICATED / 401, and user(id) with a USER token answers FORBIDDEN.
func TestAuthRefusalsThroughGateway(t *testing.T) {
	r := startGateway(t)
	aliceToken, err := r.Token("u-alice", string(labdata.RoleUser))
	if err != nil {
		t.Fatal(err)
	}

	// me without token -> UNAUTHENTICATED
	_, resp := r.doGraphQL(t, "", `{ me { id } }`, nil)
	if len(resp.Errors) == 0 || resp.Errors[0].Extensions["code"] != "UNAUTHENTICATED" {
		t.Errorf("me without token = %+v, want UNAUTHENTICATED", resp.Errors)
	}

	// GET /api/v1/profile/me without token -> 401
	code, _, body := r.doRequest(t, t.Context(), http.MethodGet, "/api/v1/profile/me", nil, nil)
	if code != http.StatusUnauthorized {
		t.Errorf("GET /api/v1/profile/me without token: HTTP %d, want 401; body=%s", code, body)
	}

	// user(id) with USER token -> FORBIDDEN
	_, resp = r.doGraphQL(t, aliceToken, `{ user(id: "u-bob") { id } }`, nil)
	if len(resp.Errors) == 0 || resp.Errors[0].Extensions["code"] != "FORBIDDEN" {
		t.Errorf("user(id) with USER token = %+v, want FORBIDDEN", resp.Errors)
	}

	r.closed(t)
}

// TestRefusalErrorShapesMapped proves Unauthenticated, PermissionDenied, InvalidArgument, and ResourceExhausted map to
// VCX-nestjs's GraphQL extensions.code and REST HTTP status/body shapes.
func TestRefusalErrorShapesMapped(t *testing.T) {
	r := startGateway(t)
	cases := []struct {
		name       string
		err        error
		gqlCode    string
		httpStatus int
	}{
		{"Unauthenticated", status.Error(codes.Unauthenticated, "no token"), "UNAUTHENTICATED", http.StatusUnauthorized},
		{"PermissionDenied", status.Error(codes.PermissionDenied, "denied"), "FORBIDDEN", http.StatusForbidden},
		{"InvalidArgument", status.Error(codes.InvalidArgument, "bad input"), "BAD_USER_INPUT", http.StatusBadRequest},
		{"ResourceExhausted", status.Error(codes.ResourceExhausted, "rate limited"), "INTERNAL_SERVER_ERROR", http.StatusTooManyRequests},
	}
	for _, tc := range cases {
		r.trading.mu.Lock()
		r.trading.listMarketsErr = tc.err
		r.trading.mu.Unlock()

		_, resp := r.doGraphQL(t, "", `{ markets { symbol } }`, nil)
		if len(resp.Errors) == 0 || resp.Errors[0].Extensions["code"] != tc.gqlCode {
			t.Errorf("%s GraphQL = %+v, want %s", tc.name, resp.Errors, tc.gqlCode)
		}
		code, _, body := r.doRequest(t, t.Context(), http.MethodGet, "/api/v1/markets/ticker", nil, nil)
		if code != tc.httpStatus {
			t.Errorf("%s REST HTTP %d, want %d; body=%s", tc.name, code, tc.httpStatus, body)
		}
		var eb map[string]any
		if err := json.Unmarshal(body, &eb); err != nil || int(eb["statusCode"].(float64)) != tc.httpStatus {
			t.Errorf("%s REST body = %s", tc.name, body)
		}
	}
	r.closed(t)
}

// TestCallHelpersAllowlistHeadersAndStripInternalToken proves both GraphCall and RestCall forward only authorization
// and cookie, never arbitrary headers such as x-user-id or client-supplied x-internal-token.
func TestCallHelpersAllowlistHeadersAndStripInternalToken(t *testing.T) {
	r := startGateway(t)
	aliceToken, err := r.Token("u-alice", string(labdata.RoleUser))
	if err != nil {
		t.Fatal(err)
	}
	r.accounts.ResetCalls()

	injected := map[string]string{
		"Content-Type":     "application/json",
		"Authorization":    "Bearer " + aliceToken,
		"Cookie":           "vcx_session=abc",
		"X-User-Id":        "u-admin",
		"X-Forwarded-For":  "203.0.113.10",
		"X-Custom-Header":  "extra",
		"X-Internal-Token": "forged-token",
	}

	// GraphQL call through GraphCall
	gqlBody := []byte(`{"query":"{ me { id } }"}`)
	code, _, body := r.doRequest(t, t.Context(), http.MethodPost, "/graphql", injected, gqlBody)
	if code != http.StatusOK {
		t.Fatalf("GraphQL me: HTTP %d, body=%s", code, body)
	}

	// REST call through RestCall
	code, _, body = r.doRequest(t, t.Context(), http.MethodGet, "/api/v1/profile/me", injected, nil)
	if code != http.StatusOK {
		t.Fatalf("REST profile/me: HTTP %d, body=%s", code, body)
	}

	calls := r.accounts.Calls()
	if len(calls) != 2 {
		t.Fatalf("expected 2 accounts calls (GraphQL + REST), got %d", len(calls))
	}
	for i, c := range calls {
		if len(c.MD.Get("authorization")) != 1 || c.MD.Get("authorization")[0] != "Bearer "+aliceToken {
			t.Errorf("call %d missing authorization: %v", i, c.MD)
		}
		if len(c.MD.Get("cookie")) != 1 || c.MD.Get("cookie")[0] != "vcx_session=abc" {
			t.Errorf("call %d missing cookie: %v", i, c.MD)
		}
		for _, forbidden := range []string{"x-user-id", "x-forwarded-for", "x-custom-header", rpcauth.InternalTokenHeader} {
			if vals := c.MD.Get(forbidden); len(vals) > 0 {
				t.Errorf("call %d forwarded forbidden header %s=%v", i, forbidden, vals)
			}
		}
	}

	r.closed(t)
}

// TestClientCancellationEndsDownstreamCall proves canceling the client HTTP request cancels the downstream gRPC
// context in both GraphCall and RestCall.
func TestClientCancellationEndsDownstreamCall(t *testing.T) {
	r := startGateway(t)
	r.trading.mu.Lock()
	r.trading.hangMarkets = true
	r.trading.mu.Unlock()

	for _, tc := range []struct {
		name   string
		method string
		path   string
		body   []byte
	}{
		{"GraphCall", http.MethodPost, "/graphql", []byte(`{"query":"{ markets { symbol } }"}`)},
		{"RestCall", http.MethodGet, "/api/v1/markets/ticker", nil},
	} {
		ctx, cancel := context.WithCancel(t.Context())
		req, err := http.NewRequestWithContext(ctx, tc.method, r.URL()+tc.path, bytes.NewReader(tc.body))
		if err != nil {
			t.Fatal(err)
		}
		if tc.body != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		go func() {
			time.Sleep(150 * time.Millisecond)
			cancel()
		}()
		resp, err := r.Client().Do(req)
		if err == nil {
			_ = resp.Body.Close()
			t.Fatalf("%s: expected cancelled request error", tc.name)
		}
		if how, reported := r.trading.awaitEnd(); !reported || !errors.Is(how, context.Canceled) {
			t.Errorf("%s: downstream gRPC call context was not cancelled after client went away (reported %v: %v)", tc.name, reported, how)
		}
	}

	r.closed(t)
}

// TestStrictServerSettingsEnforced proves security headers and the two policies, 5 MiB body limit (413) with the first
// lab's reason phrase, query depth limit, batch array refusal, and admin-only introspection & playground on the live
// gateway, each introspection asking accounts.CurrentUser once.
func TestStrictServerSettingsEnforced(t *testing.T) {
	r := startGateway(t)
	aliceToken, err := r.Token("u-alice", string(labdata.RoleUser))
	if err != nil {
		t.Fatal(err)
	}
	adminToken, err := r.Token("u-admin", string(labdata.RoleAdmin))
	if err != nil {
		t.Fatal(err)
	}

	// Every route carries the one policy, and the three headers beside it: exact values.
	code, hdrs, _ := r.doRequest(t, t.Context(), http.MethodGet, "/api/v1/public/status", nil, nil)
	if code != http.StatusNotImplemented {
		t.Fatalf("GET /api/v1/public/status: HTTP %d", code)
	}
	if csp := hdrs.Get("Content-Security-Policy"); csp != everyRoutePolicy {
		t.Errorf("GET /api/v1/public/status answers the policy %q; %q was expected", csp, everyRoutePolicy)
	}
	if hdrs.Get("X-Content-Type-Options") != "nosniff" || hdrs.Get("X-Frame-Options") != "DENY" || hdrs.Get("Referrer-Policy") != "no-referrer" {
		t.Errorf("the headers beside the policy: XCTO=%q XFO=%q RP=%q", hdrs.Get("X-Content-Type-Options"), hdrs.Get("X-Frame-Options"), hdrs.Get("Referrer-Policy"))
	}

	// Body over 5 MiB -> 413, with the reason phrase of the first lab.
	oversize := bytes.Repeat([]byte("a"), (5<<20)+1)
	code, _, body := r.doRequest(t, t.Context(), http.MethodPost, "/api/v1/profile/documents/legacy", map[string]string{"Content-Type": "application/octet-stream"}, oversize)
	if code != http.StatusRequestEntityTooLarge {
		t.Errorf("oversize body: HTTP %d, want 413; body=%s", code, body)
	}
	var tooLarge struct {
		StatusCode int    `json:"statusCode"`
		Error      string `json:"error"`
	}
	if err := json.Unmarshal(body, &tooLarge); err != nil || tooLarge.StatusCode != 413 || tooLarge.Error != "Payload Too Large" {
		t.Errorf("the 413 body is %s; statusCode 413 and error %q were expected", body, "Payload Too Large")
	}

	// Query deeper than 5 levels -> refused BAD_USER_INPUT.
	deep := `{ me { orders { user { orders { user { orders { id } } } } } } }`
	_, resp := r.doGraphQL(t, aliceToken, deep, nil)
	if len(resp.Errors) == 0 || resp.Errors[0].Extensions["code"] != "BAD_USER_INPUT" {
		t.Errorf("deep query = %+v, want BAD_USER_INPUT", resp.Errors)
	}

	// JSON array batch -> refused (no array transport mounted).
	code, _, body = r.doRequest(t, t.Context(), http.MethodPost, "/graphql", map[string]string{"Content-Type": "application/json"}, []byte(`[{"query":"{ markets { symbol } }"}]`))
	if code == http.StatusOK && bytes.HasPrefix(bytes.TrimSpace(body), []byte("[")) {
		t.Errorf("array batch was accepted: HTTP %d, body=%s", code, body)
	}

	// Introspection refused for anonymous and USER callers, allowed for ADMIN: each request asks accounts.CurrentUser once.
	for name, tok := range map[string]string{"anonymous": "", "USER": aliceToken} {
		r.accounts.ResetCalls()
		_, resp = r.doGraphQL(t, tok, `{ __schema { queryType { name } } }`, nil)
		if len(resp.Errors) == 0 || resp.Errors[0].Extensions["code"] != "FORBIDDEN" {
			t.Errorf("introspection as %s = %+v, want FORBIDDEN", name, resp.Errors)
		}
		if calls := r.accounts.Arrivals(accountsv1.Accounts_CurrentUser_FullMethodName); calls != 1 {
			t.Errorf("introspection as %s asked accounts.CurrentUser %d times; once was expected", name, calls)
		}
	}
	r.accounts.ResetCalls()
	_, resp = r.doGraphQL(t, adminToken, `{ __schema { queryType { name } } }`, nil)
	if len(resp.Errors) != 0 || !bytes.Contains(resp.Data, []byte(`"Query"`)) {
		t.Errorf("introspection as ADMIN failed: errors=%+v data=%s", resp.Errors, resp.Data)
	}
	if calls := r.accounts.Arrivals(accountsv1.Accounts_CurrentUser_FullMethodName); calls != 1 {
		t.Errorf("introspection as ADMIN asked accounts.CurrentUser %d times; once was expected", calls)
	}

	// Playground (GET /graphql) refused for anonymous and USER callers under the policy of every route, served for ADMIN
	// under the policy of the playground page alone.
	for name, tok := range map[string]string{"anonymous": "", "USER": aliceToken} {
		hdr := map[string]string{"Accept": "text/html"}
		if tok != "" {
			hdr["Authorization"] = "Bearer " + tok
		}
		code, hdrs, _ = r.doRequest(t, t.Context(), http.MethodGet, "/graphql", hdr, nil)
		if code != http.StatusForbidden {
			t.Errorf("GET /graphql as %s: HTTP %d, want 403", name, code)
		}
		if csp := hdrs.Get("Content-Security-Policy"); csp != everyRoutePolicy {
			t.Errorf("GET /graphql as %s answers the policy %q; the one of every route was expected", name, csp)
		}
	}
	code, hdrs, body = r.doRequest(t, t.Context(), http.MethodGet, "/graphql", map[string]string{
		"Accept":        "text/html",
		"Authorization": "Bearer " + adminToken,
	}, nil)
	if code != http.StatusOK || !bytes.Contains(body, []byte("<!DOCTYPE html>")) {
		t.Errorf("GET /graphql as ADMIN: HTTP %d, body len=%d", code, len(body))
	}
	csp := hdrs.Get("Content-Security-Policy")
	if csp != playgroundPolicy {
		t.Errorf("GET /graphql as ADMIN answers the policy %q; the playground page policy was expected", csp)
	}
	for _, wanted := range []string{"https://cdn.jsdelivr.net", "'unsafe-inline'", "connect-src 'self'", "frame-ancestors 'none'"} {
		if !strings.Contains(csp, wanted) {
			t.Errorf("GET /graphql as ADMIN: the policy %q lacks %q", csp, wanted)
		}
	}

	r.closed(t)
}

// The two content security policies of the gateway: the one of every route, and the one of the playground page alone.
const (
	everyRoutePolicy = "default-src 'self'; frame-ancestors 'none'"
	playgroundPolicy = "default-src 'self'; script-src 'self' https://cdn.jsdelivr.net 'unsafe-inline'; " +
		"style-src 'self' https://cdn.jsdelivr.net 'unsafe-inline'; connect-src 'self'; frame-ancestors 'none'"
)
