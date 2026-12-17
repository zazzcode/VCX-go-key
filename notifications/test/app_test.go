//go:build integration

package test

import (
	"net"
	"testing"

	"github.com/zazzcode/VCX-go/internal/labconfig"
	"github.com/zazzcode/VCX-go/internal/labdata"
	"github.com/zazzcode/VCX-go/internal/labtest"
	"google.golang.org/grpc/health/grpc_health_v1"

	commonv1 "github.com/zazzcode/VCX-go/proto/common/v1"
	notificationsv1 "github.com/zazzcode/VCX-go/proto/notifications/v1"
)

// TestHealthIsAnsweredOverMutualTLS: grpc.health.v1 answers SERVING to the launcher's certificate, as at a start, and
// Lab/Health to the gateway's with the run's token: the service and its store, both serving, each by its name.
func TestHealthIsAnsweredOverMutualTLS(t *testing.T) {
	h := start(t)
	probe, err := h.Launcher()
	if err != nil {
		t.Fatalf("Launcher: %v", err)
	}
	defer probe.Close()
	answer, err := grpc_health_v1.NewHealthClient(probe).Check(t.Context(), &grpc_health_v1.HealthCheckRequest{})
	if err != nil || answer.Status != grpc_health_v1.HealthCheckResponse_SERVING {
		t.Errorf("the launcher's probe is not answered SERVING: %v, %v", answer, err)
	}
	health, err := commonv1.NewLabClient(h.Gateway()).Health(h.AsGateway(t.Context()), &commonv1.HealthRequest{})
	if err != nil {
		t.Fatalf("the gateway's call to Lab/Health: %v", err)
	}
	want := []*commonv1.HealthEntry{
		{Name: "notifications", Status: commonv1.ServingStatus_SERVING_STATUS_SERVING},
		{Name: "sqlite", Status: commonv1.ServingStatus_SERVING_STATUS_SERVING},
	}
	if len(health.Entries) != len(want) {
		t.Fatalf("Lab/Health answers %v, and not one entry for the service and one for its store", health.Entries)
	}
	for i, entry := range health.Entries {
		if entry.GetName() != want[i].GetName() || entry.GetStatus() != want[i].GetStatus() {
			t.Errorf("Lab/Health's entry %d is %v, and not %v", i, entry, want[i])
		}
	}
	h.closed(t)
}

// TestTheListenerIsTheLoopbacks: the service listens on 127.0.0.1 and a port of its own, and no other address of this
// machine reaches that port.
func TestTheListenerIsTheLoopbacks(t *testing.T) {
	h := start(t)
	// The harness starts the service on a free port of its own; what the lab's measure reads is the host.
	host, port, err := net.SplitHostPort(h.Addr())
	if err != nil || host != labconfig.Loopback {
		t.Errorf("the service listens on %q, and not on the loopback, %s", h.Addr(), labconfig.Loopback)
	}
	if elsewhere := labtest.ReachedElsewhere(t, port); len(elsewhere) > 0 {
		t.Errorf("the service is reached on %q, and not on the loopback alone", elsewhere)
	}
	h.closed(t)
}

// TestListAnnouncementsAnswersTheSeededAnnouncement: with no page asked for, the fake data's one announcement, with
// the one moment every record carries and no sending.
func TestListAnnouncementsAnswersTheSeededAnnouncement(t *testing.T) {
	h := start(t)
	answer, err := notificationsv1.NewNotificationsClient(h.Gateway()).ListAnnouncements(t.Context(), &notificationsv1.ListAnnouncementsRequest{})
	if err != nil {
		t.Fatalf("ListAnnouncements: %v", err)
	}
	assertAnnouncements(t, answer, 1)
	h.closed(t)
}

// TestListAnnouncementsAnswersThePageAskedFor: a page is answered as asked: the announcement is in the first page,
// and a page that begins past it is empty.
func TestListAnnouncementsAnswersThePageAskedFor(t *testing.T) {
	h := start(t)
	client := notificationsv1.NewNotificationsClient(h.Gateway())
	for name, page := range map[string]*commonv1.Page{"one from the first": {Limit: 1}, "fifty from the first": {Limit: 50}, "the first of none": {Limit: 0}} {
		answer, err := client.ListAnnouncements(t.Context(), &notificationsv1.ListAnnouncementsRequest{Page: page})
		if err != nil {
			t.Fatalf("ListAnnouncements, %s: %v", name, err)
		}
		assertAnnouncements(t, answer, 1)
	}
	past, err := client.ListAnnouncements(t.Context(), &notificationsv1.ListAnnouncementsRequest{Page: &commonv1.Page{Limit: 10, Offset: 1}})
	if err != nil || len(past.GetAnnouncements()) != 0 {
		t.Errorf("a page that begins past the announcement answers %v, %v", past, err)
	}
	h.closed(t)
}

// TestResetAnswersAnEntitledCallerAndTheSeedIsServedAfter: the gateway's call with the run's token answers how many
// records the fake data holds, and the service serves the seed from then on.
func TestResetAnswersAnEntitledCallerAndTheSeedIsServedAfter(t *testing.T) {
	h := start(t)
	answer, err := commonv1.NewLabClient(h.Gateway()).Reset(h.AsGateway(t.Context()), &commonv1.ResetRequest{})
	if err != nil || answer.GetRecords() != 5 {
		t.Fatalf("Reset answers %v, %v, and not the five records of the fake data", answer, err)
	}
	listed, err := notificationsv1.NewNotificationsClient(h.Gateway()).ListAnnouncements(t.Context(), &notificationsv1.ListAnnouncementsRequest{})
	if err != nil {
		t.Fatalf("ListAnnouncements after the reset: %v", err)
	}
	assertAnnouncements(t, listed, 1)
	h.closed(t)
}

// TestUserAlertsAnswersTheUsersAlerts: called by the gateway with the run's token, UserAlerts answers the user's own
// alerts as the fake data seeds them.
func TestUserAlertsAnswersTheUsersAlerts(t *testing.T) {
	h := start(t)
	answer, err := notificationsv1.NewNotificationsClient(h.Gateway()).UserAlerts(h.AsGateway(t.Context()), &notificationsv1.UserAlertsRequest{UserId: "u-alice"})
	if err != nil {
		t.Fatalf("UserAlerts: %v", err)
	}
	if len(answer.GetAlerts()) != 1 {
		t.Fatalf("UserAlerts answered %d alerts, and the fake data seeds alice one: %v", len(answer.GetAlerts()), answer.GetAlerts())
	}
	alert := answer.GetAlerts()[0]
	if alert.GetId() != "1" || alert.GetSymbol() != "BTC-USD" || alert.GetDirection() != notificationsv1.AlertDirection_ALERT_DIRECTION_BELOW ||
		alert.GetThreshold().GetValue() != "60000.00" || !alert.GetEnabled() || alert.GetCreatedAt().AsTime() != labdata.Start {
		t.Errorf("alice's seeded alert is %v", alert)
	}
	bobs, err := notificationsv1.NewNotificationsClient(h.Gateway()).UserAlerts(h.AsGateway(t.Context()), &notificationsv1.UserAlertsRequest{UserId: "u-bob"})
	if err != nil || len(bobs.GetAlerts()) != 1 || bobs.GetAlerts()[0].GetSymbol() != "ETH-USD" {
		t.Errorf("bob's seeded alerts are %v, %v", bobs, err)
	}
	h.closed(t)
}

// assertAnnouncements fails unless the answer holds `count` announcements and each is the fake data's one: the first
// row, the administrator's welcome, the one moment, and no sending.
func assertAnnouncements(t *testing.T, answer *notificationsv1.ListAnnouncementsResponse, count int) {
	t.Helper()
	if len(answer.GetAnnouncements()) != count {
		t.Fatalf("the answer holds %d announcements, and not %d: %v", len(answer.GetAnnouncements()), count, answer.GetAnnouncements())
	}
	for _, announcement := range answer.GetAnnouncements() {
		if announcement.GetId() != "1" || announcement.GetTitle() != "Welcome to VCX" ||
			announcement.GetBody() != "This is a sample exchange. Every account and every coin on it is invented." ||
			announcement.GetAuthorId() != "u-admin" || announcement.GetSentAt() != nil ||
			!announcement.GetCreatedAt().IsValid() || announcement.GetCreatedAt().AsTime() != labdata.Start {
			t.Errorf("the announcement answered is %v, and not the seeded one", announcement)
		}
	}
}
