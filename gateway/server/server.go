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
	"github.com/zazzcode/VCX-go/gateway/graph"
	"github.com/zazzcode/VCX-go/gateway/rest"
	"github.com/zazzcode/VCX-go/internal/labconfig"
	accountsv1 "github.com/zazzcode/VCX-go/proto/accounts/v1"
)

// Route is one registered HTTP route on the gateway's mux, in the JSON shape tools/parity check reads.
type Route struct {
	Method string `json:"method"`
	Path   string `json:"path"`
}

// Dependencies are the services and hooks NewMux wires into the gateway's handlers.
type Dependencies struct {
	Clients *clients.Clients
	// IsAdmin, when non-nil, overrides the default check that asks accounts.CurrentUser whether the caller holds ADMIN.
	IsAdmin func(context.Context) bool
}

// defaultIsAdmin asks accounts.CurrentUser using the caller's forwarded credentials whether the caller holds the ADMIN
// role; the gateway itself verifies no tokens.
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

// NewMux builds the gateway's single http.ServeMux and returns it together with the exact (method, path) routes
// registered on it. No second hand-written route list exists.
func NewMux(deps Dependencies) (*http.ServeMux, []Route) {
	isAdmin := deps.IsAdmin
	if isAdmin == nil {
		isAdmin = defaultIsAdmin(deps.Clients)
	}
	postGQL, getGQL := newGraphQL(&graph.Resolver{Clients: deps.Clients}, isAdmin)
	h := &rest.Handlers{Clients: deps.Clients}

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

	// GraphQL
	register("POST /graphql", postGQL)
	register("GET /graphql", getGQL)

	// Lab endpoints
	registerFunc("GET /api/v1/health", h.Health)
	registerFunc("POST /api/v1/lab/reset", h.Reset)

	// Auth & redirects
	registerFunc("POST /api/v1/auth/sign-in", h.SignIn)
	registerFunc("GET /api/v1/auth/public-key", h.PublicKey)
	registerFunc("POST /api/v1/auth/session", h.CreateSession)
	registerFunc("POST /api/v1/auth/sign-out", h.SignOut)
	registerFunc("POST /api/v1/auth/introspect", h.Introspect)
	registerFunc("POST /api/v1/auth/resume", h.Resume)
	registerFunc("GET /api/v1/auth/whoami", h.WhoAmI)
	registerFunc("POST /api/v1/auth/login", h.Login)
	registerFunc("POST /api/v1/auth/token", h.IssueToken)
	registerFunc("POST /api/v1/auth/remember", h.Remember)
	registerFunc("POST /api/v1/auth/refresh", h.Refresh)
	registerFunc("GET /api/v1/auth/continue", h.ContinueTo)
	registerFunc("GET /api/v1/auth/continue-allowlisted", h.ContinueAllowlisted)
	registerFunc("GET /api/v1/auth/redirect", h.Redirect)

	// Profile & preferences
	registerFunc("GET /api/v1/profile/me", h.ProfileMe)
	registerFunc("GET /api/v1/me/summary", h.MeSummary)
	registerFunc("PUT /api/v1/profile", h.ReplaceProfile)
	registerFunc("PATCH /api/v1/profile", h.PatchProfile)
	registerFunc("POST /api/v1/profile/avatar/fetch", h.FetchAvatar)
	registerFunc("POST /api/v1/profile/avatar", h.ImportAvatar)
	registerFunc("GET /api/v1/profile/preferences/csrf", h.PreferencesCSRFPage)
	registerFunc("POST /api/v1/profile/preferences/json", h.UpdatePreferencesJSON)
	registerFunc("POST /api/v1/profile/preferences/csrf", h.UpdatePreferencesCSRF)
	registerFunc("POST /api/v1/profile/preferences", h.UpdatePreferencesForm)

	// Documents: Go's ServeMux treats by-name/{name}, file/{name}, {id}/image, and {id}/view as conflicting two-segment
	// patterns, so one two-segment pattern dispatches all four and records each from the same registration call.
	registerFunc("GET /api/v1/profile/documents", h.ListDocuments)
	registerFunc("POST /api/v1/profile/documents", h.UploadDocument)
	registerFunc("POST /api/v1/profile/documents/checked", h.UploadDocumentChecked)
	registerFunc("POST /api/v1/profile/documents/legacy", h.UploadDocumentLegacy)
	registerFunc("GET /api/v1/profile/documents/{id}", h.GetDocument)
	registerFunc("GET /api/v1/profile/documents/file/{name}/view", h.DocumentFileView)
	mux.Handle("GET /api/v1/profile/documents/{first}/{second}", wrap(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		first, second := r.PathValue("first"), r.PathValue("second")
		switch {
		case first == "by-name":
			h.DocumentByName(w, r)
		case first == "file":
			h.DocumentFile(w, r)
		case second == "image":
			h.DocumentImage(w, r)
		case second == "view":
			h.DocumentView(w, r)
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

	// Admin, users, OpenAPI, docs, diagnostics, and pprof stub (net/http/pprof is not imported in Step 1)
	registerFunc("GET /api/v1/users", h.ListUsers)
	registerFunc("GET /api/v1/users/search", h.SearchUsers)
	registerFunc("GET /api/v1/users/filter", h.FilterUsers)
	registerFunc("POST /api/v1/admin/users", h.CreateUser)
	registerFunc("GET /api/v1/admin/users", h.AdminListUsers)
	registerFunc("GET /api/v1/admin/directory.html", h.DirectoryHTML)
	registerFunc("GET /api/v1/admin/users.html", h.UsersHTML)
	registerFunc("DELETE /api/v1/admin/sessions/{userId}", h.RevokeSessions)
	registerFunc("GET /api/v1/admin/openapi.json", h.AdminOpenAPI)
	registerFunc("GET /api/v1/openapi.json", h.PublicOpenAPI)
	registerFunc("GET /docs", h.Docs)
	registerFunc("GET /docs/json", h.DocsJSON)
	registerFunc("GET /api/v1/admin/diagnostics", h.Diagnostics)
	registerFunc("GET /api/v1/debug", h.DebugInfo)
	registerFunc("GET /debug/pprof/", h.PprofStub)

	// Status & markets
	registerFunc("GET /api/v1/status", h.Status)
	registerFunc("GET /api/v1/status.json", h.StatusJSON)
	registerFunc("GET /api/v1/public/status", h.PublicStatus)
	registerFunc("GET /api/v1/markets/ticker", h.Ticker)
	registerFunc("GET /api/v1/partner/ticker", h.PartnerTicker)
	registerFunc("GET /api/v1/public/ticker", h.PublicTicker)
	registerFunc("GET /api/v1/public/diagnostics", h.PublicDiagnostics)

	// Trading REST endpoints
	registerFunc("POST /api/v1/admin/deposits", h.AdminDeposit)
	registerFunc("POST /api/v1/admin/prices/tick", h.AdminTickPrices)
	registerFunc("POST /api/v1/wallets/withdraw", h.Withdraw)
	registerFunc("PUT /api/v1/orders/{id}", h.ReplaceOrderMemo)
	registerFunc("PATCH /api/v1/orders/{id}", h.PatchOrder)
	registerFunc("GET /api/v1/reports", h.ListReports)
	registerFunc("GET /api/v1/reports/{id}", h.GetReport)
	registerFunc("GET /api/v1/reports/file/{name}", h.ReportFile)
	registerFunc("GET /api/v1/reports/files/{name}", h.ReportFiles)
	registerFunc("GET /api/v1/reports/trades.csv", h.TradesCSV)
	registerFunc("GET /api/v1/reports/trades.json", h.TradesJSON)
	registerFunc("GET /api/v1/reports/trades-raw.csv", h.TradesRawCSV)
	registerFunc("POST /api/v1/reports/bundle", h.ImportBundle)
	registerFunc("POST /api/v1/reports/bundle/checked", h.ImportBundleChecked)

	// Announcements: Go's ServeMux allows only whole-segment wildcards, so GET /api/v1/announcements/{id} dispatches
	// both {id} and {id}.html and records both routes from this single registration.
	registerFunc("GET /api/v1/announcements", h.ListAnnouncements)
	mux.Handle("GET /api/v1/announcements/{id}", wrap(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.PathValue("id"), ".html") {
			h.AnnouncementHTML(w, r)
			return
		}
		h.GetAnnouncement(w, r)
	})))
	routes = append(routes,
		Route{Method: http.MethodGet, Path: "/api/v1/announcements/{id}"},
		Route{Method: http.MethodGet, Path: "/api/v1/announcements/{id}.html"},
	)
	registerFunc("GET /api/v1/announcements/{id}/page", h.AnnouncementPage)
	registerFunc("POST /api/v1/admin/announcements", h.BroadcastAnnouncement)
	registerFunc("POST /api/v1/admin/announcements/notify", h.NotifyAnnouncement)
	registerFunc("POST /api/v1/admin/announcements/send", h.SendAnnouncement)

	// Deliveries, webhooks, and alerts
	registerFunc("GET /api/v1/deliveries", h.ListDeliveries)
	registerFunc("POST /api/v1/webhooks/test", h.PreviewWebhook)
	registerFunc("POST /api/v1/alerts/import", h.ImportAlerts)
	registerFunc("POST /api/v1/alerts/import-url", h.ImportAlertsFromURL)
	registerFunc("POST /api/v1/alerts/fetch", h.FetchAlerts)
	registerFunc("POST /api/v1/alerts/import.gz", h.ImportAlertsGzip)
	registerFunc("POST /api/v1/alerts/import/gzip", h.ImportAlertsGzipLimited)

	sort.Slice(routes, func(i, j int) bool {
		if routes[i].Path != routes[j].Path {
			return routes[i].Path < routes[j].Path
		}
		return routes[i].Method < routes[j].Method
	})
	return mux, routes
}

// Run listens on the loopback address at port and serves handler on strictServer until ctx ends, then shuts down
// cleanly.
func Run(ctx context.Context, port int, handler http.Handler) error {
	addr := net.JoinHostPort(labconfig.Loopback, strconv.Itoa(port))
	listener, err := net.Listen("tcp", net.JoinHostPort(labconfig.Loopback, strconv.Itoa(port)))
	if err != nil {
		return fmt.Errorf("gateway: listening on %s: %w", addr, err)
	}
	srv := strictServer(listener.Addr().String(), handler)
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
