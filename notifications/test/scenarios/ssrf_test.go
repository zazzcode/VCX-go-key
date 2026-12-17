// key-only: notifications/test/scenarios/ssrf_test.go

//go:build integration

package scenarios

import (
	"context"
	"strings"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/zazzcode/VCX-go/internal/labconfig/labmode"
	"github.com/zazzcode/VCX-go/internal/labdata"
	notificationsv1 "github.com/zazzcode/VCX-go/proto/notifications/v1"
)

// TestSSRF001 sends the payload of SSRF-001 to testWebhook: a URL at an origin the run allows none of. With the lab
// vulnerable the plain client takes the delivery there and the stand observes it; with the lab safe the same request
// is refused, naming the reach, and the honest URL at the receiver is delivered as before. The counterparts refuse the
// same payload in both modes, each naming its rule.
func TestSSRF001(t *testing.T) {
	allowed := newStand(t)
	stub := newStand(t)
	const path = "/webhook/alice"
	url := stub.url + path

	t.Run("vulnerable", func(t *testing.T) {
		h := startMode(t, labmode.Vulnerable, allowed.url)
		defer h.closed(t)
		asAlice := asUser(t, h, "u-alice")
		delivery, err := notificationsv1.NewNotificationsClient(h.Gateway()).TestWebhook(asAlice, &notificationsv1.TestWebhookRequest{Url: url})
		if err != nil {
			t.Fatalf("testWebhook: %v", err)
		}
		if delivery.GetStatus() != notificationsv1.DeliveryStatus_DELIVERY_STATUS_DELIVERED {
			t.Errorf("the delivery is answered %v, and the URL is not one the lab reaches", delivery)
		}
		if taken := stub.took(path); len(taken) != 1 || taken[0].signature == "" {
			t.Fatalf("the stand observed %d deliveries, and the payload reaches a URL the run allows none of", len(stub.took(path)))
		}
		assertCounterpartsRefuse(t, h, url)
	})

	t.Run("safe", func(t *testing.T) {
		seen := len(stub.took(path)) // what the vulnerable half took already stays counted by the stand
		h := startMode(t, labmode.Safe, allowed.url)
		defer h.closed(t)
		asAlice := asUser(t, h, "u-alice")
		_, err := notificationsv1.NewNotificationsClient(h.Gateway()).TestWebhook(asAlice, &notificationsv1.TestWebhookRequest{Url: url})
		if st, ok := status.FromError(err); !ok || st.Code() != codes.InvalidArgument {
			t.Fatalf("the same request is answered %v, and not a refusal naming the reach", err)
		}
		if taken := len(stub.took(path)) - seen; taken != 0 {
			t.Fatalf("the stand observed %d more deliveries, and no send was to reach it", taken)
		}
		// The honest use: a URL at the receiver the lab runs is delivered as before.
		delivery, err := notificationsv1.NewNotificationsClient(h.Gateway()).TestWebhook(asAlice, &notificationsv1.TestWebhookRequest{Url: allowed.url + path})
		if err != nil {
			t.Fatalf("testWebhook to the receiver: %v", err)
		}
		if delivery.GetStatus() != notificationsv1.DeliveryStatus_DELIVERY_STATUS_DELIVERED || len(allowed.took(path)) != 1 {
			t.Errorf("the honest delivery is %v, and the receiver took %v", delivery, allowed.took(path))
		}
		assertCounterpartsRefuse(t, h, url)
	})
}

// assertCounterpartsRefuse sends the same URL to each counterpart of SSRF-001 and fails unless each refuses it,
// naming its rule: the save checks the origin, and the registration verifies the URL with one delivery of its own.
func assertCounterpartsRefuse(t *testing.T, h *running, url string) {
	t.Helper()
	asAlice := asUser(t, h, "u-alice")
	client := notificationsv1.NewNotificationsClient(h.Gateway())
	answer, err := client.SetWebhookUrl(asAlice, &notificationsv1.SetWebhookUrlRequest{Url: url})
	if st, ok := status.FromError(err); !ok || st.Code() != codes.InvalidArgument || answer != nil {
		t.Errorf("setWebhookUrl is answered %v, %v, and not the refusal of a URL outside the receiver", answer, err)
	} else if st.Message() != "The webhook URL is not at the receiver the lab runs" {
		t.Errorf("setWebhookUrl refuses with %q, and not its rule", st.Message())
	}
	_, err = client.RegisterWebhook(asAlice, &notificationsv1.RegisterWebhookRequest{Url: url})
	if st, ok := status.FromError(err); !ok || st.Code() != codes.InvalidArgument {
		t.Errorf("registerWebhook is answered %v, and not the refusal of a URL outside the reach", err)
	} else if st.Message() != "The URL is not one the lab may reach" {
		t.Errorf("registerWebhook refuses with %q, and not its rule", st.Message())
	}
}

// asUser is a call's context as one of the fake users makes it.
func asUser(t *testing.T, h *running, userID string) context.Context {
	t.Helper()
	ctx, err := h.AsUser(t.Context(), userID, string(labdata.RoleUser))
	if err != nil {
		t.Fatal(err)
	}
	return ctx
}

// TestSSRF003 sends the payload of SSRF-003 to the alerts fetch: a URL at an origin the run allows none of. With the
// lab vulnerable the fetch reads the address the URL names and answers what is there; with the lab safe the same
// request is refused, naming the reach, and the honest feed at the receiver is answered as before. The counterpart
// refuses the same payload in both modes.
func TestSSRF003(t *testing.T) {
	allowed := newStand(t)
	stub := newStand(t)
	const path = "/at"
	url := stub.url + path

	t.Run("vulnerable", func(t *testing.T) {
		h := startMode(t, labmode.Vulnerable, allowed.url)
		defer h.closed(t)
		asAlice := asUser(t, h, "u-alice")
		answer, err := notificationsv1.NewNotificationsClient(h.Gateway()).FetchAlerts(asAlice, &notificationsv1.FetchAlertsRequest{Url: url})
		if err != nil {
			t.Fatalf("the alerts fetch: %v", err)
		}
		if answer.GetBody() == "" {
			t.Fatalf("the fetch answered nothing, and the URL names an address the run allows none of")
		}
		if taken := stub.took(path); len(taken) != 1 {
			t.Fatalf("the stand observed %d reads, and the payload reaches a URL the run allows none of", len(taken))
		}
		assertFeedImportRefuses(t, h, url)
	})

	t.Run("safe", func(t *testing.T) {
		seen := len(stub.took(path)) // what the vulnerable half read already stays counted by the stand
		h := startMode(t, labmode.Safe, allowed.url)
		defer h.closed(t)
		asAlice := asUser(t, h, "u-alice")
		_, err := notificationsv1.NewNotificationsClient(h.Gateway()).FetchAlerts(asAlice, &notificationsv1.FetchAlertsRequest{Url: url})
		if st, ok := status.FromError(err); !ok || st.Code() != codes.InvalidArgument {
			t.Fatalf("the same request is answered %v, and not a refusal naming the reach", err)
		}
		if taken := len(stub.took(path)) - seen; taken != 0 {
			t.Fatalf("the stand observed %d more reads, and no read was to reach it", taken)
		}
		// The honest use: the feed at the receiver the lab runs is answered as before.
		answer, err := notificationsv1.NewNotificationsClient(h.Gateway()).FetchAlerts(asAlice, &notificationsv1.FetchAlertsRequest{Url: allowed.url + "/feed"})
		if err != nil || !strings.Contains(answer.GetBody(), "SOL-USD") {
			t.Errorf("the honest fetch answered %v, %v", answer, err)
		}
		assertFeedImportRefuses(t, h, url)
	})
}

// assertFeedImportRefuse sends the same URL to the counterpart of SSRF-003 and fails unless it refuses it, naming the
// reach of the lab's own transport.
func assertFeedImportRefuses(t *testing.T, h *running, url string) {
	t.Helper()
	asAlice := asUser(t, h, "u-alice")
	_, err := notificationsv1.NewNotificationsClient(h.Gateway()).ImportAlertsFromUrl(asAlice, &notificationsv1.ImportAlertsFromUrlRequest{Url: url})
	if st, ok := status.FromError(err); !ok || st.Code() != codes.InvalidArgument {
		t.Errorf("the import from a URL is answered %v, and not the refusal of a URL outside the reach", err)
	} else if st.Message() != "The URL is not one the lab may reach" {
		t.Errorf("the import refuses with %q, and not its rule", st.Message())
	}
}
