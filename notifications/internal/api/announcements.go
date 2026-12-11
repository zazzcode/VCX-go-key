package api

import (
	"context"
	"strconv"

	"google.golang.org/protobuf/types/known/timestamppb"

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
	//switch: rows, err := s.store.List(ctx, limit, offset)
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
