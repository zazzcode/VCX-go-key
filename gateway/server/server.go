// Package server builds the gateway's HTTP mux, GraphQL server, response header middleware, and listener.
package server

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/zazzcode/VCX-go/gateway/clients"
	"github.com/zazzcode/VCX-go/gateway/graph/generated"
	"github.com/zazzcode/VCX-go/gateway/rest"
	"github.com/zazzcode/VCX-go/internal/labconfig"
	accountsv1 "github.com/zazzcode/VCX-go/proto/accounts/v1"
)

// Route is one registered HTTP route on the gateway's mux, in the JSON shape tools/parity check reads.
type Route struct {
	Method string `json:"method"`
	Path   string `json:"path"`
}

// Dependencies are what the start assembles and the gateway runs with: the service clients, the REST handlers and the
// GraphQL resolver through the interfaces the mux registers, and each setting that has a row as a field, read where its
// row names. A method replaced on the value is the one that answers, and a setting changed on it is the one that holds.
type Dependencies struct {
	Clients  *clients.Clients
	Routes   rest.Routes
	Resolver generated.ResolverRoot

	// GraphQL is read in defaultSettings, and its BatchedRequests in (batchTransport).Do.
	GraphQL GraphQLSettings
	// HTTP is read in Run: the timeouts of the gateway's listener, none where none is set.
	HTTP ServerTimeouts
	// PublicHeaders is read in publicMux: whether the public scope's routes carry the security headers.
	PublicHeaders bool
}

// defaultIsAdmin asks accounts.CurrentUser using the caller's forwarded credentials whether the caller holds the ADMIN
// role; the gateway itself verifies no tokens. Without clients it answers false.
func defaultIsAdmin(c *clients.Clients) func(context.Context) bool {
	return func(ctx context.Context) bool {
		if c == nil || c.Accounts == nil {
			return false
		}
		var reply accountsv1.User
		if err := clients.GraphCall(ctx, c.Accounts, accountsv1.Accounts_CurrentUser_FullMethodName, &accountsv1.CurrentUserRequest{}, &reply); err != nil {
			return false
		}
		return reply.GetRole() == accountsv1.Role_ROLE_ADMIN
	}
}

// NewMux builds the gateway's single http.ServeMux from what the dependencies hold and returns it together with the
// exact (method, path) routes registered on it. No second hand-written route list exists, and no handler is made here:
// the mux registers what the value holds.
func NewMux(deps Dependencies) (*http.ServeMux, []Route) {
	isAdmin := defaultIsAdmin(deps.Clients)
	rt := deps.Routes
	postGQL, getGQL := newGraphQL(deps.Resolver, isAdmin, deps.GraphQL)

	mux := http.NewServeMux()
	var routes []Route
	wrap := func(next http.Handler) http.Handler {
		return withRequestContext(secureHeaders(limitBody(next)))
	}
	register := func(pattern string, handler http.Handler) {
		method, path, ok := strings.Cut(pattern, " ")
		if !ok {
			panic("server: route pattern must start with HTTP method: " + pattern)
		}
		mux.Handle(pattern, wrap(handler))
		routes = append(routes, Route{Method: method, Path: path})
	}
	registerFunc := func(pattern string, fn http.HandlerFunc) {
		register(pattern, fn)
	}
	// registerPublic is the public scope's own registration: its routes are wrapped as the run's settings say, with the
	// security headers or as they came (publicMux), the body limit and the request context as on every route.
	registerPublic := func(pattern string, fn http.HandlerFunc) {
		method, path, _ := strings.Cut(pattern, " ")
		mux.Handle(pattern, withRequestContext(publicMux(deps.PublicHeaders, limitBody(fn))))
		routes = append(routes, Route{Method: method, Path: path})
	}

	// GraphQL
	register("POST /graphql", postGQL)
	register("GET /graphql", getGQL)

	// Lab endpoints
	registerFunc("GET /api/v1/health", rt.Health)
	registerFunc("POST /api/v1/lab/reset", rt.Reset)

	// Auth & redirects
	registerFunc("POST /api/v1/auth/sign-in", rt.SignIn)
	registerFunc("GET /api/v1/auth/public-key", rt.PublicKey)
	registerFunc("POST /api/v1/auth/session", rt.CreateSession)
	registerFunc("POST /api/v1/auth/sign-out", rt.SignOut)
	registerFunc("POST /api/v1/auth/introspect", rt.Introspect)
	registerFunc("POST /api/v1/auth/resume", rt.Resume)
	registerFunc("GET /api/v1/auth/whoami", rt.WhoAmI)
	registerFunc("POST /api/v1/auth/login", rt.Login)
	registerFunc("POST /api/v1/auth/token", rt.IssueToken)
	registerFunc("POST /api/v1/auth/remember", rt.Remember)
	registerFunc("POST /api/v1/auth/refresh", rt.Refresh)
	registerFunc("GET /api/v1/auth/continue", rt.ContinueTo)
	registerFunc("GET /api/v1/auth/continue-allowlisted", rt.ContinueAllowlisted)
	registerFunc("GET /api/v1/auth/redirect", rt.Redirect)

	// Profile & preferences
	registerFunc("GET /api/v1/profile/me", rt.ProfileMe)
	registerFunc("GET /api/v1/me/summary", rt.MeSummary)
	registerFunc("PUT /api/v1/profile", rt.ReplaceProfile)
	registerFunc("PATCH /api/v1/profile", rt.PatchProfile)
	registerFunc("POST /api/v1/profile/avatar/fetch", rt.FetchAvatar)
	registerFunc("POST /api/v1/profile/avatar", rt.ImportAvatar)
	registerFunc("GET /api/v1/profile/preferences/csrf", rt.PreferencesCSRFPage)
	registerFunc("POST /api/v1/profile/preferences/json", rt.UpdatePreferencesJSON)
	registerFunc("POST /api/v1/profile/preferences/csrf", rt.UpdatePreferencesCSRF)
	registerFunc("POST /api/v1/profile/preferences", rt.UpdatePreferencesForm)

	// Documents: Go's ServeMux treats by-name/{name}, file/{name}, {id}/image, and {id}/view as conflicting two-segment
	// patterns, so one two-segment pattern dispatches all four and records each from the same registration call.
	registerFunc("GET /api/v1/profile/documents", rt.ListDocuments)
	registerFunc("POST /api/v1/profile/documents", rt.UploadDocument)
	registerFunc("POST /api/v1/profile/documents/checked", rt.UploadDocumentChecked)
	registerFunc("POST /api/v1/profile/documents/legacy", rt.UploadDocumentLegacy)
	registerFunc("GET /api/v1/profile/documents/{id}", rt.GetDocument)
	registerFunc("GET /api/v1/profile/documents/file/{name}/view", rt.DocumentFileView)
	mux.Handle("GET /api/v1/profile/documents/{first}/{second}", wrap(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		first, second := r.PathValue("first"), r.PathValue("second")
		switch {
		case first == "by-name":
			rt.DocumentByName(w, r)
		case first == "file":
			rt.DocumentFile(w, r)
		case second == "image":
			rt.DocumentImage(w, r)
		case second == "view":
			rt.DocumentView(w, r)
		default:
			http.NotFound(w, r)
		}
	})))
	routes = append(routes,
		Route{Method: http.MethodGet, Path: "/api/v1/profile/documents/by-name/{name}"},
		Route{Method: http.MethodGet, Path: "/api/v1/profile/documents/file/{name}"},
		Route{Method: http.MethodGet, Path: "/api/v1/profile/documents/{id}/image"},
		Route{Method: http.MethodGet, Path: "/api/v1/profile/documents/{id}/view"},
	)

	// Admin, users, OpenAPI, docs, diagnostics, and pprof stub (net/http/pprof is not imported)
	registerFunc("GET /api/v1/users", rt.ListUsers)
	registerFunc("GET /api/v1/users/search", rt.SearchUsers)
	registerFunc("GET /api/v1/users/filter", rt.FilterUsers)
	registerFunc("POST /api/v1/admin/users", rt.CreateUser)
	registerFunc("GET /api/v1/admin/users", rt.AdminListUsers)
	registerFunc("GET /api/v1/admin/directory.html", rt.DirectoryHTML)
	registerFunc("GET /api/v1/admin/users.html", rt.UsersHTML)
	registerFunc("DELETE /api/v1/admin/sessions/{userId}", rt.RevokeSessions)
	registerFunc("GET /api/v1/admin/openapi.json", rt.AdminOpenAPI)
	registerFunc("GET /api/v1/openapi.json", rt.PublicOpenAPI)
	registerFunc("GET /docs", rt.Docs)
	registerFunc("GET /docs/json", rt.DocsJSON)
	registerFunc("GET /api/v1/admin/diagnostics", rt.Diagnostics)
	registerFunc("GET /api/v1/debug", rt.DebugInfo)
	registerFunc("GET /debug/pprof/", rt.PprofStub)

	// Status & markets; the three public routes of the public scope
	registerFunc("GET /api/v1/status", rt.Status)
	registerFunc("GET /api/v1/status.json", rt.StatusJSON)
	registerPublic("GET /api/v1/public/status", rt.PublicStatus)
	registerFunc("GET /api/v1/markets/ticker", rt.Ticker)
	registerFunc("GET /api/v1/partner/ticker", rt.PartnerTicker)
	registerPublic("GET /api/v1/public/ticker", rt.PublicTicker)
	registerPublic("GET /api/v1/public/diagnostics", rt.PublicDiagnostics)

	// Trading REST endpoints
	registerFunc("POST /api/v1/admin/deposits", rt.AdminDeposit)
	registerFunc("POST /api/v1/admin/prices/tick", rt.AdminTickPrices)
	registerFunc("POST /api/v1/wallets/withdraw", rt.Withdraw)
	registerFunc("PUT /api/v1/orders/{id}", rt.ReplaceOrderMemo)
	registerFunc("PATCH /api/v1/orders/{id}", rt.PatchOrder)
	registerFunc("GET /api/v1/reports", rt.ListReports)
	registerFunc("GET /api/v1/reports/{id}", rt.GetReport)
	registerFunc("GET /api/v1/reports/file/{name}", rt.ReportFile)
	registerFunc("GET /api/v1/reports/files/{name}", rt.ReportFiles)
	registerFunc("GET /api/v1/reports/trades.csv", rt.TradesCSV)
	registerFunc("GET /api/v1/reports/trades.json", rt.TradesJSON)
	registerFunc("GET /api/v1/reports/trades-raw.csv", rt.TradesRawCSV)
	registerFunc("POST /api/v1/reports/bundle", rt.ImportBundle)
	registerFunc("POST /api/v1/reports/bundle/checked", rt.ImportBundleChecked)

	// Announcements: Go's ServeMux allows only whole-segment wildcards, so GET /api/v1/announcements/{id} dispatches
	// both {id} and {id}.html and records both routes from this single registration.
	registerFunc("GET /api/v1/announcements", rt.ListAnnouncements)
	mux.Handle("GET /api/v1/announcements/{id}", wrap(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.PathValue("id"), ".html") {
			rt.AnnouncementHTML(w, r)
			return
		}
		rt.GetAnnouncement(w, r)
	})))
	routes = append(routes,
		Route{Method: http.MethodGet, Path: "/api/v1/announcements/{id}"},
		Route{Method: http.MethodGet, Path: "/api/v1/announcements/{id}.html"},
	)
	registerFunc("GET /api/v1/announcements/{id}/page", rt.AnnouncementPage)
	registerFunc("POST /api/v1/admin/announcements", rt.BroadcastAnnouncement)
	registerFunc("POST /api/v1/admin/announcements/notify", rt.NotifyAnnouncement)
	registerFunc("POST /api/v1/admin/announcements/send", rt.SendAnnouncement)

	// Deliveries, webhooks, and alerts
	registerFunc("GET /api/v1/deliveries", rt.ListDeliveries)
	registerFunc("POST /api/v1/webhooks/test", rt.PreviewWebhook)
	registerFunc("POST /api/v1/alerts/import", rt.ImportAlerts)
	registerFunc("POST /api/v1/alerts/import-url", rt.ImportAlertsFromURL)
	registerFunc("POST /api/v1/alerts/fetch", rt.FetchAlerts)
	registerFunc("POST /api/v1/alerts/import.gz", rt.ImportAlertsGzip)
	registerFunc("POST /api/v1/alerts/import/gzip", rt.ImportAlertsGzipLimited)

	sort.Slice(routes, func(i, j int) bool {
		if routes[i].Path != routes[j].Path {
			return routes[i].Path < routes[j].Path
		}
		return routes[i].Method < routes[j].Method
	})
	return mux, routes
}

// publicMux wraps the handlers of the public scope as the run's settings say: with the security headers, or as they
// came.
func publicMux(secured bool, next http.Handler) http.Handler {
	if secured {
		return secureHeaders(next)
	}
	return next
}

// Run listens on the loopback address at port, serves handler on the server the run's timeouts build until ctx ends,
// and shuts down cleanly.
func Run(ctx context.Context, port int, handler http.Handler, t ServerTimeouts) error {
	addr := net.JoinHostPort(labconfig.Loopback, strconv.Itoa(port))
	listener, err := net.Listen("tcp", net.JoinHostPort(labconfig.Loopback, strconv.Itoa(port)))
	if err != nil {
		return fmt.Errorf("gateway: listening on %s: %w", addr, err)
	}
	srv := strictServer(listener.Addr().String(), handler, t)
	errCh := make(chan error, 1)
	go func() {
		err := srv.Serve(listener)
		if errors.Is(err, http.ErrServerClosed) {
			err = nil
		}
		errCh <- err
	}()
	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		end, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		shutdownErr := srv.Shutdown(end)
		serveErr := <-errCh
		return errors.Join(shutdownErr, serveErr)
	}
}
