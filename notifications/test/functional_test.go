//go:build integration

package test

import (
	"testing"

	"github.com/zazzcode/VCX-go/internal/labdata"
	notificationsv1 "github.com/zazzcode/VCX-go/proto/notifications/v1"
)

// TestPreviewWebhookDeliversTheSampleToAWebhook: a URL the caller names at the receiver the lab runs takes one
// delivery of the sample alert, signed, and the attempt is answered as a delivery that was taken.
func TestPreviewWebhookDeliversTheSampleToAWebhook(t *testing.T) {
	at := newReceiver(t)
	h := startAt(t, at.url)
	defer h.closed(t)
	asAlice, err := h.AsUser(t.Context(), "u-alice", string(labdata.RoleUser))
	if err != nil {
		t.Fatal(err)
	}
	delivery, err := notificationsv1.NewNotificationsClient(h.Gateway()).PreviewWebhook(asAlice, &notificationsv1.PreviewWebhookRequest{Url: at.url + "/webhook/alice"})
	if err != nil {
		t.Fatalf("PreviewWebhook: %v", err)
	}
	if delivery.GetStatus() != notificationsv1.DeliveryStatus_DELIVERY_STATUS_DELIVERED || delivery.GetAttempts() != 1 ||
		delivery.GetUrl() != at.url+"/webhook/alice" || delivery.GetDeliveredAt() == nil {
		t.Errorf("the delivery answered is %v", delivery)
	}
	if taken := at.took("/webhook/alice"); len(taken) != 1 || taken[0].signature == "" {
		t.Errorf("the receiver took %v", taken)
	}
}

// TestTestWebhookDeliversTheSampleToAWebhook: a URL the caller names at the receiver the lab runs takes one delivery
// of the sample alert, signed, and the attempt is answered as a delivery that was taken.
func TestTestWebhookDeliversTheSampleToAWebhook(t *testing.T) {
	at := newReceiver(t)
	h := startAt(t, at.url)
	defer h.closed(t)
	asAlice, err := h.AsUser(t.Context(), "u-alice", string(labdata.RoleUser))
	if err != nil {
		t.Fatal(err)
	}
	delivery, err := notificationsv1.NewNotificationsClient(h.Gateway()).TestWebhook(asAlice, &notificationsv1.TestWebhookRequest{Url: at.url + "/webhook/alice"})
	if err != nil {
		t.Fatalf("TestWebhook: %v", err)
	}
	if delivery.GetStatus() != notificationsv1.DeliveryStatus_DELIVERY_STATUS_DELIVERED || delivery.GetAttempts() != 1 {
		t.Errorf("the delivery answered is %v", delivery)
	}
	if taken := at.took("/webhook/alice"); len(taken) != 1 || taken[0].signature == "" {
		t.Errorf("the receiver took %v", taken)
	}
}

// TestSetWebhookUrlKeepsTheReceiversURL: a webhook URL at the receiver the lab runs is kept, and the settings answered
// carry it.
func TestSetWebhookUrlKeepsTheReceiversURL(t *testing.T) {
	at := newReceiver(t)
	h := startAt(t, at.url)
	defer h.closed(t)
	asBob, err := h.AsUser(t.Context(), "u-bob", string(labdata.RoleUser))
	if err != nil {
		t.Fatal(err)
	}
	answer, err := notificationsv1.NewNotificationsClient(h.Gateway()).SetWebhookUrl(asBob, &notificationsv1.SetWebhookUrlRequest{Url: at.url + "/webhook/bob"})
	if err != nil {
		t.Fatalf("SetWebhookUrl: %v", err)
	}
	if answer.GetUserId() != "u-bob" || answer.GetWebhookUrl() != at.url+"/webhook/bob" || !answer.GetEmail() || !answer.GetSms() || !answer.GetWebhook() {
		t.Errorf("the settings answered are %v", answer)
	}
}

// TestRegisterWebhookKeepsAVerifiedURL: registering a URL at the receiver the lab runs verifies it with one delivery
// of the sample and keeps it.
func TestRegisterWebhookKeepsAVerifiedURL(t *testing.T) {
	at := newReceiver(t)
	h := startAt(t, at.url)
	defer h.closed(t)
	asBob, err := h.AsUser(t.Context(), "u-bob", string(labdata.RoleUser))
	if err != nil {
		t.Fatal(err)
	}
	answer, err := notificationsv1.NewNotificationsClient(h.Gateway()).RegisterWebhook(asBob, &notificationsv1.RegisterWebhookRequest{Url: at.url + "/webhook/bob"})
	if err != nil {
		t.Fatalf("RegisterWebhook: %v", err)
	}
	if answer.GetWebhookUrl() != at.url+"/webhook/bob" {
		t.Errorf("the settings answered are %v", answer)
	}
	if taken := at.took("/webhook/bob"); len(taken) != 1 {
		t.Errorf("the receiver took %v", taken)
	}
}

// TestImportAlertsWritesTheFeedsAlerts: the content of a feed, given as it is, is written as the caller's own alerts.
func TestImportAlertsWritesTheFeedsAlerts(t *testing.T) {
	h := start(t)
	defer h.closed(t)
	asAlice, err := h.AsUser(t.Context(), "u-alice", string(labdata.RoleUser))
	if err != nil {
		t.Fatal(err)
	}
	answer, err := notificationsv1.NewNotificationsClient(h.Gateway()).ImportAlerts(asAlice, &notificationsv1.ImportAlertsRequest{
		Content: []byte(`[{"symbol":"SOL-USD","direction":"ABOVE","threshold":"200.00"}]`),
	})
	if err != nil {
		t.Fatalf("ImportAlerts: %v", err)
	}
	if len(answer.GetAlerts()) != 1 || answer.GetAlerts()[0].GetSymbol() != "SOL-USD" ||
		answer.GetAlerts()[0].GetDirection() != notificationsv1.AlertDirection_ALERT_DIRECTION_ABOVE ||
		answer.GetAlerts()[0].GetThreshold().GetValue() != "200.00" || !answer.GetAlerts()[0].GetEnabled() {
		t.Errorf("the import answered %v", answer)
	}
}

// TestImportAlertsFromUrlWritesTheFeedsAlerts: the feed at a URL the lab may reach is read and written as the caller's
// own alerts.
func TestImportAlertsFromUrlWritesTheFeedsAlerts(t *testing.T) {
	at := newReceiver(t)
	h := startAt(t, at.url)
	defer h.closed(t)
	asAlice, err := h.AsUser(t.Context(), "u-alice", string(labdata.RoleUser))
	if err != nil {
		t.Fatal(err)
	}
	answer, err := notificationsv1.NewNotificationsClient(h.Gateway()).ImportAlertsFromUrl(asAlice, &notificationsv1.ImportAlertsFromUrlRequest{Url: at.url + "/feed"})
	if err != nil {
		t.Fatalf("ImportAlertsFromUrl: %v", err)
	}
	if len(answer.GetAlerts()) != 1 || answer.GetAlerts()[0].GetSymbol() != "SOL-USD" {
		t.Errorf("the import answered %v", answer)
	}
}

// TestFetchAlertsAnswersWhatIsAtTheFeed: what is at a URL the lab may reach is answered as it came.
func TestFetchAlertsAnswersWhatIsAtTheFeed(t *testing.T) {
	at := newReceiver(t)
	h := startAt(t, at.url)
	defer h.closed(t)
	asAlice, err := h.AsUser(t.Context(), "u-alice", string(labdata.RoleUser))
	if err != nil {
		t.Fatal(err)
	}
	answer, err := notificationsv1.NewNotificationsClient(h.Gateway()).FetchAlerts(asAlice, &notificationsv1.FetchAlertsRequest{Url: at.url + "/feed"})
	if err != nil {
		t.Fatalf("FetchAlerts: %v", err)
	}
	if answer.GetBody() != `[{"symbol":"SOL-USD","direction":"ABOVE","threshold":"200.00"}]` {
		t.Errorf("the fetch answered %q", answer.GetBody())
	}
}
