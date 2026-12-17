package seed

import (
	"context"
	"testing"

	"github.com/zazzcode/VCX-go/internal/labdata"
	"github.com/zazzcode/VCX-go/notifications/internal/store"
)

// TestTheFakeDataIsTheFirstLabsAnnouncement: the fake data is one announcement, the first lab's welcome, the first
// row, by the administrator, stamped with the one moment every record carries, and not sent.
func TestTheFakeDataIsTheFirstLabsAnnouncement(t *testing.T) {
	loaded := announcements()
	if len(loaded) != 1 {
		t.Fatalf("the fake data holds %d announcements, and the first lab's one", len(loaded))
	}
	announcement := loaded[0]
	if announcement.ID != 1 || announcement.Title != "Welcome to VCX" ||
		announcement.Body != "This is a sample exchange. Every account and every coin on it is invented." ||
		announcement.AuthorID != "u-admin" || announcement.CreatedAt != labdata.Start || announcement.SentAt.Valid {
		t.Errorf("the announcement of the fake data is %+v", announcement)
	}
	if user, ok := labdata.ByID(announcement.AuthorID); !ok || user.Role != labdata.RoleAdmin {
		t.Errorf("the announcement's author %q is not the fake administrator", announcement.AuthorID)
	}
}

// TestPutLoadsTheFakeDataIntoAnEmptyStore: Put answers with the five records the fake data holds, and the store holds
// them from then on: two alerts, two settings and one announcement, the webhook URLs naming the receiver given.
func TestPutLoadsTheFakeDataIntoAnEmptyStore(t *testing.T) {
	s, err := store.Open(t.Context())
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	// The test's context has ended by the time a cleanup runs; the close takes one that has not.
	t.Cleanup(func() { _ = s.Close(context.Background()) })
	if records, err := Put(t.Context(), s, "http://127.0.0.1:4011"); err != nil || records != 5 {
		t.Fatalf("Put answers %d, %v, and not the five records of the fake data", records, err)
	}
	if announcements, err := s.List(t.Context(), 0, 0); err != nil || len(announcements) != 1 || announcements[0].ID != 1 {
		t.Errorf("after Put the store answers %v, %v", announcements, err)
	}
	alice, err := s.AlertsOfUser(t.Context(), "u-alice", 0, 0)
	if err != nil || len(alice) != 1 || alice[0].Symbol != "BTC-USD" || !alice[0].Enabled {
		t.Errorf("after Put alice's alerts are %v, %v", alice, err)
	}
	settings, err := s.SettingsOfUser(t.Context(), "u-bob")
	if err != nil || settings.WebhookURL.String != "http://127.0.0.1:4011/webhook/u-bob" || !settings.Email || !settings.SMS || !settings.Webhook {
		t.Errorf("after Put bob's settings are %+v, %v", settings, err)
	}
	if deliveries, err := s.DeliveriesOfUser(t.Context(), "u-bob", 0, 0); err != nil || len(deliveries) != 0 {
		t.Errorf("after Put the deliveries are %v, %v", deliveries, err)
	}
	if records, err := Put(t.Context(), s, ""); err != nil || records != 5 {
		t.Fatalf("Put without a receiver answers %d, %v", records, err)
	}
	if settings, err = s.SettingsOfUser(t.Context(), "u-alice"); err != nil || settings.WebhookURL.String != Receiver+"/webhook/u-alice" {
		t.Errorf("after Put without a receiver alice's settings are %+v, %v", settings, err)
	}
}
