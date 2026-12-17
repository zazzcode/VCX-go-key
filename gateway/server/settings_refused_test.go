// key-only: gateway/server/settings_refused_test.go

package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/zazzcode/VCX-go/gateway/graph"
	"github.com/zazzcode/VCX-go/gateway/rest"
)

// noClients is the value with the handlers and the resolver of no run: no backend is dialed and no call is answered.
func noClients() Dependencies {
	h := &rest.Handlers{}
	return Dependencies{
		Routes:        h,
		Resolver:      &graph.Resolver{},
		GraphQL:       GraphQLSettings{Limits: StrictQueryLimits},
		HTTP:          StrictTimeouts,
		PublicHeaders: true,
	}
}

// TestStrictServerTimeouts proves strictServer sets the four HTTP timeouts of the run's hardened value, and none
// where none is set.
func TestStrictServerTimeouts(t *testing.T) {
	srv := strictServer("127.0.0.1:3000", http.NewServeMux(), StrictTimeouts)
	if srv.ReadHeaderTimeout != 5*time.Second {
		t.Errorf("ReadHeaderTimeout = %s, want 5s", srv.ReadHeaderTimeout)
	}
	if srv.ReadTimeout != 15*time.Second {
		t.Errorf("ReadTimeout = %s, want 15s", srv.ReadTimeout)
	}
	if srv.WriteTimeout != 30*time.Second {
		t.Errorf("WriteTimeout = %s, want 30s", srv.WriteTimeout)
	}
	if srv.IdleTimeout != 60*time.Second {
		t.Errorf("IdleTimeout = %s, want 60s", srv.IdleTimeout)
	}
	plain := strictServer("127.0.0.1:3000", http.NewServeMux(), ServerTimeouts{})
	for name, d := range map[string]time.Duration{
		"ReadHeaderTimeout": plain.ReadHeaderTimeout,
		"ReadTimeout":       plain.ReadTimeout,
		"WriteTimeout":      plain.WriteTimeout,
		"IdleTimeout":       plain.IdleTimeout,
	} {
		if d != 0 {
			t.Errorf("%s = %s with no timeout set; none was expected", name, d)
		}
	}
}

// TestStrictSettingsRefusesExcessiveAliases proves the run's query settings cap aliased root fields. With no clients no
// caller is an administrator, and an administrator is not needed for the question.
func TestStrictSettingsRefusesExcessiveAliases(t *testing.T) {
	mux, _ := NewMux(noClients())
	var b strings.Builder
	b.WriteString("{ ")
	for i := range 12 {
		b.WriteString("a" + string(rune('a'+i)) + ": announcements { id } ")
	}
	b.WriteString("}")
	body, _ := json.Marshal(map[string]string{"query": b.String()})
	req := httptest.NewRequest(http.MethodPost, "/graphql", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if !strings.Contains(rec.Body.String(), `"BAD_USER_INPUT"`) {
		t.Errorf("excessive aliases not refused with BAD_USER_INPUT: HTTP %d, body=%s", rec.Code, rec.Body.String())
	}
}
