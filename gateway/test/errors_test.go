package test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/zazzcode/VCX-go/gateway/clients"
	"github.com/zazzcode/VCX-go/internal/labdata"
	"github.com/zazzcode/VCX-go/internal/rpcauth"
)

// TestDefaultCallTimeoutIsTenSeconds proves the outbound gRPC call deadline defaults to ten seconds.
func TestDefaultCallTimeoutIsTenSeconds(t *testing.T) {
	if clients.CallTimeout != 10*time.Second {
		t.Fatalf("clients.CallTimeout = %s, want 10s", clients.CallTimeout)
	}
}

// TestNotFoundAndConflictErrorsMapped proves NotFound and Conflict statuses (both with ErrorDetail and bare gRPC
// codes) reach GraphQL with VCX-nestjs's extensions.code and REST with VCX-nestjs's status and body, and no stack.
func TestNotFoundAndConflictErrorsMapped(t *testing.T) {
	r := startGateway(t)
	aliceToken, err := r.Token("u-alice", string(labdata.RoleUser))
	if err != nil {
		t.Fatal(err)
	}
	adminToken, err := r.Token("u-admin", string(labdata.RoleAdmin))
	if err != nil {
		t.Fatal(err)
	}

	// NotFound with ErrorDetail -> GraphQL NOT_FOUND, REST 404.
	r.accounts.mu.Lock()
	r.accounts.getUserErr = rpcauth.NotFound("There is no user u-missing")
	r.accounts.currentUserErr = rpcauth.NotFound("There is no user u-missing")
	r.accounts.mu.Unlock()

	_, resp := r.doGraphQL(t, adminToken, `{ user(id: "u-missing") { id } }`, nil)
	if len(resp.Errors) == 0 || resp.Errors[0].Extensions["code"] != "NOT_FOUND" || resp.Errors[0].Message != "There is no user u-missing" {
		t.Errorf("GraphQL NotFound = %+v", resp.Errors)
	}
	if _, hasStack := resp.Errors[0].Extensions["stacktrace"]; hasStack {
		t.Errorf("GraphQL NotFound carried stacktrace: %+v", resp.Errors[0].Extensions)
	}
	code, _, body := r.doRequest(t, t.Context(), http.MethodGet, "/api/v1/profile/me", map[string]string{"Authorization": "Bearer " + aliceToken}, nil)
	if code != http.StatusNotFound {
		t.Fatalf("REST NotFound HTTP %d, want 404; body=%s", code, body)
	}
	var eb struct {
		StatusCode int    `json:"statusCode"`
		Message    string `json:"message"`
		Error      string `json:"error"`
	}
	if err := json.Unmarshal(body, &eb); err != nil || eb.StatusCode != 404 || eb.Message != "There is no user u-missing" || eb.Error != "Not Found" {
		t.Errorf("REST NotFound body = %s", body)
	}

	// Bare Conflict (AlreadyExists without ErrorDetail) -> GraphQL CONFLICT, REST 409.
	r.trading.mu.Lock()
	r.trading.listMarketsErr = status.Error(codes.AlreadyExists, "duplicate market")
	r.trading.mu.Unlock()

	_, resp = r.doGraphQL(t, "", `{ markets { symbol } }`, nil)
	if len(resp.Errors) == 0 || resp.Errors[0].Extensions["code"] != "CONFLICT" || resp.Errors[0].Message != "duplicate market" {
		t.Errorf("GraphQL Conflict = %+v", resp.Errors)
	}
	code, _, body = r.doRequest(t, t.Context(), http.MethodGet, "/api/v1/markets/ticker", nil, nil)
	if code != http.StatusConflict {
		t.Fatalf("REST Conflict HTTP %d, want 409; body=%s", code, body)
	}
	if err := json.Unmarshal(body, &eb); err != nil || eb.StatusCode != 409 || eb.Message != "duplicate market" || eb.Error != "Conflict" {
		t.Errorf("REST Conflict body = %s", body)
	}

	r.closed(t)
}

// TestHangingStubTimesOutWithNoRetry proves a service that never answers yields SERVICE_UNAVAILABLE in GraphQL and 503
// in REST once the call deadline expires, with one call made, no retry, and the call not left hanging.
func TestHangingStubTimesOutWithNoRetry(t *testing.T) {
	const shortDeadline = 350 * time.Millisecond
	r := startGateway(t, withCallTimeout(shortDeadline))
	r.trading.mu.Lock()
	r.trading.hangMarkets = true
	r.trading.mu.Unlock()

	// GraphQL timeout
	r.trading.ResetCalls()
	began := time.Now()
	_, resp := r.doGraphQL(t, "", `{ markets { symbol } }`, nil)
	took := time.Since(began)
	if len(resp.Errors) == 0 || resp.Errors[0].Extensions["code"] != "SERVICE_UNAVAILABLE" {
		t.Errorf("GraphQL hanging stub = %+v, want SERVICE_UNAVAILABLE", resp.Errors)
	}
	if took < shortDeadline-50*time.Millisecond || took > 4*time.Second {
		t.Errorf("GraphQL hanging stub took %s, expected about %s", took, shortDeadline)
	}
	if calls := len(r.trading.Calls()); calls != 1 {
		t.Errorf("GraphQL hanging stub made %d calls, want 1 (no retry)", calls)
	}
	// The call is not left hanging: once the gateway has given up, the stub's handler sees its context end, by the
	// deadline or by the cancel that follows it at once.
	if _, reported := r.trading.awaitEnd(); !reported {
		t.Errorf("the call the stub held was still waiting after the gateway gave up")
	}

	// REST timeout
	r.trading.ResetCalls()
	began = time.Now()
	code, _, body := r.doRequest(t, t.Context(), http.MethodGet, "/api/v1/markets/ticker", nil, nil)
	took = time.Since(began)
	if code != http.StatusServiceUnavailable || !strings.Contains(string(body), `"statusCode":503`) {
		t.Errorf("REST hanging stub: HTTP %d, body=%s", code, body)
	}
	if took < shortDeadline-50*time.Millisecond || took > 4*time.Second {
		t.Errorf("REST hanging stub took %s, expected about %s", took, shortDeadline)
	}
	if calls := len(r.trading.Calls()); calls != 1 {
		t.Errorf("REST hanging stub made %d calls, want 1 (no retry)", calls)
	}
	if _, reported := r.trading.awaitEnd(); !reported {
		t.Errorf("the call the stub held was still waiting after the gateway gave up")
	}

	r.closed(t)
}
