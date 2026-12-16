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
)

// TestStrictServerTimeouts proves strictServer sets the four HTTP timeouts required by service-communication §2.
func TestStrictServerTimeouts(t *testing.T) {
	srv := strictServer("127.0.0.1:3000", http.NewServeMux())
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
}

// TestStrictSettingsRefusesExcessiveAliases proves strictSettings caps aliased root fields. With no clients no caller
// is an administrator, and an administrator is not needed for the question.
func TestStrictSettingsRefusesExcessiveAliases(t *testing.T) {
	mux, _ := NewMux(Dependencies{})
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
