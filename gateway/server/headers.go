package server

import (
	"bytes"
	"errors"
	"io"
	"net/http"

	"github.com/99designs/gqlgen/graphql/playground"

	"github.com/zazzcode/VCX-go/gateway/clients"
	"github.com/zazzcode/VCX-go/gateway/rest"
)

// maxBodyBytes is the maximum request body size accepted by gateway routes (5 MiB).
const maxBodyBytes int64 = 5 << 20

// everyRoutePolicy is the content security policy of every route of the gateway: nothing is loaded but from the
// gateway's own origin, and no page may frame it.
const everyRoutePolicy = "default-src 'self'; frame-ancestors 'none'"

// playgroundPolicy is the content security policy of the playground page alone. gqlgen's GraphiQL loads React, its own
// script and its stylesheet from a content delivery network, and runs a script inline; under everyRoutePolicy the page
// would stay at its loading message. Connections stay on this origin, and no page may frame it.
const playgroundPolicy = "default-src 'self'; script-src 'self' https://cdn.jsdelivr.net 'unsafe-inline'; " +
	"style-src 'self' https://cdn.jsdelivr.net 'unsafe-inline'; connect-src 'self'; frame-ancestors 'none'"

// secureHeaders sets standard security response headers, the content security policy among them, on every route.
func secureHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", everyRoutePolicy)
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		next.ServeHTTP(w, r)
	})
}

// playgroundPage is gqlgen's GraphiQL page. Served, it carries the policy of the playground page alone, set over the
// one secureHeaders gave its route.
func playgroundPage() http.Handler {
	ui := playground.Handler("VCX GraphQL", "/graphql")
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", playgroundPolicy)
		ui.ServeHTTP(w, r)
	})
}

// withRequestContext attaches the incoming HTTP headers to the request context for downstream call helpers.
func withRequestContext(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := clients.WithIncomingHeaders(r.Context(), r.Header)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// limitBody enforces maxBodyBytes via http.MaxBytesReader on routes that accept a request body and answers 413 when
// exceeded.
func limitBody(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Body != nil && (r.Method == http.MethodPost || r.Method == http.MethodPut || r.Method == http.MethodPatch) {
			r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
			data, err := io.ReadAll(r.Body)
			var maxErr *http.MaxBytesError
			if errors.As(err, &maxErr) {
				rest.WriteError(w, http.StatusRequestEntityTooLarge, "Payload too large")
				return
			}
			if err != nil {
				rest.WriteError(w, http.StatusBadRequest, "Invalid request body")
				return
			}
			r.Body = io.NopCloser(bytes.NewReader(data))
		}
		next.ServeHTTP(w, r)
	})
}
