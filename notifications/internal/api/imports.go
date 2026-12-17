package api

import (
	"context"
	"errors"
	"time"

	"github.com/zazzcode/VCX-go/internal/rpcauth"
	"github.com/zazzcode/VCX-go/notifications/internal/delivery"
	"github.com/zazzcode/VCX-go/notifications/internal/store"
	notificationsv1 "github.com/zazzcode/VCX-go/proto/notifications/v1"
)

// ImportAlerts imports the alerts given as their content, a feed's array of them, and writes each as the caller's own
// alert.
func (s *Server) ImportAlerts(ctx context.Context, req *notificationsv1.ImportAlertsRequest) (*notificationsv1.ImportAlertsResponse, error) {
	feed, err := delivery.ParseFeed(req.GetContent())
	if err != nil {
		return nil, rpcauth.InvalidArgument("The content is not a feed of alerts")
	}
	return s.importFeed(ctx, feed)
}

// ImportAlertsFromUrl imports the alerts at a URL the lab may reach: the feed is read through the lab's own transport,
// which reaches the origins the run allows and no other address, and each alert is written as the caller's own.
func (s *Server) ImportAlertsFromUrl(ctx context.Context, req *notificationsv1.ImportAlertsFromUrlRequest) (*notificationsv1.ImportAlertsResponse, error) {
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
	feed, err := delivery.ParseFeed([]byte(body))
	if err != nil {
		return nil, rpcauth.InvalidArgument("What is at the URL is not a feed of alerts")
	}
	return s.importFeed(ctx, feed)
}

// importFeed writes each alert of a feed as the caller's own and answers what it wrote.
func (s *Server) importFeed(ctx context.Context, feed []delivery.FeedAlert) (*notificationsv1.ImportAlertsResponse, error) {
	claims, ok := rpcauth.FromContext(ctx)
	if !ok {
		return nil, rpcauth.Unauthenticated()
	}
	response := &notificationsv1.ImportAlertsResponse{Alerts: make([]*notificationsv1.Alert, len(feed))}
	for i, one := range feed {
		row, err := s.store.CreateAlert(ctx, store.Alert{
			UserID: claims.Subject, Symbol: one.Symbol, Direction: one.Direction, Threshold: one.Threshold,
			Enabled: true, CreatedAt: time.Now(),
		})
		if err != nil {
			return nil, mappedError(ctx, err)
		}
		response.Alerts[i] = alertMessage(row)
	}
	return response, nil
}
