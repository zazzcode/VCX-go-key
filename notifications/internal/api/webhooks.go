package api

import (
	"context"
	"database/sql"
	"errors"
	"strconv"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/zazzcode/VCX-go/internal/rpcauth"
	"github.com/zazzcode/VCX-go/notifications/internal/delivery"
	"github.com/zazzcode/VCX-go/notifications/internal/store"
	notificationsv1 "github.com/zazzcode/VCX-go/proto/notifications/v1"
)

// sample is the payload of a delivery a caller asks for on its own: a sample alert, crossed at a round price.
func sample() delivery.Payload {
	return delivery.Payload{AlertID: "0", Symbol: "BTC-USD", Direction: "ABOVE", Threshold: "1.00", Price: "42.00"}
}

// PreviewWebhook sends one delivery of a sample alert to a URL the caller names, and records the attempt. The send
// goes through the lab's own transport, which reaches the origins the run allows and no other address; the attempt is
// counted before it goes.
func (s *Server) PreviewWebhook(ctx context.Context, req *notificationsv1.PreviewWebhookRequest) (*notificationsv1.Delivery, error) {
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

// deliver sends one payload to the URL, signed with the caller's webhook secret, and records the attempt whatever the
// answer was: a failed attempt is a delivery that carries its error.
func (s *Server) deliver(ctx context.Context, userID, url string, attempts int32, payload delivery.Payload) (store.Delivery, error) {
	body, err := payload.Bytes()
	if err != nil {
		return store.Delivery{}, err
	}
	settings, err := s.store.SettingsOfUser(ctx, userID)
	if err != nil && !errors.Is(err, store.ErrNoSettings) {
		return store.Delivery{}, err
	}
	secret := s.sealing.Open(settings.WebhookSecret)
	row := store.Delivery{
		AlertID: 0, UserID: userID, URL: url, Status: "FAILED", Attempts: attempts,
		CreatedAt: time.Now(),
	}
	answer, err := s.out.Send(ctx, url, body, secret)
	row.ResponseBody = nullStringOf(answer)
	if err != nil {
		failure := err
		row.LastError = nullStringOf(failure.Error())
		if recorded, errRecord := s.store.RecordDelivery(ctx, row); errRecord == nil {
			return recorded, failure
		}
		return row, failure
	}
	row.Status = "DELIVERED"
	row.DeliveredAt = sql.NullTime{Time: time.Now(), Valid: true}
	return s.store.RecordDelivery(ctx, row)
}

// nullStringOf is a string as the store keeps it, present while it holds anything.
func nullStringOf(value string) sql.NullString {
	if value == "" {
		return sql.NullString{}
	}
	return sql.NullString{String: value, Valid: true}
}

// deliveryMessage is a row of the deliveries table as the API carries a delivery: the identifier as the API's string,
// and each moment in UTC, the taking absent until there is one.
func deliveryMessage(row store.Delivery) *notificationsv1.Delivery {
	message := &notificationsv1.Delivery{
		Id: strconv.FormatInt(row.ID, 10), AlertId: strconv.FormatInt(row.AlertID, 10), UserId: row.UserID,
		Url: row.URL, Status: statuses[row.Status], Attempts: row.Attempts, LastError: row.LastError.String,
		ResponseBody: row.ResponseBody.String, CreatedAt: timestamppb.New(row.CreatedAt.UTC()),
	}
	if row.DeliveredAt.Valid {
		message.DeliveredAt = timestamppb.New(row.DeliveredAt.Time.UTC())
	}
	return message
}

// statuses are the store's names of a delivery's states as the API's enum carries them.
var statuses = map[string]notificationsv1.DeliveryStatus{
	"PENDING":   notificationsv1.DeliveryStatus_DELIVERY_STATUS_PENDING,
	"DELIVERED": notificationsv1.DeliveryStatus_DELIVERY_STATUS_DELIVERED,
	"FAILED":    notificationsv1.DeliveryStatus_DELIVERY_STATUS_FAILED,
}
