package rest

import (
	"net/http"

	"github.com/zazzcode/VCX-go/gateway/clients"
	notificationsv1 "github.com/zazzcode/VCX-go/proto/notifications/v1"
)

type announcementJSON struct {
	ID        string  `json:"id"`
	Title     string  `json:"title"`
	Body      string  `json:"body"`
	AuthorID  string  `json:"authorId"`
	CreatedAt string  `json:"createdAt"`
	SentAt    *string `json:"sentAt"`
}

// ListAnnouncements serves GET /api/v1/announcements by calling notifications.ListAnnouncements and answering
// VCX-nestjs's JSON array shape.
func (h *Handlers) ListAnnouncements(w http.ResponseWriter, r *http.Request) {
	var reply notificationsv1.ListAnnouncementsResponse
	if err := clients.RestCall(r.Context(), h.Clients.Notifications, notificationsv1.Notifications_ListAnnouncements_FullMethodName, &notificationsv1.ListAnnouncementsRequest{}, &reply); err != nil {
		writeGRPCError(w, err)
		return
	}
	out := make([]announcementJSON, len(reply.GetAnnouncements()))
	for i, a := range reply.GetAnnouncements() {
		createdAt := ""
		if ts := a.GetCreatedAt(); ts != nil {
			createdAt = ts.AsTime().UTC().Format("2006-01-02T15:04:05.000Z")
		}
		var sentAt *string
		if ts := a.GetSentAt(); ts != nil {
			s := ts.AsTime().UTC().Format("2006-01-02T15:04:05.000Z")
			sentAt = &s
		}
		out[i] = announcementJSON{
			ID:        a.GetId(),
			Title:     a.GetTitle(),
			Body:      a.GetBody(),
			AuthorID:  a.GetAuthorId(),
			CreatedAt: createdAt,
			SentAt:    sentAt,
		}
	}
	writeJSON(w, http.StatusOK, out)
}

// Step 1 stubs for the remaining announcement routes.
func (h *Handlers) GetAnnouncement(w http.ResponseWriter, r *http.Request)  { NotImplemented(w, r) }
func (h *Handlers) AnnouncementHTML(w http.ResponseWriter, r *http.Request) { NotImplemented(w, r) }
func (h *Handlers) AnnouncementPage(w http.ResponseWriter, r *http.Request) { NotImplemented(w, r) }
func (h *Handlers) BroadcastAnnouncement(w http.ResponseWriter, r *http.Request) {
	NotImplemented(w, r)
}
func (h *Handlers) NotifyAnnouncement(w http.ResponseWriter, r *http.Request) { NotImplemented(w, r) }
func (h *Handlers) SendAnnouncement(w http.ResponseWriter, r *http.Request)   { NotImplemented(w, r) }
