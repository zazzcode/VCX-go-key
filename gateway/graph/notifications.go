package graph

import (
	"context"

	"github.com/zazzcode/VCX-go/gateway/clients"
	"github.com/zazzcode/VCX-go/gateway/graph/generated"
	"github.com/zazzcode/VCX-go/gateway/graph/scalar"
	notificationsv1 "github.com/zazzcode/VCX-go/proto/notifications/v1"
)

// announcements resolves Query.announcements by calling notifications.ListAnnouncements.
func (r *Resolver) announcements(ctx context.Context) ([]*generated.Announcement, error) {
	var reply notificationsv1.ListAnnouncementsResponse
	if err := clients.GraphCall(ctx, r.Clients.Notifications, notificationsv1.Notifications_ListAnnouncements_FullMethodName, &notificationsv1.ListAnnouncementsRequest{}, &reply); err != nil {
		return nil, err
	}
	out := make([]*generated.Announcement, len(reply.GetAnnouncements()))
	for i, a := range reply.GetAnnouncements() {
		out[i] = mapAnnouncement(a)
	}
	return out, nil
}

// userAlerts resolves User.alerts by calling notifications.UserAlerts as the system.
func (r *Resolver) userAlerts(ctx context.Context, obj *generated.User) ([]*generated.Alert, error) {
	sysCtx := clients.WithSystem(ctx, r.Clients.InternalToken)
	var reply notificationsv1.UserAlertsResponse
	if err := clients.GraphCall(sysCtx, r.Clients.Notifications, notificationsv1.Notifications_UserAlerts_FullMethodName, &notificationsv1.UserAlertsRequest{UserId: obj.ID}, &reply); err != nil {
		return nil, err
	}
	out := make([]*generated.Alert, len(reply.GetAlerts()))
	for i, a := range reply.GetAlerts() {
		out[i] = mapAlert(a)
	}
	return out, nil
}

func mapAnnouncement(a *notificationsv1.Announcement) *generated.Announcement {
	var createdAt scalar.DateTime
	if ts := a.GetCreatedAt(); ts != nil {
		createdAt = scalar.DateTime(ts.AsTime().UTC())
	}
	var sentAt *scalar.DateTime
	if ts := a.GetSentAt(); ts != nil {
		dt := scalar.DateTime(ts.AsTime().UTC())
		sentAt = &dt
	}
	return &generated.Announcement{
		ID:        a.GetId(),
		Title:     a.GetTitle(),
		Body:      a.GetBody(),
		AuthorID:  a.GetAuthorId(),
		CreatedAt: createdAt,
		SentAt:    sentAt,
	}
}

func mapAlert(a *notificationsv1.Alert) *generated.Alert {
	var createdAt scalar.DateTime
	if ts := a.GetCreatedAt(); ts != nil {
		createdAt = scalar.DateTime(ts.AsTime().UTC())
	}
	var lastTriggeredAt *scalar.DateTime
	if ts := a.GetLastTriggeredAt(); ts != nil {
		dt := scalar.DateTime(ts.AsTime().UTC())
		lastTriggeredAt = &dt
	}
	return &generated.Alert{
		ID:              a.GetId(),
		UserID:          a.GetUserId(),
		Symbol:          a.GetSymbol(),
		Direction:       mapAlertDirection(a.GetDirection()),
		Threshold:       scalar.Decimal(a.GetThreshold().GetValue()),
		Label:           a.Label,
		Enabled:         a.GetEnabled(),
		LastTriggeredAt: lastTriggeredAt,
		CreatedAt:       createdAt,
	}
}

func mapAlertDirection(d notificationsv1.AlertDirection) generated.AlertDirection {
	switch d {
	case notificationsv1.AlertDirection_ALERT_DIRECTION_BELOW:
		return generated.AlertDirectionBelow
	default:
		return generated.AlertDirectionAbove
	}
}
