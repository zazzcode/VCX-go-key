package store

import (
	"context"
	"database/sql"
	"slices"
	"testing"
	"time"

	"github.com/zazzcode/VCX-go/internal/labdata"
)

// opened is a store in this process's memory, closed when the test ends.
func opened(t *testing.T) *Store {
	t.Helper()
	s, err := Open(t.Context())
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() {
		if err := s.Close(context.Background()); err != nil {
			t.Errorf("closing the store: %v", err)
		}
	})
	return s
}

// TestTheStoreIsOneConnectionToADatabaseInMemory: the store answers, it is reached through one connection that is
// never replaced, and it holds nothing before anything is loaded.
func TestTheStoreIsOneConnectionToADatabaseInMemory(t *testing.T) {
	s := opened(t)
	if err := s.Ping(t.Context()); err != nil {
		t.Errorf("the store does not answer: %v", err)
	}
	if stats := s.db.Stats(); stats.MaxOpenConnections != 1 {
		t.Errorf("the store is reached through at most %d connections, and a second would be a database of its own", stats.MaxOpenConnections)
	}
	if announcements, err := s.List(t.Context(), 0, 0); err != nil || len(announcements) != 0 {
		t.Errorf("before anything is loaded the store answers %v, %v", announcements, err)
	}
}

// TestTheStoreHoldsWhatIsLoadedAndListsAPageOfIt: what is loaded, with the identifiers it carries, is what is read, the
// moments as they were written; and a page is the page asked for.
func TestTheStoreHoldsWhatIsLoadedAndListsAPageOfIt(t *testing.T) {
	s := opened(t)
	loaded := []Announcement{
		{ID: 1, Title: "First", Body: "One", AuthorID: "u-admin", CreatedAt: labdata.Start},
		{ID: 2, Title: "Second", Body: "Two", AuthorID: "u-admin", CreatedAt: labdata.Start.Add(time.Hour),
			SentAt: sql.NullTime{Time: labdata.Start.Add(2 * time.Hour).In(time.FixedZone("west", -7*60*60)), Valid: true}},
		{ID: 3, Title: "Third", Body: "Three", AuthorID: "u-admin", CreatedAt: labdata.Start},
	}
	if n, err := s.LoadAnnouncements(t.Context(), loaded); err != nil || n != 3 {
		t.Fatalf("loading three announcements: %d, %v", n, err)
	}
	all, err := s.List(t.Context(), 0, 0)
	if err != nil || len(all) != 3 {
		t.Fatalf("the store answers %d announcements, %v, and not three", len(all), err)
	}
	for i, announcement := range all {
		want := loaded[i]
		if announcement.ID != want.ID || announcement.Title != want.Title || announcement.Body != want.Body ||
			announcement.AuthorID != want.AuthorID || !announcement.CreatedAt.Equal(want.CreatedAt) ||
			announcement.SentAt.Valid != want.SentAt.Valid {
			t.Errorf("announcement %d is %+v, and not what was loaded", i, announcement)
		}
	}
	if all[1].SentAt.Time != labdata.Start.Add(2*time.Hour) || all[1].CreatedAt.Location() != time.UTC ||
		all[1].SentAt.Time.Location() != time.UTC {
		t.Errorf("the moments are read as %s and %s, and not as the one written, in UTC", all[1].SentAt.Time, all[1].CreatedAt)
	}
	for _, page := range []struct {
		name          string
		limit, offset int32
		want          []int64
	}{
		{name: "two from the first", limit: 2, want: []int64{1, 2}},
		{name: "one from the second", limit: 1, offset: 1, want: []int64{2}},
		{name: "ten from the third", limit: 10, offset: 2, want: []int64{3}},
		{name: "one from past the end", limit: 1, offset: 3},
	} {
		announcements, err := s.List(t.Context(), page.limit, page.offset)
		if err != nil {
			t.Fatalf("%s: %v", page.name, err)
		}
		var ids []int64
		for _, announcement := range announcements {
			ids = append(ids, announcement.ID)
		}
		if !slices.Equal(ids, page.want) {
			t.Errorf("%s answers %v, and not %v", page.name, ids, page.want)
		}
	}
	if n, err := s.LoadAnnouncements(t.Context(), loaded[:1]); err != nil || n != 1 {
		t.Fatalf("loading one announcement over three: %d, %v", n, err)
	}
	if announcements, err := s.List(t.Context(), 0, 0); err != nil || len(announcements) != 1 || announcements[0].ID != 1 {
		t.Errorf("after one announcement is loaded over three the store answers %+v, %v", announcements, err)
	}
}

// TestALoadBringsTheCounterOfIdentifiersBack: SQLite counts a generated identifier past the rows that were deleted.
// After a load, a row written without an identifier takes the one it would have taken on the first run.
func TestALoadBringsTheCounterOfIdentifiersBack(t *testing.T) {
	s := opened(t)
	loaded := []Announcement{{ID: 1, Title: "Welcome", AuthorID: "u-admin", CreatedAt: labdata.Start}}
	write := func() int64 {
		t.Helper()
		result, err := s.db.ExecContext(t.Context(),
			"INSERT INTO announcements (title, body, authorId, createdAt) VALUES ('Written', '', 'u-admin', ?)", moment(labdata.Start))
		if err != nil {
			t.Fatalf("writing an announcement: %v", err)
		}
		id, err := result.LastInsertId()
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	if _, err := s.LoadAnnouncements(t.Context(), loaded); err != nil {
		t.Fatal(err)
	}
	if id := write(); id != 2 {
		t.Fatalf("the first announcement written after a load takes the identifier %d, and not 2", id)
	}
	if _, err := s.LoadAnnouncements(t.Context(), loaded); err != nil {
		t.Fatal(err)
	}
	if id := write(); id != 2 {
		t.Errorf("after another load the announcement written takes the identifier %d, and not 2 again", id)
	}
}
