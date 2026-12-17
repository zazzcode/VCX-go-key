package store

import (
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/zazzcode/VCX-go/internal/labdata"
)

// oneAlert is the fake data's shape of an alert, on the market named, for the user named.
func oneAlert(userID, symbol string) Alert {
	return Alert{UserID: userID, Symbol: symbol, Direction: "ABOVE", Threshold: "100.00", Enabled: true, CreatedAt: labdata.Start}
}

// TestAlertsAreWrittenReadAndPaged: an alert is written and answered with its identifier; a user's alerts are read by
// the user alone; the enabled alerts are read for an evaluation; the label and the firing, absent and present, are
// read as they were written.
func TestAlertsAreWrittenReadAndPaged(t *testing.T) {
	s := opened(t)
	alice, err := s.CreateAlert(t.Context(), oneAlert("u-alice", "BTC-USD"))
	if err != nil {
		t.Fatalf("writing an alert: %v", err)
	}
	if alice.ID == 0 {
		t.Fatalf("the alert was written without an identifier: %+v", alice)
	}
	bob := oneAlert("u-bob", "ETH-USD")
	bob.Label = sql.NullString{String: "take profit", Valid: true}
	bob.Expression = sql.NullString{String: "price > 100", Valid: true}
	if _, err = s.CreateAlert(t.Context(), bob); err != nil {
		t.Fatalf("writing a second alert: %v", err)
	}
	hers, err := s.AlertsOfUser(t.Context(), "u-alice", 0, 0)
	if err != nil || len(hers) != 1 {
		t.Fatalf("alice's alerts are %v, %v, and not one", hers, err)
	}
	if hers[0].Symbol != "BTC-USD" || hers[0].Label.Valid || hers[0].Expression.Valid {
		t.Errorf("the alert read is %+v", hers[0])
	}
	his, err := s.AlertsOfUser(t.Context(), "u-bob", 0, 0)
	if err != nil || len(his) != 1 {
		t.Fatalf("bob's alerts are %v, %v, and not one", his, err)
	}
	if his[0].Label.String != "take profit" || his[0].Expression.String != "price > 100" {
		t.Errorf("the alert read is %+v", his[0])
	}
	enabled, err := s.EnabledAlerts(t.Context())
	if err != nil || len(enabled) != 2 {
		t.Fatalf("the enabled alerts are %v, %v, and not two", enabled, err)
	}
	if err := s.Triggered(t.Context(), alice.ID, labdata.Start.Add(time.Hour)); err != nil {
		t.Fatalf("writing the firing: %v", err)
	}
	read, err := s.AlertByID(t.Context(), alice.ID)
	if err != nil {
		t.Fatalf("reading the alert: %v", err)
	}
	if !read.LastTriggeredAt.Valid || !read.LastTriggeredAt.Time.Equal(labdata.Start.Add(time.Hour)) {
		t.Errorf("the alert's firing is %+v", read.LastTriggeredAt)
	}
}

// TestAnAlertOfAnotherUserIsNotThere: a delete names the user, and another user's alert is not found by it.
func TestAnAlertOfAnotherUserIsNotThere(t *testing.T) {
	s := opened(t)
	alice, err := s.CreateAlert(t.Context(), oneAlert("u-alice", "BTC-USD"))
	if err != nil {
		t.Fatalf("writing an alert: %v", err)
	}
	if _, err := s.DeleteAlert(t.Context(), alice.ID, "u-bob"); !errors.Is(err, ErrNoAlert) {
		t.Fatalf("another user's delete answered %v, and not ErrNoAlert", err)
	}
	removed, err := s.DeleteAlert(t.Context(), alice.ID, "u-alice")
	if err != nil || removed.ID != alice.ID {
		t.Fatalf("the owner's delete answered %+v, %v", removed, err)
	}
	if _, err := s.AlertByID(t.Context(), alice.ID); !errors.Is(err, ErrNoAlert) {
		t.Errorf("the alert removed is still there: %v", err)
	}
}

// TestAlertsAreLoadedWholeWithTheirIdentifiers: what a load writes, with the identifiers it carries, is what is read;
// an alert written after a load takes the identifier it would have taken on the first.
func TestAlertsAreLoadedWholeWithTheirIdentifiers(t *testing.T) {
	s := opened(t)
	if _, err := s.CreateAlert(t.Context(), oneAlert("u-alice", "BTC-USD")); err != nil {
		t.Fatalf("writing an alert: %v", err)
	}
	loaded := []Alert{oneAlert("u-alice", "BTC-USD"), oneAlert("u-bob", "ETH-USD")}
	loaded[0].ID, loaded[1].ID = 4, 5
	if n, err := s.LoadAlerts(t.Context(), loaded); err != nil || n != 2 {
		t.Fatalf("loading two alerts: %d, %v", n, err)
	}
	next, err := s.CreateAlert(t.Context(), oneAlert("u-alice", "SOL-USD"))
	if err != nil || next.ID != 6 {
		t.Fatalf("the alert written after the load takes the identifier %d, %v", next.ID, err)
	}
	all, err := s.EnabledAlerts(t.Context())
	if err != nil || len(all) != 3 {
		t.Fatalf("the store holds %d alerts, %v, and not three", len(all), err)
	}
}

// TestDeliveriesAreRecordedAndPaged: a delivery is recorded and answered with its identifier, the newest first; the
// error and the answer, absent and present, are read as they were written; the table is emptied by a load.
func TestDeliveriesAreRecordedAndPaged(t *testing.T) {
	s := opened(t)
	first, err := s.RecordDelivery(t.Context(), Delivery{
		AlertID: 4, UserID: "u-alice", URL: "http://127.0.0.1:4010/webhook/alice", Status: "FAILED", Attempts: 1,
		LastError: sql.NullString{String: "the address did not answer", Valid: true}, CreatedAt: labdata.Start,
	})
	if err != nil {
		t.Fatalf("recording a delivery: %v", err)
	}
	if first.ID == 0 {
		t.Fatalf("the delivery was recorded without an identifier: %+v", first)
	}
	second, err := s.RecordDelivery(t.Context(), Delivery{
		AlertID: 5, UserID: "u-alice", URL: "http://127.0.0.1:4010/webhook/alice", Status: "DELIVERED", Attempts: 2,
		ResponseBody: sql.NullString{String: `{"taken":true}`, Valid: true},
		CreatedAt:    labdata.Start.Add(time.Minute),
		DeliveredAt:  sql.NullTime{Time: labdata.Start.Add(time.Minute), Valid: true},
	})
	if err != nil {
		t.Fatalf("recording a second delivery: %v", err)
	}
	hers, err := s.DeliveriesOfUser(t.Context(), "u-alice", 0, 0)
	if err != nil || len(hers) != 2 {
		t.Fatalf("alice's deliveries are %v, %v, and not two", hers, err)
	}
	if hers[0].ID != second.ID || hers[1].ID != first.ID {
		t.Errorf("the deliveries are not the newest first: %+v", hers)
	}
	if !hers[0].DeliveredAt.Valid || !hers[0].DeliveredAt.Time.Equal(labdata.Start.Add(time.Minute)) {
		t.Errorf("the delivery's taking is %+v", hers[0].DeliveredAt)
	}
	if err := s.LoadDeliveries(t.Context()); err != nil {
		t.Fatalf("emptying the deliveries: %v", err)
	}
	if hers, err = s.DeliveriesOfUser(t.Context(), "u-alice", 0, 0); err != nil || len(hers) != 0 {
		t.Errorf("after the load the deliveries are %v, %v", hers, err)
	}
}

// TestSettingsAreKeptByUserAndOverwrittenWhole: a user's settings are read by the user; a save overwrites them whole,
// webhook and secret included; a user no row holds is named by ErrNoSettings.
func TestSettingsAreKeptByUserAndOverwrittenWhole(t *testing.T) {
	s := opened(t)
	seed := []Settings{
		{UserID: "u-alice", WebhookURL: sql.NullString{String: "http://127.0.0.1:4010/webhook/alice", Valid: true},
			Email: true, SMS: true, Webhook: true, UpdatedAt: labdata.Start},
		{UserID: "u-bob", WebhookURL: sql.NullString{String: "http://127.0.0.1:4010/webhook/bob", Valid: true},
			Email: true, SMS: true, Webhook: true, UpdatedAt: labdata.Start},
	}
	if n, err := s.LoadSettings(t.Context(), seed); err != nil || n != 2 {
		t.Fatalf("loading two settings: %d, %v", n, err)
	}
	hers, err := s.SettingsOfUser(t.Context(), "u-alice")
	if err != nil {
		t.Fatalf("reading alice's settings: %v", err)
	}
	if hers.WebhookURL.String != "http://127.0.0.1:4010/webhook/alice" || !hers.Email || !hers.SMS || !hers.Webhook {
		t.Errorf("alice's settings are %+v", hers)
	}
	hers.Email = false
	hers.WebhookSecret = sql.NullString{String: "sealed-as-the-store-keeps-it", Valid: true}
	if _, err := s.SaveSettings(t.Context(), hers); err != nil {
		t.Fatalf("saving the settings: %v", err)
	}
	read, err := s.SettingsOfUser(t.Context(), "u-alice")
	if err != nil {
		t.Fatalf("reading alice's settings again: %v", err)
	}
	if read.Email || !read.SMS || read.WebhookSecret.String != "sealed-as-the-store-keeps-it" {
		t.Errorf("alice's settings after the save are %+v", read)
	}
	if _, err := s.SettingsOfUser(t.Context(), "u-nobody"); !errors.Is(err, ErrNoSettings) {
		t.Errorf("a user no row holds answered %v, and not ErrNoSettings", err)
	}
	if n, err := s.LoadSettings(t.Context(), seed[:1]); err != nil || n != 1 {
		t.Fatalf("loading one setting: %d, %v", n, err)
	}
	if _, err := s.SettingsOfUser(t.Context(), "u-bob"); !errors.Is(err, ErrNoSettings) {
		t.Errorf("after the load bob's settings answered %v, and not ErrNoSettings", err)
	}
}
