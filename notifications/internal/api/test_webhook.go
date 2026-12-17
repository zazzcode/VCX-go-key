package api

import (
	"context"
	"database/sql"
	"time"

	"github.com/zazzcode/VCX-go/internal/rpcauth"
	"github.com/zazzcode/VCX-go/notifications/internal/store"
	notificationsv1 "github.com/zazzcode/VCX-go/proto/notifications/v1"
)

// TestWebhook sends a delivery of a sample alert to a URL the caller names, and answers the attempt whatever came of
// it: a delivery that was taken, or one that carries what went wrong.
func (s *Server) TestWebhook(ctx context.Context, req *notificationsv1.TestWebhookRequest) (*notificationsv1.Delivery, error) {
	if err := s.validate(ctx, req); err != nil {
		return nil, err
	}
	claims, ok := rpcauth.FromContext(ctx)
	if !ok {
		return nil, rpcauth.Unauthenticated()
	}
	return deliveryMessage(s.sendSample(ctx, claims.Subject, req.GetUrl())), nil
}

// sendSample sends the sample payload to the URL through the plain client and records the attempt: the delivery a
// caller asks for of a URL of their own, taken or not.
func (s *Server) sendSample(ctx context.Context, userID, rawURL string) store.Delivery {
	row := store.Delivery{AlertID: 0, UserID: userID, URL: rawURL, Status: "FAILED", Attempts: 1, CreatedAt: time.Now()}
	body, err := sample().Bytes()
	if err != nil {
		row.LastError = nullStringOf(err.Error())
		return row
	}
	settings, err := s.settingsOf(ctx, userID)
	if err != nil {
		row.LastError = nullStringOf(err.Error())
		return row
	}
	answer, err := s.out.Post(ctx, rawURL, body, s.sealing.Open(settings.WebhookSecret))
	row.ResponseBody = nullStringOf(answer)
	if err != nil {
		row.LastError = nullStringOf(err.Error())
	}
	row.Status = "DELIVERED"
	row.DeliveredAt = sql.NullTime{Time: time.Now(), Valid: true}
	if err != nil {
		row.Status, row.DeliveredAt = "FAILED", sql.NullTime{}
	}
	if recorded, errRecord := s.store.RecordDelivery(ctx, row); errRecord == nil {
		return recorded
	}
	return row
}
