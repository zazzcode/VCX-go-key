package api

import (
	"context"
	"errors"
	"net/url"

	"github.com/zazzcode/VCX-go/internal/rpcauth"
	"github.com/zazzcode/VCX-go/notifications/internal/delivery"
	"github.com/zazzcode/VCX-go/notifications/internal/store"
	notificationsv1 "github.com/zazzcode/VCX-go/proto/notifications/v1"
)

// SetWebhookUrl is the caller's webhook URL, checked as it is saved: an http or https URL on the origin the run
// allows, and no other.
func (s *Server) SetWebhookUrl(ctx context.Context, req *notificationsv1.SetWebhookUrlRequest) (*notificationsv1.Settings, error) {
	if err := s.validate(ctx, req); err != nil {
		return nil, err
	}
	if err := s.checkWebhookUrl(req.GetUrl()); err != nil {
		return nil, err
	}
	return s.saveWebhookUrl(ctx, req.GetUrl())
}

// RegisterWebhook is the caller's webhook URL, kept and checked when it is used: the URL is verified by one delivery
// of the sample payload through the lab's own transport, which reaches the origins the run allows and no other
// address, and a URL that does not take it is not kept.
func (s *Server) RegisterWebhook(ctx context.Context, req *notificationsv1.RegisterWebhookRequest) (*notificationsv1.Settings, error) {
	if err := s.validate(ctx, req); err != nil {
		return nil, err
	}
	claims, ok := rpcauth.FromContext(ctx)
	if !ok {
		return nil, rpcauth.Unauthenticated()
	}
	if _, err := s.deliver(ctx, claims.Subject, req.GetUrl(), int32(s.counter.Add(req.GetUrl())), sample()); err != nil {
		if errors.Is(err, delivery.ErrNotReachable) {
			return nil, rpcauth.InvalidArgument("The URL is not one the lab may reach")
		}
		return nil, mappedError(ctx, err)
	}
	return s.saveWebhookUrl(ctx, req.GetUrl())
}

// checkWebhookUrl is a webhook URL as the run reads it when a URL is checked without being used: http or https, and
// the origin the run allows, the receiver's.
func (s *Server) checkWebhookUrl(raw string) error {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return rpcauth.InvalidArgument("The webhook URL is not an http or https URL")
	}
	if u.Scheme+"://"+u.Host != s.receiver {
		return rpcauth.InvalidArgument("The webhook URL is not at the receiver the lab runs")
	}
	return nil
}

// saveWebhookUrl writes the caller's webhook URL and answers the settings it leaves.
func (s *Server) saveWebhookUrl(ctx context.Context, raw string) (*notificationsv1.Settings, error) {
	claims, ok := rpcauth.FromContext(ctx)
	if !ok {
		return nil, rpcauth.Unauthenticated()
	}
	settings, err := s.settingsOf(ctx, claims.Subject)
	if err != nil {
		return nil, mappedError(ctx, err)
	}
	settings.WebhookURL = nullStringOf(raw)
	if _, err := s.store.SaveSettings(ctx, settings); err != nil {
		return nil, mappedError(ctx, err)
	}
	return settingsMessage(settings), nil
}

// settingsOf is the caller's settings, a row of their own where none was ever written.
func (s *Server) settingsOf(ctx context.Context, userID string) (store.Settings, error) {
	settings, err := s.store.SettingsOfUser(ctx, userID)
	if errors.Is(err, store.ErrNoSettings) {
		return store.Settings{UserID: userID, Email: true, SMS: true, Webhook: true}, nil
	}
	return settings, err
}

// settingsMessage is a row of the user_settings table as the API carries it.
func settingsMessage(row store.Settings) *notificationsv1.Settings {
	return &notificationsv1.Settings{
		UserId: row.UserID, WebhookUrl: row.WebhookURL.String, Email: row.Email, Sms: row.SMS,
		Webhook: row.Webhook, WebhookSecret: row.WebhookSecret.String,
	}
}
