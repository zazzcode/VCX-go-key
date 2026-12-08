package rest

import (
	"net/http"

	"github.com/zazzcode/VCX-go/gateway/clients"
	accountsv1 "github.com/zazzcode/VCX-go/proto/accounts/v1"
)

type userJSON struct {
	ID          string  `json:"id"`
	Email       string  `json:"email"`
	DisplayName string  `json:"displayName"`
	Role        string  `json:"role"`
	Preferences any     `json:"preferences"`
	AvatarURL   *string `json:"avatarUrl"`
	CreatedAt   string  `json:"createdAt"`
}

// ProfileMe serves GET /api/v1/profile/me by calling accounts.CurrentUser and mapping the reply to VCX-nestjs's User
// JSON shape.
func (h *Handlers) ProfileMe(w http.ResponseWriter, r *http.Request) {
	var reply accountsv1.User
	if err := clients.RestCall(r.Context(), h.Clients.Accounts, accountsv1.Accounts_CurrentUser_FullMethodName, &accountsv1.CurrentUserRequest{}, &reply); err != nil {
		writeGRPCError(w, err)
		return
	}
	var avatar *string
	if v := reply.GetAvatarUrl(); v != "" {
		avatar = &v
	}
	var prefs any = map[string]any{}
	if p := reply.GetPreferences().GetValue(); p != nil {
		prefs = p.AsInterface()
	}
	createdAt := ""
	if ts := reply.GetCreatedAt(); ts != nil {
		createdAt = ts.AsTime().UTC().Format("2006-01-02T15:04:05.000Z")
	}
	role := "USER"
	if reply.GetRole() == accountsv1.Role_ROLE_ADMIN {
		role = "ADMIN"
	}
	writeJSON(w, http.StatusOK, userJSON{
		ID:          reply.GetId(),
		Email:       reply.GetEmail(),
		DisplayName: reply.GetDisplayName(),
		Role:        role,
		Preferences: prefs,
		AvatarURL:   avatar,
		CreatedAt:   createdAt,
	})
}

// Step 1 stubs for the remaining profile routes (and GET /api/v1/me/summary, POST /api/v1/profile/preferences).
func (h *Handlers) MeSummary(w http.ResponseWriter, r *http.Request)           { NotImplemented(w, r) }
func (h *Handlers) ReplaceProfile(w http.ResponseWriter, r *http.Request)      { NotImplemented(w, r) }
func (h *Handlers) PatchProfile(w http.ResponseWriter, r *http.Request)        { NotImplemented(w, r) }
func (h *Handlers) FetchAvatar(w http.ResponseWriter, r *http.Request)         { NotImplemented(w, r) }
func (h *Handlers) ImportAvatar(w http.ResponseWriter, r *http.Request)        { NotImplemented(w, r) }
func (h *Handlers) PreferencesCSRFPage(w http.ResponseWriter, r *http.Request) { NotImplemented(w, r) }
func (h *Handlers) UpdatePreferencesJSON(w http.ResponseWriter, r *http.Request) {
	NotImplemented(w, r)
}
func (h *Handlers) UpdatePreferencesCSRF(w http.ResponseWriter, r *http.Request) {
	NotImplemented(w, r)
}
func (h *Handlers) UpdatePreferencesForm(w http.ResponseWriter, r *http.Request) {
	NotImplemented(w, r)
}
