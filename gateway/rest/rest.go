// Package rest holds the gateway's REST handlers: health, reset, pass-through endpoints, and stubs for the routes not
// answering yet.
package rest

import (
	"encoding/json"
	"net/http"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/zazzcode/VCX-go/gateway/clients"
	commonv1 "github.com/zazzcode/VCX-go/proto/common/v1"
)

// Handlers holds the shared service clients for REST endpoints. No per-request state is stored on it.
type Handlers struct {
	Clients *clients.Clients
}

// Routes is the gateway's REST surface, one method a route, in the order the mux registers them. The handlers are what
// the start puts on the value the gateway runs with, and the mux registers what that value holds, so a method replaced
// on the value is the one that answers.
type Routes interface {
	// Lab endpoints
	Health(w http.ResponseWriter, r *http.Request)
	Reset(w http.ResponseWriter, r *http.Request)

	// Auth & redirects
	SignIn(w http.ResponseWriter, r *http.Request)
	PublicKey(w http.ResponseWriter, r *http.Request)
	CreateSession(w http.ResponseWriter, r *http.Request)
	SignOut(w http.ResponseWriter, r *http.Request)
	Introspect(w http.ResponseWriter, r *http.Request)
	Resume(w http.ResponseWriter, r *http.Request)
	WhoAmI(w http.ResponseWriter, r *http.Request)
	Login(w http.ResponseWriter, r *http.Request)
	IssueToken(w http.ResponseWriter, r *http.Request)
	Remember(w http.ResponseWriter, r *http.Request)
	Refresh(w http.ResponseWriter, r *http.Request)
	ContinueTo(w http.ResponseWriter, r *http.Request)
	ContinueAllowlisted(w http.ResponseWriter, r *http.Request)
	Redirect(w http.ResponseWriter, r *http.Request)

	// Profile & preferences
	ProfileMe(w http.ResponseWriter, r *http.Request)
	MeSummary(w http.ResponseWriter, r *http.Request)
	ReplaceProfile(w http.ResponseWriter, r *http.Request)
	PatchProfile(w http.ResponseWriter, r *http.Request)
	FetchAvatar(w http.ResponseWriter, r *http.Request)
	ImportAvatar(w http.ResponseWriter, r *http.Request)
	PreferencesCSRFPage(w http.ResponseWriter, r *http.Request)
	UpdatePreferencesJSON(w http.ResponseWriter, r *http.Request)
	UpdatePreferencesCSRF(w http.ResponseWriter, r *http.Request)
	UpdatePreferencesForm(w http.ResponseWriter, r *http.Request)

	// Documents
	ListDocuments(w http.ResponseWriter, r *http.Request)
	UploadDocument(w http.ResponseWriter, r *http.Request)
	UploadDocumentChecked(w http.ResponseWriter, r *http.Request)
	UploadDocumentLegacy(w http.ResponseWriter, r *http.Request)
	GetDocument(w http.ResponseWriter, r *http.Request)
	DocumentByName(w http.ResponseWriter, r *http.Request)
	DocumentFile(w http.ResponseWriter, r *http.Request)
	DocumentImage(w http.ResponseWriter, r *http.Request)
	DocumentView(w http.ResponseWriter, r *http.Request)
	DocumentFileView(w http.ResponseWriter, r *http.Request)

	// Admin, users, OpenAPI, docs, diagnostics
	ListUsers(w http.ResponseWriter, r *http.Request)
	SearchUsers(w http.ResponseWriter, r *http.Request)
	FilterUsers(w http.ResponseWriter, r *http.Request)
	CreateUser(w http.ResponseWriter, r *http.Request)
	AdminListUsers(w http.ResponseWriter, r *http.Request)
	DirectoryHTML(w http.ResponseWriter, r *http.Request)
	UsersHTML(w http.ResponseWriter, r *http.Request)
	RevokeSessions(w http.ResponseWriter, r *http.Request)
	AdminOpenAPI(w http.ResponseWriter, r *http.Request)
	PublicOpenAPI(w http.ResponseWriter, r *http.Request)
	Docs(w http.ResponseWriter, r *http.Request)
	DocsJSON(w http.ResponseWriter, r *http.Request)
	Diagnostics(w http.ResponseWriter, r *http.Request)
	DebugInfo(w http.ResponseWriter, r *http.Request)
	PprofStub(w http.ResponseWriter, r *http.Request)

	// Status & markets
	Status(w http.ResponseWriter, r *http.Request)
	StatusJSON(w http.ResponseWriter, r *http.Request)
	PublicStatus(w http.ResponseWriter, r *http.Request)
	Ticker(w http.ResponseWriter, r *http.Request)
	PartnerTicker(w http.ResponseWriter, r *http.Request)
	PublicTicker(w http.ResponseWriter, r *http.Request)
	PublicDiagnostics(w http.ResponseWriter, r *http.Request)

	// Trading
	AdminDeposit(w http.ResponseWriter, r *http.Request)
	AdminTickPrices(w http.ResponseWriter, r *http.Request)
	Withdraw(w http.ResponseWriter, r *http.Request)
	ReplaceOrderMemo(w http.ResponseWriter, r *http.Request)
	PatchOrder(w http.ResponseWriter, r *http.Request)
	ListReports(w http.ResponseWriter, r *http.Request)
	GetReport(w http.ResponseWriter, r *http.Request)
	ReportFile(w http.ResponseWriter, r *http.Request)
	ReportFiles(w http.ResponseWriter, r *http.Request)
	TradesCSV(w http.ResponseWriter, r *http.Request)
	TradesJSON(w http.ResponseWriter, r *http.Request)
	TradesRawCSV(w http.ResponseWriter, r *http.Request)
	ImportBundle(w http.ResponseWriter, r *http.Request)
	ImportBundleChecked(w http.ResponseWriter, r *http.Request)

	// Announcements
	ListAnnouncements(w http.ResponseWriter, r *http.Request)
	GetAnnouncement(w http.ResponseWriter, r *http.Request)
	AnnouncementHTML(w http.ResponseWriter, r *http.Request)
	AnnouncementPage(w http.ResponseWriter, r *http.Request)
	BroadcastAnnouncement(w http.ResponseWriter, r *http.Request)
	NotifyAnnouncement(w http.ResponseWriter, r *http.Request)
	SendAnnouncement(w http.ResponseWriter, r *http.Request)

	// Deliveries, webhooks, and alerts
	ListDeliveries(w http.ResponseWriter, r *http.Request)
	PreviewWebhook(w http.ResponseWriter, r *http.Request)
	ImportAlerts(w http.ResponseWriter, r *http.Request)
	ImportAlertsFromURL(w http.ResponseWriter, r *http.Request)
	FetchAlerts(w http.ResponseWriter, r *http.Request)
	ImportAlertsGzip(w http.ResponseWriter, r *http.Request)
	ImportAlertsGzipLimited(w http.ResponseWriter, r *http.Request)
}

// The gateway's handlers are one implementation of its REST surface.
var _ Routes = (*Handlers)(nil)

// errorBody is VCX-nestjs's REST error payload.
type errorBody struct {
	StatusCode int    `json:"statusCode"`
	Message    string `json:"message"`
	Error      string `json:"error,omitempty"`
}

// nodeReasons are the reason phrases of the HTTP statuses where Node's table, which VCX-nestjs writes, differs from Go's.
var nodeReasons = map[int]string{
	http.StatusRequestEntityTooLarge:        "Payload Too Large",
	http.StatusRequestURITooLong:            "URI Too Long",
	http.StatusRequestedRangeNotSatisfiable: "Range Not Satisfiable",
}

// StatusText is the reason phrase VCX-nestjs writes with an HTTP status, Node's table: "Payload Too Large" for 413,
// where Go's table holds the older phrase.
func StatusText(code int) string {
	if reason, ok := nodeReasons[code]; ok {
		return reason
	}
	return http.StatusText(code)
}

// WriteError answers an error of the gateway's own in VCX-nestjs's REST shape: the status, the message and the reason
// phrase. It is the one writer of that shape beside writeGRPCError.
func WriteError(w http.ResponseWriter, code int, message string) {
	writeJSON(w, code, errorBody{StatusCode: code, Message: message, Error: StatusText(code)})
}

// writeJSON serializes body as JSON with the given HTTP status code.
func writeJSON(w http.ResponseWriter, statusCode int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(statusCode)
	_ = json.NewEncoder(w).Encode(body)
}

// NotImplemented answers 501 Not Implemented in VCX-nestjs's REST error shape without calling any backend service.
func NotImplemented(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusNotImplemented, errorBody{
		StatusCode: http.StatusNotImplemented,
		Message:    "Not implemented",
		Error:      StatusText(http.StatusNotImplemented),
	})
}

// writeGRPCError maps a gRPC error to VCX-nestjs's HTTP status and JSON error body, preferring an attached
// vcx.common.v1.ErrorDetail when present and never writing a stack trace.
func writeGRPCError(w http.ResponseWriter, err error) {
	st, ok := status.FromError(err)
	if !ok {
		writeJSON(w, http.StatusInternalServerError, errorBody{
			StatusCode: http.StatusInternalServerError,
			Message:    "Something went wrong",
		})
		return
	}
	for _, one := range st.Details() {
		if detail, ok := one.(*commonv1.ErrorDetail); ok {
			code := int(detail.GetStatusCode())
			if code == 0 {
				code = httpStatusForGRPC(st.Code())
			}
			msg := detail.GetMessage()
			if msg == "" {
				msg = st.Message()
			}
			errText := detail.GetError()
			if errText == "" && code != http.StatusInternalServerError {
				errText = StatusText(code)
			}
			writeJSON(w, code, errorBody{StatusCode: code, Message: msg, Error: errText})
			return
		}
	}
	code := httpStatusForGRPC(st.Code())
	switch st.Code() {
	case codes.Unavailable, codes.DeadlineExceeded:
		writeJSON(w, code, errorBody{
			StatusCode: code,
			Message:    "Service unavailable",
			Error:      StatusText(code),
		})
	case codes.Unauthenticated, codes.PermissionDenied, codes.InvalidArgument, codes.NotFound, codes.AlreadyExists, codes.FailedPrecondition, codes.ResourceExhausted:
		msg := st.Message()
		if msg == "" {
			msg = StatusText(code)
		}
		writeJSON(w, code, errorBody{
			StatusCode: code,
			Message:    msg,
			Error:      StatusText(code),
		})
	default:
		writeJSON(w, http.StatusInternalServerError, errorBody{
			StatusCode: http.StatusInternalServerError,
			Message:    "Something went wrong",
		})
	}
}

func httpStatusForGRPC(c codes.Code) int {
	switch c {
	case codes.Unauthenticated:
		return http.StatusUnauthorized
	case codes.PermissionDenied:
		return http.StatusForbidden
	case codes.InvalidArgument:
		return http.StatusBadRequest
	case codes.NotFound:
		return http.StatusNotFound
	case codes.AlreadyExists, codes.FailedPrecondition:
		return http.StatusConflict
	case codes.Unavailable, codes.DeadlineExceeded:
		return http.StatusServiceUnavailable
	case codes.ResourceExhausted:
		return http.StatusTooManyRequests
	default:
		return http.StatusInternalServerError
	}
}
