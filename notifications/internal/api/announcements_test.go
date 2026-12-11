package api

import (
	"database/sql"
	"testing"
	"time"

	"github.com/zazzcode/VCX-go/internal/labdata"
	"github.com/zazzcode/VCX-go/notifications/internal/store"
)

// TestARowIsCarriedAsTheAPISAnnouncement: a row of the announcements table becomes the API's announcement: the
// identifier as a string, the text as it is, and each moment in UTC, the sending absent until there is one.
func TestARowIsCarriedAsTheAPISAnnouncement(t *testing.T) {
	row := store.Announcement{
		ID: 1, Title: "Welcome to VCX", Body: "A body", AuthorID: "u-admin",
		CreatedAt: labdata.Start.In(time.FixedZone("three hours east", 3*60*60)),
		SentAt:    sql.NullTime{Time: labdata.Start.Add(time.Hour).In(time.FixedZone("west", -7*60*60)), Valid: true},
	}
	got := announcementMessage(row)
	if got.GetId() != "1" || got.GetTitle() != row.Title || got.GetBody() != row.Body || got.GetAuthorId() != row.AuthorID ||
		!got.GetCreatedAt().IsValid() || got.GetCreatedAt().AsTime() != labdata.Start ||
		!got.GetSentAt().IsValid() || got.GetSentAt().AsTime() != labdata.Start.Add(time.Hour) {
		t.Errorf("the row is carried as %v", got)
	}
	unsent := announcementMessage(store.Announcement{ID: 42, Title: "Draft", AuthorID: "u-admin", CreatedAt: labdata.Start})
	if unsent.GetId() != "42" || unsent.GetSentAt() != nil {
		t.Errorf("an announcement not sent is carried as %v", unsent)
	}
}
