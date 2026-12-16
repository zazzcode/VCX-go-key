// Package store is the service's store: the users, in the engine's collections, reached through the lab's dialer.
package store

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/zazzcode/VCX-go/internal/labdata"
	"github.com/zazzcode/VCX-go/internal/labnet"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/mongo/readpref"
)

// The store's database and its one collection, as the first lab names them.
const (
	database   = "vcx_accounts"
	collection = "users"
)

// callTimeout is the longest one call to the engine takes: one the engine has not answered by then fails.
const callTimeout = 10 * time.Second

// ErrNoUser says that the store holds no user of the identifier asked for.
var ErrNoUser = errors.New("store: no user of that identifier")

// A User is a document of the users collection. The identifier is the fixed one of internal/labdata, and the preferences
// are a document of their own.
type User struct {
	ID          string       `bson:"_id"`
	Email       string       `bson:"email"`
	DisplayName string       `bson:"displayName"`
	Role        labdata.Role `bson:"role"`
	Preferences bson.M       `bson:"preferences"`
	AvatarURL   string       `bson:"avatarUrl"`
	CreatedAt   time.Time    `bson:"createdAt"`
	UpdatedAt   time.Time    `bson:"updatedAt"`
}

// A Store is the service's store: the engine's client, and what it opens.
type Store struct {
	client *mongo.Client
	users  *mongo.Collection
}

// Open connects to the engine at address, through the dialer and to no other, and answers the store once the engine has
// answered a ping. The engine is one the launcher started, so the connection is direct and to that address alone.
func Open(ctx context.Context, address string, dialer *labnet.Dialer) (*Store, error) {
	ctx, cancel := context.WithTimeout(ctx, callTimeout)
	defer cancel()
	client, err := mongo.Connect(options.Client().
		SetHosts([]string{address}).
		SetDirect(true).
		SetTimeout(callTimeout).
		SetDialer(dialer))
	if err != nil {
		return nil, fmt.Errorf("store: the engine's client: %w", err)
	}
	s := &Store{client: client, users: client.Database(database).Collection(collection)}
	if err := s.Ping(ctx); err != nil {
		end, free := context.WithTimeout(context.WithoutCancel(ctx), callTimeout)
		defer free()
		return nil, errors.Join(fmt.Errorf("store: the engine at %s did not answer: %w", address, err), s.Close(end))
	}
	return s, nil
}

// Close ends the store's connections to the engine.
func (s *Store) Close(ctx context.Context) error {
	return s.client.Disconnect(ctx)
}

// Ping says whether the engine answers.
func (s *Store) Ping(ctx context.Context) error {
	return s.client.Ping(ctx, readpref.Primary())
}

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
