package rest

import "net/http"

// Step 1 stubs for user document routes.
func (h *Handlers) ListDocuments(w http.ResponseWriter, r *http.Request)  { NotImplemented(w, r) }
func (h *Handlers) UploadDocument(w http.ResponseWriter, r *http.Request) { NotImplemented(w, r) }
func (h *Handlers) UploadDocumentChecked(w http.ResponseWriter, r *http.Request) {
	NotImplemented(w, r)
}
func (h *Handlers) UploadDocumentLegacy(w http.ResponseWriter, r *http.Request) { NotImplemented(w, r) }
func (h *Handlers) GetDocument(w http.ResponseWriter, r *http.Request)          { NotImplemented(w, r) }
func (h *Handlers) DocumentView(w http.ResponseWriter, r *http.Request)         { NotImplemented(w, r) }
func (h *Handlers) DocumentImage(w http.ResponseWriter, r *http.Request)        { NotImplemented(w, r) }
func (h *Handlers) DocumentByName(w http.ResponseWriter, r *http.Request)       { NotImplemented(w, r) }
func (h *Handlers) DocumentFile(w http.ResponseWriter, r *http.Request)         { NotImplemented(w, r) }
func (h *Handlers) DocumentFileView(w http.ResponseWriter, r *http.Request)     { NotImplemented(w, r) }
