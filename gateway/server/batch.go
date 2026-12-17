package server

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"

	"github.com/99designs/gqlgen/graphql"
	"github.com/99designs/gqlgen/graphql/handler/transport"
)

// batchTransport carries the POST requests of the GraphQL API: one operation a request, or — as the run's settings
// say — an array of operations, each run in turn.
type batchTransport struct {
	transport.POST
	// Arrays is whether one request may carry a JSON array of operations.
	Arrays bool
}

// Do answers one POST of the GraphQL API: the body is read once, and where it is a JSON array the batch rule of the
// run's settings decides it — refused, or every operation of it run in turn.
func (t batchTransport) Do(w http.ResponseWriter, r *http.Request, exec graphql.GraphExecutor) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "could not read request body", http.StatusBadRequest)
		return
	}
	_ = r.Body.Close()
	r.Body = io.NopCloser(bytes.NewReader(body))
	trimmed := bytes.TrimLeft(body, " \t\r\n")
	if len(trimmed) > 0 && trimmed[0] == '[' && !t.Arrays {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"errors": []map[string]any{{"message": "batched operations are not supported", "extensions": map[string]any{"code": "BAD_USER_INPUT"}}},
		})
		return
	}
	t.POST.Do(w, r, exec)
}
