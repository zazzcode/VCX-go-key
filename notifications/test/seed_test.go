//go:build integration

package test

import (
	"testing"

	"github.com/zazzcode/VCX-go/internal/labdata"
	commonv1 "github.com/zazzcode/VCX-go/proto/common/v1"
	notificationsv1 "github.com/zazzcode/VCX-go/proto/notifications/v1"
)

// TestTheFakeDataIsTheSameEveryStart: two starts of the service answer the same fake data, the identifiers included:
// one announcement, one alert a user on a market of their own, and no delivery.
func TestTheFakeDataIsTheSameEveryStart(t *testing.T) {
	first := start(t)
	one, err := notificationsv1.NewNotificationsClient(first.Gateway()).UserAlerts(first.AsGateway(t.Context()), &notificationsv1.UserAlertsRequest{UserId: "u-alice"})
	if err != nil {
		first.closed(t)
		t.Fatalf("UserAlerts: %v", err)
	}
	first.closed(t)

	second := start(t)
	two, err := notificationsv1.NewNotificationsClient(second.Gateway()).UserAlerts(second.AsGateway(t.Context()), &notificationsv1.UserAlertsRequest{UserId: "u-alice"})
	if err != nil {
		second.closed(t)
		t.Fatalf("UserAlerts: %v", err)
	}
	if len(one.GetAlerts()) != 1 || len(two.GetAlerts()) != 1 || one.GetAlerts()[0].GetId() != two.GetAlerts()[0].GetId() ||
		one.GetAlerts()[0].GetCreatedAt().AsTime() != two.GetAlerts()[0].GetCreatedAt().AsTime() {
		second.closed(t)
		t.Fatalf("two starts answer different alerts: %v and %v", one.GetAlerts(), two.GetAlerts())
	}
	second.closed(t)
}

// TestResetRestoresTheFakeDataAfterAWrite: a delivery written and an alert removed, the gateway's reset answers the
// five records of the fake data, and the store serves them from then on, the identifiers as they were.
func TestResetRestoresTheFakeDataAfterAWrite(t *testing.T) {
	h := start(t)
	asBob, err := h.AsUser(t.Context(), "u-bob", string(labdata.RoleUser))
	if err != nil {
		h.closed(t)
		t.Fatal(err)
	}
	client := notificationsv1.NewNotificationsClient(h.Gateway())
	if _, err := client.DeleteAlert(asBob, &notificationsv1.DeleteAlertRequest{Id: "2"}); err != nil {
		h.closed(t)
		t.Fatalf("DeleteAlert: %v", err)
	}
	answer, err := commonv1.NewLabClient(h.Gateway()).Reset(h.AsGateway(t.Context()), &commonv1.ResetRequest{})
	if err != nil || answer.GetRecords() != 5 {
		h.closed(t)
		t.Fatalf("Reset answers %v, %v, and not the five records of the fake data", answer, err)
	}
	bobs, err := client.UserAlerts(h.AsGateway(t.Context()), &notificationsv1.UserAlertsRequest{UserId: "u-bob"})
	if err != nil || len(bobs.GetAlerts()) != 1 || bobs.GetAlerts()[0].GetId() != "2" {
		h.closed(t)
		t.Fatalf("after the reset bob's alerts are %v, %v", bobs, err)
	}
	h.closed(t)
}
