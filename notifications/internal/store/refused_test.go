// key-only: notifications/internal/store/refused_test.go

package store

import "testing"

// TestAMomentThatIsNotOneIsNotRead: a row whose moment is not written as the store writes one is not read as a moment.
// The error names the fault, never a time read from it.
func TestAMomentThatIsNotOneIsNotRead(t *testing.T) {
	s := opened(t)
	if _, err := s.db.ExecContext(t.Context(),
		"INSERT INTO announcements (id, title, body, authorId, createdAt) VALUES (1, 'Written', '', 'u-admin', 'yesterday')"); err != nil {
		t.Fatal(err)
	}
	if announcements, err := s.List(t.Context(), 0, 0); err == nil || len(announcements) != 0 {
		t.Errorf("a row with a moment that is not one is answered %v, %v", announcements, err)
	}
}
