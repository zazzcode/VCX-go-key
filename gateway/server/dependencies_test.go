// key-only: gateway/server/dependencies_test.go

package server

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/zazzcode/VCX-go/gateway/graph"
	"github.com/zazzcode/VCX-go/gateway/graph/generated"
	"github.com/zazzcode/VCX-go/gateway/rest"
)

// standInRoutes is the handlers with Health replaced: what answers names it, so a method replaced on the value is the
// one that answers.
type standInRoutes struct {
	*rest.Handlers
}

func (standInRoutes) Health(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"status":"stand-in"}`))
}

// standInResolver is the resolver with Query.me replaced.
type standInResolver struct {
	*graph.Resolver
}

func (standInResolver) Query() generated.QueryResolver {
	return standInQuery{QueryResolver: (&graph.Resolver{}).Query()}
}

type standInQuery struct {
	generated.QueryResolver
}

func (q standInQuery) Me(_ context.Context) (*generated.User, error) {
	return &generated.User{ID: "u-stand-in"}, nil
}

// everyOtherMethodIsTheEmbeddedOne keeps the stand-in honest: it replaces Health and Me alone.
var (
	_ rest.Routes             = standInRoutes{&rest.Handlers{}}
	_ generated.QueryResolver = standInQuery{}
)

// TestTheValueAnswers proves the mux registers what the dependencies hold: with a stand-in on the value, a route and a
// GraphQL field are answered by the stand-in's method, and NewMux makes no handler of its own.
func TestTheValueAnswers(t *testing.T) {
	deps := noClients()
	deps.Routes = standInRoutes{&rest.Handlers{}}
	deps.Resolver = standInResolver{&graph.Resolver{}}
	mux, routes := NewMux(deps)
	if len(routes) == 0 {
		t.Fatal("the mux registered no route")
	}

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/health", nil))
	if rec.Code != http.StatusOK || !bytes.Contains(rec.Body.Bytes(), []byte("stand-in")) {
		t.Errorf("GET /api/v1/health: HTTP %d, body=%s; the stand-in's answer was expected", rec.Code, rec.Body.String())
	}

	body, err := json.Marshal(map[string]string{"query": "{ me { id } }"})
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/graphql", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !bytes.Contains(rec.Body.Bytes(), []byte("u-stand-in")) {
		t.Errorf("POST /graphql me: HTTP %d, body=%s; the stand-in's answer was expected", rec.Code, rec.Body.String())
	}
}
