package api

import (
	"context"

	notificationsv1 "github.com/zazzcode/VCX-go/proto/notifications/v1"
)

// UserAlerts is the alerts owned by the named user. In Step 1 no alerts are seeded, so every valid request answers an
// empty list.
func (s *Server) UserAlerts(ctx context.Context, req *notificationsv1.UserAlertsRequest) (*notificationsv1.UserAlertsResponse, error) {
	if err := s.validate(ctx, req); err != nil {
		return nil, err
	}
	return &notificationsv1.UserAlertsResponse{}, nil
}
