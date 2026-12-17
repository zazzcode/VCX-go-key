//go:build integration

// Package store's tests: the collections against the engine itself, started alone for these tests by the launcher.
package store

import (
	"context"
	"testing"
	"time"

	"github.com/zazzcode/VCX-go/internal/labdata"
	"github.com/zazzcode/VCX-go/internal/labnet"
	"github.com/zazzcode/VCX-go/internal/launcher"
	"go.mongodb.org/mongo-driver/v2/bson"
)

// open opens the store on an engine of its own, started by the launcher and stopped by the test's end. What it answers
// is the store and where the engine listens.
func open(t *testing.T) (*Store, string) {
	t.Helper()
	run, err := launcher.Begin(t.Context(), launcher.Options{})
	if err != nil {
		t.Fatalf("the launcher's run: %v", err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if err := run.Stop(ctx); err != nil {
			t.Errorf("stopping the engine's run: %v", err)
		}
	})
	engines, err := run.Engines(t.Context(), launcher.MongoDB)
	if err != nil {
		t.Fatalf("starting the engine: %v", err)
	}
	address := engines[0].Addr
	origins, err := labnet.OriginsOf(address)
	if err != nil {
		t.Fatal(err)
	}
	s, err := Open(t.Context(), address, labnet.NewRecorder().Dialer(origins...))
	if err != nil {
		t.Fatalf("opening the store: %v", err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if err := s.Close(ctx); err != nil {
			t.Errorf("closing the store: %v", err)
		}
	})
	return s, address
}

// user is a record of the fake data's shape, for a test that writes its own.
func user(id, email string, role labdata.Role) User {
	return User{ID: id, Email: email, DisplayName: id, Role: role, Preferences: bson.M{}, NotificationSettings: bson.M{},
		CreatedAt: labdata.Start, UpdatedAt: labdata.Start}
}

// TestTheUsersCollection: a user is written and read by identifier and by email; a second user of one email is refused;
// the typed writes a handler makes reach the record they name and no other.
func TestTheUsersCollection(t *testing.T) {
	s, _ := open(t)
	if _, err := s.LoadUsers(t.Context(), []User{user("u-alice", "alice@vcx.exchange", labdata.RoleUser),
		user("u-bob", "bob@vcx.exchange", labdata.RoleUser)}); err != nil {
		t.Fatalf("loading the users: %v", err)
	}
	for name, read := range map[string]func() (*User, error){
		"by identifier": func() (*User, error) { return s.User(t.Context(), "u-alice") },
		"by email":      func() (*User, error) { return s.UserByEmail(t.Context(), "alice@vcx.exchange") },
	} {
		record, err := read()
		if err != nil || record.ID != "u-alice" {
			t.Errorf("reading the user %s answers %v, %v", name, record, err)
		}
	}
	if _, err := s.User(t.Context(), "u-nobody"); err != ErrNoUser {
		t.Errorf("a user who is not there answers %v, and not ErrNoUser", err)
	}
	if _, err := s.CreateUser(t.Context(), "alice@vcx.exchange", "hash", "Another", labdata.RoleUser); err != ErrEmailTaken {
		t.Errorf("a second user of one email answers %v, and not ErrEmailTaken", err)
	}
	made, err := s.CreateUser(t.Context(), "new@vcx.exchange", "hash", "New", labdata.RoleUser)
	if err != nil || made.ID == "" || made.Role != labdata.RoleUser {
		t.Fatalf("writing a user answers %v, %v", made, err)
	}
	record, err := s.ReplaceProfile(t.Context(), "u-bob", "Robert", "https://vcx.exchange/bob.png")
	if err != nil || record.DisplayName != "Robert" || record.AvatarURL != "https://vcx.exchange/bob.png" {
		t.Errorf("replacing the profile answers %v, %v", record, err)
	}
	record, err = s.SetPreference(t.Context(), "u-bob", "theme", "light")
	if err != nil || record.Preferences["theme"] != "light" {
		t.Errorf("setting one preference answers %v, %v", record, err)
	}
	if _, err := s.SetPreferences(t.Context(), "u-bob", bson.M{"a": bson.M{"b": "x"}}); err != nil {
		t.Fatalf("writing the preferences: %v", err)
	}
	record, err = s.SetPreferenceByPath(t.Context(), "u-bob", []string{"a", "b"}, "42")
	if err != nil {
		t.Fatalf("setting one preference by a path: %v", err)
	}
	nested, _ := asDocument(record.Preferences["a"])
	if nested["b"] != "42" {
		t.Errorf("setting one preference by a path answers %v", record.Preferences)
	}
	if _, err := s.SetPreferenceByPath(t.Context(), "u-bob", []string{"a", "b", "deeper"}, "42"); err == nil {
		t.Errorf("a path that walks into a value that is not a document is taken, and it is not to be")
	}
	if _, err := s.SetPreferenceByPath(t.Context(), "u-bob", []string{"$set"}, "ADMIN"); err == nil {
		t.Errorf("a path segment of the engine's own grammar is taken, and it is not to be")
	}
	if err := s.SetPassword(t.Context(), "u-bob", "another"); err != nil {
		t.Errorf("setting the password: %v", err)
	}
	if record, err = s.User(t.Context(), "u-bob"); err != nil || record.PasswordHash != "another" {
		t.Errorf("the password write did not reach the record: %v, %v", record, err)
	}
	if _, err := s.ReplaceProfile(t.Context(), "u-nobody", "X", ""); err != ErrNoUser {
		t.Errorf("writing a user who is not there answers %v, and not ErrNoUser", err)
	}
}

// TestTheUsersReads: the service's own reads answer a page of the users by role and by name, in an order the service
// names and no larger than a page; a query is read as the plain characters it is; the count by role answers the two.
func TestTheUsersReads(t *testing.T) {
	s, _ := open(t)
	var records []User
	for i, want := range labdata.Users() {
		one := user(want.ID, want.Email, want.Role)
		one.DisplayName = want.DisplayName
		one.CreatedAt = labdata.Start.Add(time.Duration(i) * time.Minute)
		one.UpdatedAt = one.CreatedAt
		records = append(records, one)
	}
	if _, err := s.LoadUsers(t.Context(), records); err != nil {
		t.Fatalf("loading the users: %v", err)
	}
	if page, err := s.ListUsers(t.Context(), "", "", "", 3, 0); err != nil || len(page) != 3 {
		t.Errorf("a page of three answers %d users, %v", len(page), err)
	}
	if page, err := s.ListUsers(t.Context(), "", "", "", 1000, 0); err != nil || len(page) != len(records) {
		t.Errorf("a page asked over the most answers %d users, %v", len(page), err)
	}
	if page, err := s.ListUsers(t.Context(), labdata.RoleAdmin, "", "", 100, 0); err != nil || len(page) != 1 ||
		page[0].ID != "u-admin" {
		t.Errorf("the administrators' page answers %v, %v", page, err)
	}
	if page, err := s.ListUsers(t.Context(), "", "Alice", "", 100, 0); err != nil || len(page) != 1 {
		t.Errorf("the page of a name answers %v, %v", page, err)
	}
	if page, err := s.ListUsers(t.Context(), "", ".*", "", 100, 0); err != nil || len(page) != 0 {
		t.Errorf("a pattern for a name answers %d users, and the name is read as its plain characters: %v", len(page), err)
	}
	if page, err := s.SearchUsers(t.Context(), "alice", 100, 0); err != nil || len(page) != 1 {
		t.Errorf("the search answers %v, %v", page, err)
	}
	if page, err := s.SearchUsers(t.Context(), "$ne", 100, 0); err != nil || len(page) != 0 {
		t.Errorf("the search of an operator answers %d users, and the query is read as its plain characters: %v", len(page), err)
	}
	total, administrators, err := s.CountByRole(t.Context())
	if err != nil || total != int64(len(records)) || administrators != 1 {
		t.Errorf("the count by role answers %d, %d, %v", total, administrators, err)
	}
}

// TestTheSessionsCollection: a session opens for a user, is listed among the user's own, and once ended is no longer
// live; a session no record holds is live, as the run's tokens are read without their sessions being written first.
func TestTheSessionsCollection(t *testing.T) {
	s, _ := open(t)
	first, err := s.OpenSession(t.Context(), "u-alice")
	if err != nil {
		t.Fatalf("opening a session: %v", err)
	}
	second, err := s.OpenSession(t.Context(), "u-bob")
	if err != nil {
		t.Fatalf("opening a session: %v", err)
	}
	for id, want := range map[string]string{first.ID: "u-alice", second.ID: "u-bob"} {
		live, err := s.SessionLive(t.Context(), id)
		if err != nil || !live {
			t.Errorf("the session %s is not live: %t, %v", id, live, err)
		}
		record, err := s.Session(t.Context(), id)
		if err != nil || record.UserID != want {
			t.Errorf("the session %s answers %v, %v", id, record, err)
		}
	}
	ofAlice, err := s.SessionsOf(t.Context(), "u-alice")
	if err != nil || len(ofAlice) != 1 || ofAlice[0].ID != first.ID {
		t.Errorf("the user's sessions answer %v, %v", ofAlice, err)
	}
	if ended, err := s.RevokeSession(t.Context(), "u-alice", first.ID); err != nil || !ended {
		t.Errorf("ending the session answers %t, %v", ended, err)
	}
	if live, err := s.SessionLive(t.Context(), first.ID); err != nil || live {
		t.Errorf("the ended session is live: %t, %v", live, err)
	}
	if ended, err := s.RevokeSession(t.Context(), "u-alice", second.ID); err != nil || ended {
		t.Errorf("ending another user's session answers %t, %v", ended, err)
	}
	if count, err := s.RevokeSessionsOf(t.Context(), "u-bob"); err != nil || count != 1 {
		t.Errorf("ending the user's sessions answers %d, %v", count, err)
	}
	if live, err := s.SessionLive(t.Context(), "a-session-no-record-holds"); err != nil || !live {
		t.Errorf("a session no record holds is not live: %t, %v", live, err)
	}
	if _, err := s.Session(t.Context(), "a-session-no-record-holds"); err != ErrNoSession {
		t.Errorf("a session no record holds answers %v, and not ErrNoSession", err)
	}
}

// TestTheDocumentsCollection: a document's record is written and read by identifier and by stored name, among the
// caller's own and no one else's; the fake data loads and loads again.
func TestTheDocumentsCollection(t *testing.T) {
	s, _ := open(t)
	first, err := s.SaveDocument(t.Context(), "u-alice", "a-notes.pdf", "notes.pdf", "application/pdf", 42)
	if err != nil {
		t.Fatalf("saving a document: %v", err)
	}
	if _, err := s.SaveDocument(t.Context(), "u-bob", "a-notes.pdf", "notes.pdf", "application/pdf", 42); err != nil {
		t.Fatalf("another user's document of a stored name of their own: %v", err)
	}
	for name, read := range map[string]func() (*Document, error){
		"by identifier":  func() (*Document, error) { return s.DocumentByID(t.Context(), "u-alice", first.ID) },
		"by stored name": func() (*Document, error) { return s.DocumentByStoredName(t.Context(), "u-alice", "a-notes.pdf") },
	} {
		record, err := read()
		if err != nil || record.UserID != "u-alice" || record.Size != 42 {
			t.Errorf("reading the document %s answers %v, %v", name, record, err)
		}
	}
	if _, err := s.DocumentByID(t.Context(), "u-bob", first.ID); err != ErrNoDocument {
		t.Errorf("another user's document answers %v, and not ErrNoDocument", err)
	}
	ofAlice, err := s.DocumentsOf(t.Context(), "u-alice")
	if err != nil || len(ofAlice) != 1 {
		t.Errorf("the user's documents answer %v, %v", ofAlice, err)
	}
	if n, err := s.LoadDocuments(t.Context(), nil); err != nil || n != 0 {
		t.Errorf("loading no documents answers %d, %v", n, err)
	}
	if _, err := s.DocumentByStoredName(t.Context(), "u-alice", "a-notes.pdf"); err != ErrNoDocument {
		t.Errorf("reading after the load answers %v, and not ErrNoDocument", err)
	}
}

// TestTheFailuresCollection: wrong passwords are counted per user, and the fifth locks the account for a minute; a
// sign-in that succeeds starts the count again; a user who never failed is not locked.
func TestTheFailuresCollection(t *testing.T) {
	s, _ := open(t)
	if locked, err := s.LockedOut(t.Context(), "u-alice"); err != nil || locked {
		t.Errorf("a user who never failed is locked: %t, %v", locked, err)
	}
	for i := 0; i < failuresAllowed-1; i++ {
		if locked, err := s.RecordFailure(t.Context(), "u-alice"); err != nil || locked {
			t.Fatalf("failure %d locks the account: %t, %v", i+1, locked, err)
		}
	}
	if locked, err := s.RecordFailure(t.Context(), "u-alice"); err != nil || !locked {
		t.Fatalf("the fifth wrong password does not lock the account: %t, %v", locked, err)
	}
	if locked, err := s.LockedOut(t.Context(), "u-alice"); err != nil || !locked {
		t.Errorf("the account is not locked: %t, %v", locked, err)
	}
	if locked, err := s.RecordFailure(t.Context(), "u-bob"); err != nil || locked {
		t.Errorf("another user's failures lock him: %t, %v", locked, err)
	}
	if err := s.ClearFailures(t.Context(), "u-alice"); err != nil {
		t.Fatalf("clearing the failures: %v", err)
	}
	if locked, err := s.LockedOut(t.Context(), "u-alice"); err != nil || locked {
		t.Errorf("the account is locked after a sign-in that succeeded: %t, %v", locked, err)
	}
}
