package api

import (
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/structpb"

	"github.com/zazzcode/VCX-go/accounts/internal/store"
	"github.com/zazzcode/VCX-go/internal/labdata"
	accountsv1 "github.com/zazzcode/VCX-go/proto/accounts/v1"
)

// TestARecordIsCarriedAsTheAPISUser: a record of the store becomes the API's user. Every field is in its place, the
// preferences are a JSON object, and the time is the one UTC gives.
func TestARecordIsCarriedAsTheAPISUser(t *testing.T) {
	record := &store.User{
		ID: "u-alice", Email: "alice@vcx.exchange", DisplayName: "Alice", Role: labdata.RoleUser,
		Preferences: bson.M{"theme": "dark", "language": "en", "currency": "USD", "marketingEmails": "false"},
		AvatarURL:   "https://cdn.vcx.exchange/avatars/u-alice.png",
		CreatedAt:   labdata.Start.In(time.FixedZone("three hours east", 3*60*60)),
		UpdatedAt:   labdata.Start,
	}
	got, err := userMessage(record)
	if err != nil {
		t.Fatalf("userMessage: %v", err)
	}
	if got.GetId() != record.ID || got.GetEmail() != record.Email || got.GetDisplayName() != record.DisplayName ||
		got.GetRole() != accountsv1.Role_ROLE_USER || got.GetAvatarUrl() != record.AvatarURL ||
		!got.GetCreatedAt().IsValid() || got.GetCreatedAt().AsTime() != labdata.Start {
		t.Errorf("the record is carried as %v", got)
	}
	preferences, err := structpb.NewStruct(map[string]any{"theme": "dark", "language": "en", "currency": "USD", "marketingEmails": "false"})
	if err != nil {
		t.Fatal(err)
	}
	if !proto.Equal(got.GetPreferences().GetValue(), structpb.NewStructValue(preferences)) {
		t.Errorf("the preferences are carried as %v, and not as the JSON object", got.GetPreferences().GetValue())
	}
}

// TestAUserWithNoPreferencesCarriesAnEmptyObject: a record with nothing set carries a JSON object with nothing in it,
// which the API's JSON has, and not a null.
func TestAUserWithNoPreferencesCarriesAnEmptyObject(t *testing.T) {
	got, err := userMessage(&store.User{ID: "u-bob", Role: labdata.RoleAdmin, CreatedAt: labdata.Start})
	if err != nil {
		t.Fatalf("userMessage: %v", err)
	}
	if object := got.GetPreferences().GetValue().GetStructValue(); object == nil || len(object.GetFields()) != 0 {
		t.Errorf("no preferences are carried as %v, and not as an empty object", got.GetPreferences().GetValue())
	}
	if got.GetRole() != accountsv1.Role_ROLE_ADMIN || got.GetAvatarUrl() != "" {
		t.Errorf("the record is carried as %v", got)
	}
}

// TestARoleIsCarriedAsTheAPINamesIt: the two roles of the lab are the API's two; any other is the one the API leaves
// unspecified.
func TestARoleIsCarriedAsTheAPINamesIt(t *testing.T) {
	for role, want := range map[labdata.Role]accountsv1.Role{
		labdata.RoleAdmin: accountsv1.Role_ROLE_ADMIN,
		labdata.RoleUser:  accountsv1.Role_ROLE_USER,
		"OWNER":           accountsv1.Role_ROLE_UNSPECIFIED,
		"":                accountsv1.Role_ROLE_UNSPECIFIED,
	} {
		if got := roleOf(role); got != want {
			t.Errorf("the role %q is carried as %s, and not as %s", role, got, want)
		}
	}
}
