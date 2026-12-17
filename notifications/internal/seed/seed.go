// Package seed holds the fake data of the service's store: what every start and every reset loads. The values are the
// first lab's (VCX-nestjs), so that a request written for one lab finds the same data in the other.
package seed

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/zazzcode/VCX-go/internal/labdata"
	"github.com/zazzcode/VCX-go/notifications/internal/store"
)

// The fake data's one announcement, as the first lab seeds it: the administrator's welcome to the lab.
const (
	welcomeTitle = "Welcome to VCX"
	welcomeBody  = "This is a sample exchange. Every account and every coin on it is invented."
)

// Receiver is where the lab's webhook receiver listens when no setting names it: the loopback and the first lab's port.
const Receiver = "http://127.0.0.1:4010"

// announcements is the fake data as the store holds it: the welcome, the first row, stamped with the one moment every
// record of the fake data carries, and not sent.
func announcements() []store.Announcement {
	return []store.Announcement{{ID: 1, Title: welcomeTitle, Body: welcomeBody, AuthorID: "u-admin", CreatedAt: labdata.Start}}
}

// alerts is the fake data's two alerts, one a user on a market of their own, both enabled: alice watches for bitcoin
// to fall, bob for ether to rise.
func alerts() []store.Alert {
	return []store.Alert{
		{ID: 1, UserID: "u-alice", Symbol: "BTC-USD", Direction: "BELOW", Threshold: "60000.00", Enabled: true, CreatedAt: labdata.Start},
		{ID: 2, UserID: "u-bob", Symbol: "ETH-USD", Direction: "ABOVE", Threshold: "4000.00", Enabled: true, CreatedAt: labdata.Start},
	}
}

// settings is the fake data's settings, one row a user: every channel on, and the webhook pointing at the receiver the
// lab runs, each user at a path of their own.
func settings(receiver string) []store.Settings {
	of := func(userID string) store.Settings {
		return store.Settings{
			UserID:     userID,
			WebhookURL: sqlNullString(receiver + "/webhook/" + userID),
			Email:      true, SMS: true, Webhook: true,
			UpdatedAt: labdata.Start,
		}
	}
	return []store.Settings{of("u-alice"), of("u-bob")}
}

// sqlNullString is a string the store keeps, present.
func sqlNullString(value string) sql.NullString {
	return sql.NullString{String: value, Valid: true}
}

// Put empties the store's tables and loads the fake data, the webhook URLs naming the receiver given. It answers how
// many records the store holds again.
func Put(ctx context.Context, s *store.Store, receiver string) (int, error) {
	if receiver == "" {
		receiver = Receiver
	}
	alerts, err := s.LoadAlerts(ctx, alerts())
	if err != nil {
		return 0, fmt.Errorf("the fake data: %w", err)
	}
	if err := s.LoadDeliveries(ctx); err != nil {
		return 0, fmt.Errorf("the fake data: %w", err)
	}
	settings, err := s.LoadSettings(ctx, settings(receiver))
	if err != nil {
		return 0, fmt.Errorf("the fake data: %w", err)
	}
	announcements, err := s.LoadAnnouncements(ctx, announcements())
	if err != nil {
		return 0, fmt.Errorf("the fake data: %w", err)
	}
	return alerts + settings + announcements, nil
}
