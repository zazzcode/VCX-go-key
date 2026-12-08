package rest

import "net/http"

// Step 1 stubs for redirect and continue routes.
func (h *Handlers) ContinueTo(w http.ResponseWriter, r *http.Request)          { NotImplemented(w, r) }
func (h *Handlers) ContinueAllowlisted(w http.ResponseWriter, r *http.Request) { NotImplemented(w, r) }
func (h *Handlers) Redirect(w http.ResponseWriter, r *http.Request)            { NotImplemented(w, r) }
