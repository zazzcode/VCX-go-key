package store

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/zazzcode/VCX-go/internal/labdata"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// A User is a document of the users collection. The identifier is the fixed one of internal/labdata for the fake data
// and a fresh one for a user the service writes; the preferences and the notification settings are documents of their
// own.
type User struct {
	ID                   string       `bson:"_id"`
	Email                string       `bson:"email"`
	DisplayName          string       `bson:"displayName"`
	PasswordHash         string       `bson:"passwordHash"`
	Role                 labdata.Role `bson:"role"`
	Preferences          bson.M       `bson:"preferences"`
	NotificationSettings bson.M       `bson:"notificationSettings"`
	AvatarURL            string       `bson:"avatarUrl"`
	CreatedAt            time.Time    `bson:"createdAt"`
	UpdatedAt            time.Time    `bson:"updatedAt"`
}

// theMost is the most users one page of the service's own reads answers.
const theMost = 100

// User is the user of an identifier, or ErrNoUser when the store holds none.
func (s *Store) User(ctx context.Context, id string) (*User, error) {
	var record User
	err := s.users.FindOne(ctx, bson.D{{Key: "_id", Value: id}}).Decode(&record)
	switch {
	case errors.Is(err, mongo.ErrNoDocuments):
		return nil, ErrNoUser
	case err != nil:
		return nil, fmt.Errorf("store: reading the user: %w", err)
	}
	return &record, nil
}

// UserByEmail is the user of an email, or ErrNoUser when the store holds none.
func (s *Store) UserByEmail(ctx context.Context, email string) (*User, error) {
	var record User
	err := s.users.FindOne(ctx, bson.D{{Key: "email", Value: email}}).Decode(&record)
	switch {
	case errors.Is(err, mongo.ErrNoDocuments):
		return nil, ErrNoUser
	case err != nil:
		return nil, fmt.Errorf("store: reading the user by email: %w", err)
	}
	return &record, nil
}

// LoadUsers empties the users collection and writes the users given, with the collection's one index: what every start
// and every reset does. The index is made before anything is written, so a collection that was not there is, with its
// index, and every email in it is single. It answers how many users the collection holds after it.
func (s *Store) LoadUsers(ctx context.Context, users []User) (int, error) {
	if _, err := s.users.DeleteMany(ctx, bson.D{}); err != nil {
		return 0, fmt.Errorf("store: emptying the users: %w", err)
	}
	_, err := s.users.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "email", Value: 1}},
		Options: options.Index().SetUnique(true),
	})
	if err != nil {
		return 0, fmt.Errorf("store: the index on a user's email: %w", err)
	}
	if len(users) == 0 {
		return 0, nil
	}
	if _, err := s.users.InsertMany(ctx, users); err != nil {
		return 0, fmt.Errorf("store: writing the users: %w", err)
	}
	return len(users), nil
}

// CreateUser writes a user of the fields given, with the hash given, and answers the record. An email another user
// holds is ErrEmailTaken.
func (s *Store) CreateUser(ctx context.Context, email, passwordHash, displayName string, role labdata.Role) (*User, error) {
	id, err := newID()
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	record := User{
		ID: id, Email: email, DisplayName: displayName, PasswordHash: passwordHash, Role: role,
		Preferences: bson.M{}, NotificationSettings: bson.M{}, CreatedAt: now, UpdatedAt: now,
	}
	if _, err := s.users.InsertOne(ctx, record); err != nil {
		if isDuplicate(err) {
			return nil, ErrEmailTaken
		}
		return nil, fmt.Errorf("store: writing the user: %w", err)
	}
	return &record, nil
}

// ReplaceProfile sets the two typed fields of a user's profile and answers the record.
func (s *Store) ReplaceProfile(ctx context.Context, id, displayName, avatarURL string) (*User, error) {
	return s.updateUser(ctx, id, bson.M{"displayName": displayName, "avatarUrl": avatarURL, "updatedAt": time.Now().UTC()})
}

// SetPreferences writes a user's preferences as one document and answers the record.
func (s *Store) SetPreferences(ctx context.Context, id string, preferences bson.M) (*User, error) {
	return s.updateUser(ctx, id, bson.M{"preferences": preferences, "updatedAt": time.Now().UTC()})
}

// SetPreference writes one preference of a user's by its name and answers the record.
func (s *Store) SetPreference(ctx context.Context, id, name, value string) (*User, error) {
	return s.updateUser(ctx, id, bson.M{"preferences." + name: value, "updatedAt": time.Now().UTC()})
}

// SetPreferenceByPath writes one preference of a user's by a path of names, read one segment at a time against the
// preferences the record holds: every segment before the last must be a key whose value is a document of its own, and
// a segment that is not a name is refused, so no key of the engine's own grammar is written.
func (s *Store) SetPreferenceByPath(ctx context.Context, id string, segments []string, value string) (*User, error) {
	record, err := s.User(ctx, id)
	if err != nil {
		return nil, err
	}
	level := record.Preferences
	for _, segment := range segments[:max(len(segments)-1, 0)] {
		if segment == "" || strings.ContainsAny(segment, ".$") {
			return nil, fmt.Errorf("store: a path segment the store does not take: %q", segment)
		}
		next, ok := asDocument(level[segment])
		if !ok {
			return nil, fmt.Errorf("store: the preferences hold no %s to walk into", segment)
		}
		level = next
	}
	if last := segments[len(segments)-1]; last == "" || strings.ContainsAny(last, ".$") {
		return nil, fmt.Errorf("store: a path segment the store does not take: %q", last)
	}
	path := "preferences." + strings.Join(segments, ".")
	return s.updateUser(ctx, id, bson.M{path: value, "updatedAt": time.Now().UTC()})
}

// SetNotificationSettings writes a user's notification settings as one document and answers the record.
func (s *Store) SetNotificationSettings(ctx context.Context, id string, settings bson.M) (*User, error) {
	return s.updateUser(ctx, id, bson.M{"notificationSettings": settings, "updatedAt": time.Now().UTC()})
}

// SetPassword writes a user's password hash.
func (s *Store) SetPassword(ctx context.Context, id, passwordHash string) error {
	_, err := s.updateUser(ctx, id, bson.M{"passwordHash": passwordHash, "updatedAt": time.Now().UTC()})
	return err
}

// updateUser applies one $set write to a user and answers the record as it is after it.
func (s *Store) updateUser(ctx context.Context, id string, set bson.M) (*User, error) {
	var record User
	err := s.users.FindOneAndUpdate(ctx, bson.D{{Key: "_id", Value: id}},
		bson.D{{Key: "$set", Value: set}}, options.FindOneAndUpdate().SetReturnDocument(options.After)).
		Decode(&record)
	switch {
	case errors.Is(err, mongo.ErrNoDocuments):
		return nil, ErrNoUser
	case err != nil:
		return nil, fmt.Errorf("store: writing the user: %w", err)
	}
	return &record, nil
}

// ListUsers answers a page of the users: kept to one role when one is named, kept to the display names that carry the
// query (read as the plain characters it is), in an order the service names, at most the most of a page.
func (s *Store) ListUsers(ctx context.Context, role labdata.Role, query string, orderBy string, limit, offset int32) ([]User, error) {
	filter := bson.M{}
	if role != "" {
		filter["role"] = role
	}
	if query != "" {
		filter["displayName"] = bson.M{"$regex": regexp.QuoteMeta(query)}
	}
	sort := bson.D{{Key: "createdAt", Value: 1}}
	switch orderBy {
	case "email":
		sort = bson.D{{Key: "email", Value: 1}}
	case "displayName":
		sort = bson.D{{Key: "displayName", Value: 1}}
	}
	return s.findUsers(ctx, filter, sort, capOf(limit), offset)
}

// SearchUsers answers a page of the users whose display name or email carries the query, read as the plain characters
// it is.
func (s *Store) SearchUsers(ctx context.Context, query string, limit, offset int32) ([]User, error) {
	plain := regexp.QuoteMeta(query)
	filter := bson.M{"$or": bson.A{
		bson.M{"displayName": bson.M{"$regex": plain, "$options": "i"}},
		bson.M{"email": bson.M{"$regex": plain, "$options": "i"}},
	}}
	return s.findUsers(ctx, filter, bson.D{{Key: "displayName", Value: 1}}, capOf(limit), offset)
}

// findUsers runs one bounded find of the users.
func (s *Store) findUsers(ctx context.Context, filter bson.M, sort bson.D, limit, offset int32) ([]User, error) {
	cursor, err := s.users.Find(ctx, filter, options.Find().SetSort(sort).SetLimit(int64(limit)).SetSkip(int64(offset)))
	if err != nil {
		return nil, fmt.Errorf("store: reading the users: %w", err)
	}
	var records []User
	if err := cursor.All(ctx, &records); err != nil {
		return nil, fmt.Errorf("store: reading the users: %w", err)
	}
	return records, nil
}

// CountByRole answers how many users the store holds, and how many of them are administrators.
func (s *Store) CountByRole(ctx context.Context) (total, administrators int64, err error) {
	if total, err = s.users.CountDocuments(ctx, bson.M{}); err != nil {
		return 0, 0, fmt.Errorf("store: counting the users: %w", err)
	}
	if administrators, err = s.users.CountDocuments(ctx, bson.M{"role": labdata.RoleAdmin}); err != nil {
		return 0, 0, fmt.Errorf("store: counting the administrators: %w", err)
	}
	return total, administrators, nil
}

// FindByFilter answers the records a document of the caller's choosing names, sorted and cut as the caller asks: the
// find the service's own reads make of a filter that reached it whole.
func (s *Store) FindByFilter(ctx context.Context, filter bson.M, sortBy string, fields bson.M, limit int32) ([]bson.M, error) {
	opts := options.Find().SetLimit(int64(limit))
	if sortBy != "" {
		opts = opts.SetSort(bson.D{{Key: sortBy, Value: 1}})
	}
	if len(fields) > 0 {
		opts = opts.SetProjection(fields)
	}
	cursor, err := s.users.Find(ctx, filter, opts)
	if err != nil {
		return nil, fmt.Errorf("store: reading the records: %w", err)
	}
	var records []bson.M
	if err := cursor.All(ctx, &records); err != nil {
		return nil, fmt.Errorf("store: reading the records: %w", err)
	}
	return records, nil
}

// FindByNamePattern answers the users whose display name matches the pattern the caller gives, as the pattern is.
func (s *Store) FindByNamePattern(ctx context.Context, pattern string, limit int32) ([]User, error) {
	filter := bson.M{"displayName": bson.M{"$regex": pattern}}
	return s.findUsers(ctx, filter, bson.D{{Key: "createdAt", Value: 1}}, limit, 0)
}

// FindEvery answers as many users as the caller asks for, with no page of the service's own in the way.
func (s *Store) FindEvery(ctx context.Context, limit int32) ([]User, error) {
	return s.findUsers(ctx, bson.M{}, bson.D{{Key: "createdAt", Value: 1}}, limit, 0)
}

// ApplyDocument applies one $set write a caller's document names, beside the identifier, and answers the record.
func (s *Store) ApplyDocument(ctx context.Context, id string, document bson.M) (*User, error) {
	document["updatedAt"] = time.Now().UTC()
	return s.updateUser(ctx, id, document)
}

// asDocument is a value of the preferences as the document it holds, in either of the two forms the engine's own
// answer carries.
func asDocument(value any) (bson.M, bool) {
	switch document := value.(type) {
	case bson.M:
		return document, true
	case bson.D:
		made := bson.M{}
		for _, one := range document {
			made[one.Key] = one.Value
		}
		return made, true
	}
	return nil, false
}

// capOf is a page's size as the store takes it: what the caller asked for, at most the most of a page.
func capOf(limit int32) int32 {
	if limit < 1 {
		return 10
	}
	if limit > theMost {
		return theMost
	}
	return limit
}

// isDuplicate says whether the engine refused a write because a unique index already holds the value.
func isDuplicate(err error) bool {
	var write mongo.WriteException
	if !errors.As(err, &write) {
		return false
	}
	for _, one := range write.WriteErrors {
		if one.Code == 11000 {
			return true
		}
	}
	return false
}
