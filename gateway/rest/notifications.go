package rest

import "net/http"

// Step 1 stubs for deliveries, webhooks, and alert import routes.
func (h *Handlers) ListDeliveries(w http.ResponseWriter, r *http.Request)      { NotImplemented(w, r) }
func (h *Handlers) PreviewWebhook(w http.ResponseWriter, r *http.Request)      { NotImplemented(w, r) }
func (h *Handlers) ImportAlerts(w http.ResponseWriter, r *http.Request)        { NotImplemented(w, r) }
func (h *Handlers) ImportAlertsFromURL(w http.ResponseWriter, r *http.Request) { NotImplemented(w, r) }
func (h *Handlers) FetchAlerts(w http.ResponseWriter, r *http.Request)         { NotImplemented(w, r) }
func (h *Handlers) ImportAlertsGzip(w http.ResponseWriter, r *http.Request)    { NotImplemented(w, r) }
func (h *Handlers) ImportAlertsGzipLimited(w http.ResponseWriter, r *http.Request) {
	NotImplemented(w, r)
}
