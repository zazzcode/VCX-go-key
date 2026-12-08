package rest

import "net/http"

// Step 1 stubs for administration, user directory, documentation, and diagnostics routes.
func (h *Handlers) ListUsers(w http.ResponseWriter, r *http.Request)      { NotImplemented(w, r) }
func (h *Handlers) SearchUsers(w http.ResponseWriter, r *http.Request)    { NotImplemented(w, r) }
func (h *Handlers) FilterUsers(w http.ResponseWriter, r *http.Request)    { NotImplemented(w, r) }
func (h *Handlers) CreateUser(w http.ResponseWriter, r *http.Request)     { NotImplemented(w, r) }
func (h *Handlers) AdminListUsers(w http.ResponseWriter, r *http.Request) { NotImplemented(w, r) }
func (h *Handlers) DirectoryHTML(w http.ResponseWriter, r *http.Request)  { NotImplemented(w, r) }
func (h *Handlers) UsersHTML(w http.ResponseWriter, r *http.Request)      { NotImplemented(w, r) }
func (h *Handlers) RevokeSessions(w http.ResponseWriter, r *http.Request) { NotImplemented(w, r) }
func (h *Handlers) AdminOpenAPI(w http.ResponseWriter, r *http.Request)   { NotImplemented(w, r) }
func (h *Handlers) PublicOpenAPI(w http.ResponseWriter, r *http.Request)  { NotImplemented(w, r) }
func (h *Handlers) Docs(w http.ResponseWriter, r *http.Request)           { NotImplemented(w, r) }
func (h *Handlers) DocsJSON(w http.ResponseWriter, r *http.Request)       { NotImplemented(w, r) }
func (h *Handlers) Diagnostics(w http.ResponseWriter, r *http.Request)    { NotImplemented(w, r) }
func (h *Handlers) DebugInfo(w http.ResponseWriter, r *http.Request)      { NotImplemented(w, r) }
func (h *Handlers) PprofStub(w http.ResponseWriter, r *http.Request)      { NotImplemented(w, r) }
