package store

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// how many wrong passwords a user may send before the account holds still, and how long it holds still for.
const (
	failuresAllowed = 5
	lockoutSpan     = time.Minute
)

// A SignInFailure is the count of a user's wrong passwords in a row, and the moment the count locks the account until.
type SignInFailure struct {
	UserID      string    `bson:"_id"`
	Count       int32     `bson:"count"`
	LockedUntil time.Time `bson:"lockedUntil,omitempty"`
}

// RecordFailure writes one wrong password down and answers whether the account is locked after it. The count starts
// again with a sign-in that succeeds.
func (s *Store) RecordFailure(ctx context.Context, userID string) (bool, error) {
	var record SignInFailure
	err := s.failures.FindOneAndUpdate(ctx, bson.D{{Key: "_id", Value: userID}}, bson.A{
		bson.M{"$set": bson.M{
			"count": bson.M{"$add": bson.A{bson.M{"$ifNull": bson.A{"$count", 0}}, 1}},
			"lockedUntil": bson.M{"$cond": bson.A{
				bson.M{"$gte": bson.A{bson.M{"$add": bson.A{bson.M{"$ifNull": bson.A{"$count", 0}}, 1}}, failuresAllowed}},
				bson.M{"$add": bson.A{"$$NOW", int64(lockoutSpan / time.Millisecond)}},
				bson.M{"$ifNull": bson.A{"$lockedUntil", time.Time{}}},
			}},
		}},
	}, options.FindOneAndUpdate().SetUpsert(true).SetReturnDocument(options.After)).Decode(&record)
	if err != nil {
		return false, fmt.Errorf("store: writing the sign-in failure: %w", err)
	}
	if _, err := s.failures.Indexes().CreateOne(ctx, mongo.IndexModel{Keys: bson.D{{Key: "userId", Value: 1}}}); err != nil {
		return false, fmt.Errorf("store: the index on a sign-in failure: %w", err)
	}
	return Locked(record), nil
}

// LockedOut says whether a user's account holds still now, for the wrong passwords sent.
func (s *Store) LockedOut(ctx context.Context, userID string) (bool, error) {
	var record SignInFailure
	err := s.failures.FindOne(ctx, bson.D{{Key: "_id", Value: userID}}).Decode(&record)
	if err == mongo.ErrNoDocuments {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("store: reading the sign-in failures: %w", err)
	}
	return Locked(record), nil
}

// ClearFailures starts a user's count again: a sign-in that succeeded.
func (s *Store) ClearFailures(ctx context.Context, userID string) error {
	if _, err := s.failures.DeleteOne(ctx, bson.D{{Key: "_id", Value: userID}}); err != nil {
		return fmt.Errorf("store: clearing the sign-in failures: %w", err)
	}
	return nil
}

// Locked says whether a record of failures locks the account now.
func Locked(record SignInFailure) bool {
	return record.Count >= failuresAllowed && record.LockedUntil.After(time.Now().UTC())
}

// EmptyFailures starts every count again: what every start and every reset does.
func (s *Store) EmptyFailures(ctx context.Context) error {
	if _, err := s.failures.DeleteMany(ctx, bson.D{}); err != nil {
		return fmt.Errorf("store: emptying the sign-in failures: %w", err)
	}
	return nil
}
