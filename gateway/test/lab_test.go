package test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/zazzcode/VCX-go/internal/rpcauth"
)

// TestHealthReportsAllServicesAndDegradesWhenOneStops proves GET /api/v1/health answers VCX-nestjs's shape: 200 when
// all three services and stores are up, 503 naming an unavailable service or disconnected store, with no version or
// environment values.
func TestHealthReportsAllServicesAndDegradesWhenOneStops(t *testing.T) {
	r := startGateway(t)

	code, _, body := r.doRequest(t, t.Context(), http.MethodGet, "/api/v1/health", nil, nil)
	if code != http.StatusOK {
		t.Fatalf("GET /api/v1/health: HTTP %d, body=%s", code, body)
	}
	if strings.Contains(string(body), "version") || strings.Contains(string(body), "env") {
		t.Errorf("health body must carry no version or environment value: %s", body)
	}
	var report struct {
		Status   string `json:"status"`
		Services map[string]struct {
			Status  string `json:"status"`
			Service string `json:"service"`
			Store   *struct {
				Engine    string `json:"engine"`
				Connected bool   `json:"connected"`
			} `json:"store"`
		} `json:"services"`
	}
	if err := json.Unmarshal(body, &report); err != nil {
		t.Fatal(err)
	}
	if report.Status != "ok" || len(report.Services) != 3 {
		t.Fatalf("unexpected healthy report: %s", body)
	}
	wantEngines := map[string]string{"accounts": "mongodb", "trading": "mysql", "notifications": "sqlite"}
	for name, eng := range wantEngines {
		entry := report.Services[name]
		if entry.Status != "ok" || entry.Service != name || entry.Store == nil || entry.Store.Engine != eng || !entry.Store.Connected {
			t.Errorf("service %s entry = %+v", name, entry)
		}
	}

	// Mark accounts store disconnected -> 503 with accounts store connected=false.
	r.accounts.mu.Lock()
	r.accounts.storeUp = false
	r.accounts.mu.Unlock()
	code, _, body = r.doRequest(t, t.Context(), http.MethodGet, "/api/v1/health", nil, nil)
	if code != http.StatusServiceUnavailable {
		t.Fatalf("health with disconnected store: HTTP %d, want 503; body=%s", code, body)
	}
	r.accounts.mu.Lock()
	r.accounts.storeUp = true
	r.accounts.mu.Unlock()

	// Stop trading stub -> 503 naming trading as unavailable while the others remain ok.
	r.trading.server.Stop()
	code, _, body = r.doRequest(t, t.Context(), http.MethodGet, "/api/v1/health", nil, nil)
	if code != http.StatusServiceUnavailable {
		t.Fatalf("health with trading stopped: HTTP %d, want 503; body=%s", code, body)
	}
	if err := json.Unmarshal(body, &report); err != nil {
		t.Fatal(err)
	}
	if report.Status != "unavailable" || report.Services["trading"].Status != "unavailable" || report.Services["trading"].Service != "trading" ||
		report.Services["accounts"].Status != "ok" || report.Services["notifications"].Status != "ok" {
		t.Errorf("unexpected degraded health report: %s", body)
	}

	r.closed(t)
}

// TestResetAnswersEachServiceAndNamesOneUnavailable proves POST /api/v1/lab/reset calls Lab.Reset on each service as
// the system and always answers HTTP 200 with "ok" or "unavailable" per service.
func TestResetAnswersEachServiceAndNamesOneUnavailable(t *testing.T) {
	r := startGateway(t)
	r.accounts.ResetCalls()
	r.trading.ResetCalls()
	r.notifications.ResetCalls()

	code, _, body := r.doRequest(t, t.Context(), http.MethodPost, "/api/v1/lab/reset", nil, nil)
	if code != http.StatusOK {
		t.Fatalf("POST /api/v1/lab/reset: HTTP %d, body=%s", code, body)
	}
	var byService map[string]string
	if err := json.Unmarshal(body, &byService); err != nil {
		t.Fatal(err)
	}
	for _, svc := range []string{"accounts", "trading", "notifications"} {
		if byService[svc] != "ok" {
			t.Errorf("reset[%s] = %q, want ok", svc, byService[svc])
		}
	}
	for name, calls := range map[string][]recordedCall{
		"accounts": r.accounts.Calls(), "trading": r.trading.Calls(), "notifications": r.notifications.Calls(),
	} {
		if len(calls) != 1 || len(calls[0].MD.Get(rpcauth.InternalTokenHeader)) == 0 || calls[0].MD.Get(rpcauth.InternalTokenHeader)[0] != r.InternalToken() {
			t.Errorf("%s reset did not receive run internal token: %+v", name, calls)
		}
	}

	// Stop notifications stub -> still HTTP 200, naming notifications unavailable.
	r.notifications.server.Stop()
	code, _, body = r.doRequest(t, t.Context(), http.MethodPost, "/api/v1/lab/reset", nil, nil)
	if code != http.StatusOK {
		t.Fatalf("POST /api/v1/lab/reset with one stopped: HTTP %d, want 200; body=%s", code, body)
	}
	if err := json.Unmarshal(body, &byService); err != nil {
		t.Fatal(err)
	}
	if byService["accounts"] != "ok" || byService["trading"] != "ok" || byService["notifications"] != "unavailable" {
		t.Errorf("unexpected partial reset answers: %s", body)
	}

	r.closed(t)
}
