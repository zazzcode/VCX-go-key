//go:build integration

package test

import (
	"net"
	"testing"

	"github.com/zazzcode/VCX-go/accounts/internal/store"
	"github.com/zazzcode/VCX-go/internal/labconfig"
	"github.com/zazzcode/VCX-go/internal/labdata"
	"github.com/zazzcode/VCX-go/internal/labnet"
	"github.com/zazzcode/VCX-go/internal/labtest"
	"go.mongodb.org/mongo-driver/v2/bson"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/status"

	accountsv1 "github.com/zazzcode/VCX-go/proto/accounts/v1"
	commonv1 "github.com/zazzcode/VCX-go/proto/common/v1"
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
		{Name: "accounts", Status: commonv1.ServingStatus_SERVING_STATUS_SERVING},
		{Name: "mongodb", Status: commonv1.ServingStatus_SERVING_STATUS_SERVING},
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

// TestCurrentUserAnswersTheSeededUser: for each of the six fake users a token names the caller, and the service answers
// that user's seeded record.
func TestCurrentUserAnswersTheSeededUser(t *testing.T) {
	h := start(t)
	client := accountsv1.NewAccountsClient(h.Gateway())
	for _, want := range labdata.Users() {
		ctx, err := h.AsUser(t.Context(), want.ID, string(want.Role))
		if err != nil {
			t.Fatalf("AsUser %s: %v", want.ID, err)
		}
		got, err := client.CurrentUser(ctx, &accountsv1.CurrentUserRequest{})
		if err != nil {
			t.Fatalf("CurrentUser as %s: %v", want.ID, err)
		}
		assertSeeded(t, got, want)
	}
	h.closed(t)
}

// TestGetUserAnswersTheSeededUser: an administrator's call for a user answers that user's seeded record. For an
// identifier no user has, the call's honest answer is NotFound, with the lab's detail.
func TestGetUserAnswersTheSeededUser(t *testing.T) {
	h := start(t)
	client := accountsv1.NewAccountsClient(h.Gateway())
	admin, err := h.AsUser(t.Context(), "u-admin", string(labdata.RoleAdmin))
	if err != nil {
		t.Fatalf("AsUser: %v", err)
	}
	want, _ := labdata.ByID("u-bob")
	got, err := client.GetUser(admin, &accountsv1.GetUserRequest{Id: want.ID})
	if err != nil {
		t.Fatalf("GetUser as the administrator for %s: %v", want.ID, err)
	}
	assertSeeded(t, got, want)

	_, err = client.GetUser(admin, &accountsv1.GetUserRequest{Id: "u-nobody"})
	st, ok := status.FromError(err)
	d := detailOf(err)
	if !ok || st.Code() != codes.NotFound || st.Message() != "There is no user u-nobody" || d == nil ||
		d.GetStatusCode() != 404 || d.GetCode() != "NOT_FOUND" {
		t.Errorf("GetUser for a user that is not there answers %v (detail %v), and not NotFound, 404, NOT_FOUND", err, d)
	}
	h.closed(t)
}

// TestResetAnswersAnEntitledCallerAndTheSeedIsServedAfter: the test writes other users into the store, as a run's use
// changes it, and the service serves what it holds. The gateway's call with the run's token answers how many records
// the fake data holds, and from then on the service serves the seed.
func TestResetAnswersAnEntitledCallerAndTheSeedIsServedAfter(t *testing.T) {
	h := start(t)
	origins, err := labnet.OriginsOf(h.Engine())
	if err != nil {
		t.Fatal(err)
	}
	other, err := store.Open(t.Context(), h.Engine(), labnet.NewRecorder().Dialer(origins...))
	if err != nil {
		t.Fatalf("the test's own connection to the engine: %v", err)
	}
	defer other.Close(t.Context())
	changed := []store.User{
		{ID: "u-alice", Email: "alice@vcx.exchange", DisplayName: "Renamed", Role: labdata.RoleUser, Preferences: bson.M{"theme": "light"}},
		{ID: "u-new", Email: "new@vcx.exchange", DisplayName: "New", Role: labdata.RoleUser, Preferences: bson.M{}},
	}
	if n, err := other.LoadUsers(t.Context(), changed); err != nil || n != len(changed) {
		t.Fatalf("writing other users into the store: %d, %v", n, err)
	}
	client := accountsv1.NewAccountsClient(h.Gateway())
	alice, err := h.AsUser(t.Context(), "u-alice", string(labdata.RoleUser))
	if err != nil {
		t.Fatalf("AsUser: %v", err)
	}
	if got, err := client.CurrentUser(alice, &accountsv1.CurrentUserRequest{}); err != nil || got.GetDisplayName() != "Renamed" {
		t.Fatalf("before the reset the service does not serve what it holds: %v, %v", got, err)
	}
	admin, err := h.AsUser(t.Context(), "u-admin", string(labdata.RoleAdmin))
	if err != nil {
		t.Fatalf("AsUser: %v", err)
	}
	if _, err := client.GetUser(admin, &accountsv1.GetUserRequest{Id: "u-bob"}); status.Code(err) != codes.NotFound {
		t.Fatalf("before the reset bob is answered %v, and he is not in the store", err)
	}

	answer, err := commonv1.NewLabClient(h.Gateway()).Reset(h.AsGateway(t.Context()), &commonv1.ResetRequest{})
	if err != nil || answer.GetRecords() != uint32(len(labdata.Users())) {
		t.Fatalf("Reset answers %v, %v, and not the %d records of the fake data", answer, err, len(labdata.Users()))
	}
	got, err := client.CurrentUser(alice, &accountsv1.CurrentUserRequest{})
	if err != nil {
		t.Fatalf("CurrentUser after the reset: %v", err)
	}
	want, _ := labdata.ByID("u-alice")
	assertSeeded(t, got, want)
	if bob, err := client.GetUser(admin, &accountsv1.GetUserRequest{Id: "u-bob"}); err != nil {
		t.Errorf("after the reset bob is answered %v", err)
	} else {
		want, _ = labdata.ByID("u-bob")
		assertSeeded(t, bob, want)
	}
	if _, err := client.GetUser(admin, &accountsv1.GetUserRequest{Id: "u-new"}); status.Code(err) != codes.NotFound {
		t.Errorf("after the reset the user the test wrote is answered %v", err)
	}
	h.closed(t)
}

// assertSeeded fails unless the user is the fake user's seeded record: identifier, email, display name, role, the four
// preferences, no avatar, and the one moment every record carries.
func assertSeeded(t *testing.T, got *accountsv1.User, want labdata.User) {
	t.Helper()
	if got.GetId() != want.ID || got.GetEmail() != want.Email || got.GetDisplayName() != want.DisplayName ||
		got.GetRole().String() != "ROLE_"+string(want.Role) || got.GetAvatarUrl() != "" ||
		got.GetCreatedAt().AsTime().UTC() != labdata.Start.UTC() {
		t.Errorf("the user answered is %v, and not the seeded %s", got, want.ID)
	}
	preferences := got.GetPreferences().GetValue().GetStructValue().AsMap()
	if len(preferences) != 4 || preferences["theme"] != "dark" || preferences["language"] != "en" ||
		preferences["currency"] != "USD" || preferences["marketingEmails"] != "false" {
		t.Errorf("the preferences answered are %v, and not the four seeded ones", preferences)
	}
}

// detailOf is the lab's ErrorDetail a status carries, or nil when it carries none.
func detailOf(err error) *commonv1.ErrorDetail {
	st, ok := status.FromError(err)
	if !ok {
		return nil
	}
	var found *commonv1.ErrorDetail
	for _, one := range st.Details() {
		if d, ok := one.(*commonv1.ErrorDetail); ok {
			found = d
		}
	}
	return found
}
