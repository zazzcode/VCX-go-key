//go:build e2e

package e2e

import (
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/VCX-go/internal/labconfig"
	"github.com/zazzcode/VCX-go/internal/labdata"
)

// public is a query a caller makes without a token: the markets as the fake data gives them, and the announcements as
// the seed of the lab gives them.
const public = `{ markets { symbol referencePrice } announcements { id title } }`

// A health is the answer of GET /api/v1/health: one entry per service, with its store.
type health struct {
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

// TestHealthAndResetAnswerWhatTheLabServes: GET /api/v1/health answers 200 with a status and one entry per service,
// each with its store, and no version and no environment value; POST /api/v1/lab/reset answers 200 with ok for each of
// the three, and the seed is served after it. With one service stopped, health answers 503 and its entry names it, and
// reset answers 200 with unavailable for it and ok for the others. The test ends with the stop check.
func TestHealthAndResetAnswerWhatTheLabServes(t *testing.T) {
	h := start(t)
	services := []labconfig.Service{labconfig.Accounts, labconfig.Trading, labconfig.Notifications}

	status, body := h.call(t, http.MethodGet, "/api/v1/health", "", "")
	if status != http.StatusOK {
		t.Fatalf("GET /api/v1/health answered %d: %s", status, body)
	}
	if strings.Contains(string(body), "version") || strings.Contains(string(body), "env") {
		t.Errorf("the answer of the health carries a version or an environment value: %s", body)
	}
	var up health
	if err := json.Unmarshal(body, &up); err != nil {
		t.Fatalf("the answer of the health does not read as one: %v\n%s", err, body)
	}
	if up.Status != "ok" || len(up.Services) != len(services) {
		t.Fatalf("the health answers %q for %d services: %s", up.Status, len(up.Services), body)
	}
	for _, service := range services {
		entry := up.Services[string(service)]
		if entry.Status != "ok" || entry.Service != string(service) || entry.Store == nil || !entry.Store.Connected || entry.Store.Engine == "" {
			t.Errorf("the entry of %s is not a service that serves on a store that answers: %s", service, body)
		}
	}

	status, body = h.call(t, http.MethodPost, "/api/v1/lab/reset", "", "")
	if status != http.StatusOK {
		t.Fatalf("POST /api/v1/lab/reset answered %d: %s", status, body)
	}
	reset := map[string]string{}
	if err := json.Unmarshal(body, &reset); err != nil {
		t.Fatalf("the answer of the reset does not read as one: %v\n%s", err, body)
	}
	// The seed is served after the reset. The markets are read by symbol: the service answers them by symbol, and the
	// fake data states no order.
	alice, _ := labdata.ByID("u-alice")
	got := h.query(t, h.token(t, alice), public)
	var data struct {
		Markets []struct {
			Symbol         string `json:"symbol"`
			ReferencePrice string `json:"referencePrice"`
		} `json:"markets"`
		Announcements []struct {
			ID    string `json:"id"`
			Title string `json:"title"`
		} `json:"announcements"`
	}
	if err := json.Unmarshal(got.Data, &data); err != nil || len(got.Errors) != 0 {
		t.Fatalf("the public query after the reset is not answered: %v, %+v\n%s", err, got.Errors, got.Data)
	}
	var served, seeded []string
	for _, market := range data.Markets {
		served = append(served, market.Symbol+"="+market.ReferencePrice)
	}
	for _, market := range labdata.Markets() {
		seeded = append(seeded, market.Symbol+"="+market.ReferencePrice)
	}
	slices.Sort(served)
	slices.Sort(seeded)
	if !slices.Equal(served, seeded) {
		t.Errorf("the markets after the reset are %q, not the five the fake data gives, %q", served, seeded)
	}
	if len(data.Announcements) != 1 || data.Announcements[0].ID != "1" || data.Announcements[0].Title != "Welcome to VCX" {
		t.Errorf("the announcements after the reset are %+v, not the one the lab seeds", data.Announcements)
	}
	if mine := h.query(t, h.token(t, alice), me); len(mine.Errors) != 0 {
		t.Errorf("me after the reset carries errors: %+v", mine.Errors)
	}

	// With one service stopped.
	h.stop(t, labconfig.Trading)
	status, body = h.call(t, http.MethodGet, "/api/v1/health", "", "")
	if status != http.StatusServiceUnavailable {
		t.Fatalf("GET /api/v1/health with trading stopped answered %d: %s", status, body)
	}
	var down health
	if err := json.Unmarshal(body, &down); err != nil {
		t.Fatalf("the answer of the health does not read as one: %v\n%s", err, body)
	}
	if down.Services["trading"].Status != "unavailable" || down.Services["trading"].Service != "trading" {
		t.Errorf("the health with trading stopped does not name it unavailable: %s", body)
	}
	for _, service := range []string{"accounts", "notifications"} {
		if down.Services[service].Status != "ok" {
			t.Errorf("with trading stopped the health says %s is %q: %s", service, down.Services[service].Status, body)
		}
	}
	status, body = h.call(t, http.MethodPost, "/api/v1/lab/reset", "", "")
	if status != http.StatusOK {
		t.Fatalf("POST /api/v1/lab/reset with trading stopped answered %d: %s", status, body)
	}
	reset = map[string]string{}
	if err := json.Unmarshal(body, &reset); err != nil {
		t.Fatalf("the answer of the reset does not read as one: %v\n%s", err, body)
	}
	for service, want := range map[string]string{"accounts": "ok", "trading": "unavailable", "notifications": "ok"} {
		if reset[service] != want {
			t.Errorf("the reset with trading stopped answers %q for %s, not %q: %s", reset[service], service, want, body)
		}
	}
}
