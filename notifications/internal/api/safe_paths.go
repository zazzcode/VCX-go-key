// key-only: notifications/internal/api/safe_paths.go

package api

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"

	"github.com/zazzcode/VCX-go/internal/labconfig"
	"github.com/zazzcode/VCX-go/internal/labconfig/labmode"
	"github.com/zazzcode/VCX-go/internal/rpcauth"
	"github.com/zazzcode/VCX-go/notifications/internal/delivery"
	"github.com/zazzcode/VCX-go/notifications/internal/server"
	notificationsv1 "github.com/zazzcode/VCX-go/proto/notifications/v1"
)

// safeServer is the service's handlers with the safe path of each operation that has one. Every other method is the
// Server's own, reached through the embedding.
type safeServer struct {
	*Server
}

// ListAnnouncements is the announcements, a page of them, as the published method answers it: the safe path, which the
// pattern makes the same call.
func (s *safeServer) ListAnnouncements(ctx context.Context, req *notificationsv1.ListAnnouncementsRequest) (*notificationsv1.ListAnnouncementsResponse, error) {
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

// TestWebhook is the safe path of TestWebhook: SSRF-001's counterpart's technique, the send through the lab's own
// transport, which reaches the origins the run allows and no other address, the attempt counted before it goes.
func (s *safeServer) TestWebhook(ctx context.Context, req *notificationsv1.TestWebhookRequest) (*notificationsv1.Delivery, error) {
	if err := s.validate(ctx, req); err != nil {
		return nil, err
	}
	claims, ok := rpcauth.FromContext(ctx)
	if !ok {
		return nil, rpcauth.Unauthenticated()
	}
	attempts := int32(s.counter.Add(req.GetUrl()))
	row, err := s.deliver(ctx, claims.Subject, req.GetUrl(), attempts, sample())
	switch {
	case errors.Is(err, delivery.ErrNotReachable):
		return nil, rpcauth.InvalidArgument("The URL is not one the lab may reach")
	case err != nil:
		return nil, mappedError(ctx, err)
	}
	return deliveryMessage(row), nil
}

// FetchAlerts is the safe path of FetchAlerts: SSRF-003's counterpart's technique, the read through the lab's own
// transport, which reaches the origins the run allows and no other address.
func (s *safeServer) FetchAlerts(ctx context.Context, req *notificationsv1.FetchAlertsRequest) (*notificationsv1.FetchAlertsResponse, error) {
	if err := s.validate(ctx, req); err != nil {
		return nil, err
	}
	if _, ok := rpcauth.FromContext(ctx); !ok {
		return nil, rpcauth.Unauthenticated()
	}
	body, err := s.out.Get(ctx, req.GetUrl())
	if errors.Is(err, delivery.ErrNotReachable) {
		return nil, rpcauth.InvalidArgument("The URL is not one the lab may reach")
	}
	if err != nil {
		return nil, mappedError(ctx, err)
	}
	return &notificationsv1.FetchAlertsResponse{Body: body}, nil
}

// SendAnnouncement is the safe path of SendAnnouncement: OS-001's counterpart, the announcement sent as
// BroadcastAnnouncement sends it, the title one argument of the notify command.
func (s *safeServer) SendAnnouncement(ctx context.Context, req *notificationsv1.SendAnnouncementRequest) (*notificationsv1.Announcement, error) {
	if err := s.validate(ctx, req); err != nil {
		return nil, err
	}
	return s.Server.BroadcastAnnouncement(ctx, &notificationsv1.BroadcastAnnouncementRequest{Title: req.GetTitle(), Body: req.GetBody()})
}

// WithSafePaths answers the options as the process is to run them, by its environment: as they came when the process runs
// vulnerable, and with the safe paths in place otherwise, every other field as it came. It is what the start names on its
// switch line, so it asks for nothing the start does not already hold. A value of the variable that is neither ends the
// process here, before anything listens; and so do handlers that are not the service's own, which no start gives.
func WithSafePaths(o server.Options, v labconfig.Values) server.Options {
	if labmode.Read(v) {
		slog.Info("notifications runs", "mode", labmode.Vulnerable)
		return o
	}
	handlers, ok := o.Notifications.(*Server)
	if !ok {
		slog.Error("notifications cannot start", "error", fmt.Errorf("the handlers are %T, and not the service's own", o.Notifications))
		os.Exit(1)
	}
	slog.Info("notifications runs", "mode", labmode.Safe)
	o.Notifications = &safeServer{Server: handlers}
	return o
}
