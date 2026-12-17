package store

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// howLong a session runs from the moment it opens.
const sessionTTL = 12 * time.Hour

// A Session is one signed-in period of a user: when it opened, when it ends, and whether it was ended early.
type Session struct {
	ID        string    `bson:"_id"`
	UserID    string    `bson:"userId"`
	CreatedAt time.Time `bson:"createdAt"`
	ExpiresAt time.Time `bson:"expiresAt"`
	RevokedAt time.Time `bson:"revokedAt,omitempty"`
}

// OpenSession writes a session for a user, from now, and answers it.
func (s *Store) OpenSession(ctx context.Context, userID string) (*Session, error) {
	id, err := newID()
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	record := Session{ID: id, UserID: userID, CreatedAt: now, ExpiresAt: now.Add(sessionTTL)}
	if _, err := s.sessions.InsertOne(ctx, record); err != nil {
		return nil, fmt.Errorf("store: writing the session: %w", err)
	}
	if _, err := s.sessions.Indexes().CreateOne(ctx, mongo.IndexModel{Keys: bson.D{{Key: "userId", Value: 1}}}); err != nil {
		return nil, fmt.Errorf("store: the index on a session's user: %w", err)
	}
	return &record, nil
}

// Session is the session of an identifier, or ErrNoSession when the store holds none.
func (s *Store) Session(ctx context.Context, id string) (*Session, error) {
	var record Session
	err := s.sessions.FindOne(ctx, bson.D{{Key: "_id", Value: id}}).Decode(&record)
	switch {
	case errors.Is(err, mongo.ErrNoDocuments):
		return nil, ErrNoSession
	case err != nil:
		return nil, fmt.Errorf("store: reading the session: %w", err)
	}
	return &record, nil
}

// SessionsOf answers a user's sessions, live and ended, newest first.
func (s *Store) SessionsOf(ctx context.Context, userID string) ([]Session, error) {
	cursor, err := s.sessions.Find(ctx, bson.D{{Key: "userId", Value: userID}},
		options.Find().SetSort(bson.D{{Key: "createdAt", Value: -1}}))
	if err != nil {
		return nil, fmt.Errorf("store: reading the sessions: %w", err)
	}
	var records []Session
	if err := cursor.All(ctx, &records); err != nil {
		return nil, fmt.Errorf("store: reading the sessions: %w", err)
	}
	return records, nil
}

// RevokeSession ends one session, of the user named or of none, and answers whether the store held it.
func (s *Store) RevokeSession(ctx context.Context, userID, id string) (bool, error) {
	filter := bson.D{{Key: "_id", Value: id}}
	if userID != "" {
		filter = bson.D{{Key: "_id", Value: id}, {Key: "userId", Value: userID}}
	}
	answer, err := s.sessions.UpdateOne(ctx, filter, bson.D{{Key: "$set", Value: bson.M{"revokedAt": time.Now().UTC()}}})
	if err != nil {
		return false, fmt.Errorf("store: ending the session: %w", err)
	}
	return answer.MatchedCount == 1, nil
}

// RevokeSessionsOf ends every session of a user and answers how many there were.
func (s *Store) RevokeSessionsOf(ctx context.Context, userID string) (int64, error) {
	answer, err := s.sessions.UpdateMany(ctx, bson.D{{Key: "userId", Value: userID}, {Key: "revokedAt", Value: bson.M{"$exists": false}}},
		bson.D{{Key: "$set", Value: bson.M{"revokedAt": time.Now().UTC()}}})
	if err != nil {
		return 0, fmt.Errorf("store: ending the sessions: %w", err)
	}
	return answer.MatchedCount, nil
}

// SessionLive says whether a session's identifier names one that is live now. A session the store holds no record of
// is live: the run's tokens are read without their sessions being written first, and a record that exists is what the
// end of one is written in.
func (s *Store) SessionLive(ctx context.Context, id string) (bool, error) {
	record, err := s.Session(ctx, id)
	switch {
	case errors.Is(err, ErrNoSession):
		return true, nil
	case err != nil:
		return false, err
	}
	if !record.RevokedAt.IsZero() || !record.ExpiresAt.After(time.Now().UTC()) {
		return false, nil
	}
	return true, nil
}

// EmptySessions ends the store's holding of sessions: what every start and every reset does.
func (s *Store) EmptySessions(ctx context.Context) error {
	if _, err := s.sessions.DeleteMany(ctx, bson.D{}); err != nil {
		return fmt.Errorf("store: emptying the sessions: %w", err)
	}
	return nil
}
