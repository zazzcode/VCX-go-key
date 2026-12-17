package api

import (
	"context"
	"errors"
	"strconv"

	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/zazzcode/VCX-go/internal/rpcauth"
	"github.com/zazzcode/VCX-go/notifications/internal/store"
	commonv1 "github.com/zazzcode/VCX-go/proto/common/v1"
	notificationsv1 "github.com/zazzcode/VCX-go/proto/notifications/v1"
)

// UserAlerts is the alerts owned by the named user, as the gateway resolves User.alerts.
func (s *Server) UserAlerts(ctx context.Context, req *notificationsv1.UserAlertsRequest) (*notificationsv1.UserAlertsResponse, error) {
	if err := s.validate(ctx, req); err != nil {
		return nil, err
	}
	rows, err := s.store.AlertsOfUser(ctx, req.GetUserId(), 0, 0)
	if err != nil {
		return nil, mappedError(ctx, err)
	}
	return &notificationsv1.UserAlertsResponse{Alerts: alertMessages(rows)}, nil
}

// DeleteAlert removes the caller's alert and answers it. An alert of another user's is not there.
func (s *Server) DeleteAlert(ctx context.Context, req *notificationsv1.DeleteAlertRequest) (*notificationsv1.Alert, error) {
	if err := s.validate(ctx, req); err != nil {
		return nil, err
	}
	claims, ok := rpcauth.FromContext(ctx)
	if !ok {
		return nil, rpcauth.Unauthenticated()
	}
	id, err := strconv.ParseInt(req.GetId(), 10, 64)
	if err != nil {
		return nil, rpcauth.InvalidArgument("The alert's identifier is not a number")
	}
	row, err := s.store.DeleteAlert(ctx, id, claims.Subject)
	if errors.Is(err, store.ErrNoAlert) {
		return nil, rpcauth.NotFound("No such alert")
	}
	if err != nil {
		return nil, mappedError(ctx, err)
	}
	return alertMessage(row), nil
}

// directions are the store's names of an alert's sides as the API's enum carries them.
var directions = map[string]notificationsv1.AlertDirection{
	"ABOVE": notificationsv1.AlertDirection_ALERT_DIRECTION_ABOVE,
	"BELOW": notificationsv1.AlertDirection_ALERT_DIRECTION_BELOW,
}

// alertMessages is the store's rows as the API carries alerts.
func alertMessages(rows []store.Alert) []*notificationsv1.Alert {
	alerts := make([]*notificationsv1.Alert, len(rows))
	for i, row := range rows {
		alerts[i] = alertMessage(row)
	}
	return alerts
}

// alertMessage is a row of the alerts table as the API carries an alert: the identifier as the API's string, the level
// as the API's decimal, and each moment in UTC, the firing absent until there is one.
func alertMessage(row store.Alert) *notificationsv1.Alert {
	message := &notificationsv1.Alert{
		Id:        strconv.FormatInt(row.ID, 10),
		UserId:    row.UserID,
		Symbol:    row.Symbol,
		Direction: directions[row.Direction],
		Threshold: &commonv1.Decimal{Value: row.Threshold},
		Enabled:   row.Enabled,
		CreatedAt: timestamppb.New(row.CreatedAt.UTC()),
	}
	if row.Label.Valid {
		message.Label = &row.Label.String
	}
	if row.LastTriggeredAt.Valid {
		message.LastTriggeredAt = timestamppb.New(row.LastTriggeredAt.Time.UTC())
	}
	return message
}
