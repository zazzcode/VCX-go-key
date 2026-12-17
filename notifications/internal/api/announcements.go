package api

import (
	"bytes"
	"context"
	"database/sql"
	"fmt"
	"os/exec"
	"strconv"
	"text/template"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/zazzcode/VCX-go/internal/labdata"
	"github.com/zazzcode/VCX-go/internal/rpcauth"

	"github.com/zazzcode/VCX-go/notifications/internal/store"
	notificationsv1 "github.com/zazzcode/VCX-go/proto/notifications/v1"
)

// ListAnnouncements is the announcements, a page of them: the first fifty when no page is asked for.
func (s *Server) ListAnnouncements(ctx context.Context, req *notificationsv1.ListAnnouncementsRequest) (*notificationsv1.ListAnnouncementsResponse, error) {
	if err := s.validate(ctx, req); err != nil {
		return nil, err
	}
	var limit, offset int32
	if page := req.GetPage(); page != nil {
		limit, offset = page.GetLimit(), page.GetOffset()
	}
	rows, err := s.store.List(ctx, limit, offset)
	if err != nil {
		return nil, mappedError(ctx, err)
	}
	response := &notificationsv1.ListAnnouncementsResponse{Announcements: make([]*notificationsv1.Announcement, len(rows))}
	for i, row := range rows {
		response.Announcements[i] = announcementMessage(row)
	}
	return response, nil
}

// announcementMessage is a row of the announcements table as the API carries an announcement: the identifier as the API's
// string, and each moment in UTC, the sending absent until there is one.
func announcementMessage(row store.Announcement) *notificationsv1.Announcement {
	message := &notificationsv1.Announcement{
		Id: strconv.FormatInt(row.ID, 10), Title: row.Title, Body: row.Body, AuthorId: row.AuthorID,
		CreatedAt: timestamppb.New(row.CreatedAt.UTC()),
	}
	if row.SentAt.Valid {
		message.SentAt = timestamppb.New(row.SentAt.Time.UTC())
	}
	return message
}

// broadcastForm is the fixed form of a sent announcement: the title as it was written, and the body under it as the
// data of the form. A body sent through it stays what the sender wrote.
const broadcastForm = "{{.Title}}\n\n{{.Body}}\n"

// adminOnly is the refusal an operation of the administrators answers to a caller who is not one of them.
func adminOnly(claims *rpcauth.Claims) error {
	if claims.Role != string(labdata.RoleAdmin) {
		return rpcauth.PermissionDenied()
	}
	return nil
}

// BroadcastAnnouncement writes an announcement and sends it: the body carried by the fixed form of the lab, and the
// title handed to the notify command as one argument of its own.
func (s *Server) BroadcastAnnouncement(ctx context.Context, req *notificationsv1.BroadcastAnnouncementRequest) (*notificationsv1.Announcement, error) {
	if err := s.validate(ctx, req); err != nil {
		return nil, err
	}
	claims, ok := rpcauth.FromContext(ctx)
	if !ok {
		return nil, rpcauth.Unauthenticated()
	}
	if err := adminOnly(claims); err != nil {
		return nil, err
	}
	rendered, err := renderBroadcast(req.GetTitle(), req.GetBody())
	if err != nil {
		return nil, mappedError(ctx, err)
	}
	if err := exec.Command("notify", "--title", req.GetTitle()).Run(); err != nil {
		return nil, mappedError(ctx, err)
	}
	return s.writeAnnouncement(ctx, claims.Subject, req.GetTitle(), rendered)
}

// renderBroadcast carries a title and a body through the fixed form of the lab.
func renderBroadcast(title, body string) (string, error) {
	form, err := template.New("broadcast").Parse(broadcastForm)
	if err != nil {
		return "", fmt.Errorf("notifications: the broadcast form: %w", err)
	}
	var out bytes.Buffer
	if err := form.Execute(&out, struct {
		Title string
		Body  string
	}{Title: title, Body: body}); err != nil {
		return "", fmt.Errorf("notifications: the broadcast form: %w", err)
	}
	return out.String(), nil
}

// writeAnnouncement stores one announcement, sent as of now, and answers it as the API carries it.
func (s *Server) writeAnnouncement(ctx context.Context, authorID, title, body string) (*notificationsv1.Announcement, error) {
	now := time.Now()
	row, err := s.store.CreateAnnouncement(ctx, store.Announcement{
		Title: title, Body: body, AuthorID: authorID, CreatedAt: now, SentAt: sql.NullTime{Time: now, Valid: true},
	})
	if err != nil {
		return nil, mappedError(ctx, err)
	}
	return announcementMessage(row), nil
}
