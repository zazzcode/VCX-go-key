package rest

import "net/http"

// Step 1 stubs for authentication and session routes.
func (h *Handlers) SignIn(w http.ResponseWriter, r *http.Request)        { NotImplemented(w, r) }
func (h *Handlers) PublicKey(w http.ResponseWriter, r *http.Request)     { NotImplemented(w, r) }
func (h *Handlers) CreateSession(w http.ResponseWriter, r *http.Request) { NotImplemented(w, r) }
func (h *Handlers) SignOut(w http.ResponseWriter, r *http.Request)       { NotImplemented(w, r) }
func (h *Handlers) Introspect(w http.ResponseWriter, r *http.Request)    { NotImplemented(w, r) }
func (h *Handlers) Resume(w http.ResponseWriter, r *http.Request)        { NotImplemented(w, r) }
func (h *Handlers) WhoAmI(w http.ResponseWriter, r *http.Request)        { NotImplemented(w, r) }
func (h *Handlers) Login(w http.ResponseWriter, r *http.Request)         { NotImplemented(w, r) }
func (h *Handlers) IssueToken(w http.ResponseWriter, r *http.Request)    { NotImplemented(w, r) }
func (h *Handlers) Remember(w http.ResponseWriter, r *http.Request)      { NotImplemented(w, r) }
func (h *Handlers) Refresh(w http.ResponseWriter, r *http.Request)       { NotImplemented(w, r) }
