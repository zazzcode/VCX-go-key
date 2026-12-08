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

// TestPutLoadsTheFakeDataIntoAnEmptyStore: Put answers with the one record the fake data holds, and the store holds it
// from then on.
func TestPutLoadsTheFakeDataIntoAnEmptyStore(t *testing.T) {
	s, err := store.Open(t.Context())
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	// The test's context has ended by the time a cleanup runs; the close takes one that has not.
	t.Cleanup(func() { _ = s.Close(context.Background()) })
	if records, err := Put(t.Context(), s); err != nil || records != 1 {
		t.Fatalf("Put answers %d, %v, and not the one record of the fake data", records, err)
	}
	if announcements, err := s.List(t.Context(), 0, 0); err != nil || len(announcements) != 1 || announcements[0].ID != 1 {
		t.Errorf("after Put the store answers %v, %v", announcements, err)
	}
}
