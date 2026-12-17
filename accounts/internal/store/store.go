// Package store is the service's store: the users, the sessions, the documents and the sign-in failures, in the
// engine's collections, reached through the lab's dialer.
package store

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/zazzcode/VCX-go/internal/labnet"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/mongo/readpref"
)

// The store's database and its collections, as the first lab names them.
const (
	database      = "vcx_accounts"
	usersName     = "users"
	sessionsName  = "sessions"
	documentsName = "documents"
	failuresName  = "signInFailures"
)

// callTimeout is the longest one call to the engine takes: one the engine has not answered by then fails.
const callTimeout = 10 * time.Second

// The errors a caller of the store maps for itself.
var (
	// ErrNoUser says that the store holds no user of the identifier asked for.
	ErrNoUser = errors.New("store: no user of that identifier")
	// ErrNoSession says that the store holds no session of the identifier asked for.
	ErrNoSession = errors.New("store: no session of that identifier")
	// ErrNoDocument says that the store holds no document of the identifier asked for.
	ErrNoDocument = errors.New("store: no document of that identifier")
	// ErrEmailTaken says another user already holds the email.
	ErrEmailTaken = errors.New("store: another user holds that email")
)

// A Store is the service's store: the engine's client, and what it opens.
type Store struct {
	client    *mongo.Client
	users     *mongo.Collection
	sessions  *mongo.Collection
	documents *mongo.Collection
	failures  *mongo.Collection
}

// Open connects to the engine at address, through the dialer and to no other, and answers the store once the engine
// has answered a ping. The engine is one the launcher started, so the connection is direct and to that address alone.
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
	s := &Store{
		client:    client,
		users:     client.Database(database).Collection(usersName),
		sessions:  client.Database(database).Collection(sessionsName),
		documents: client.Database(database).Collection(documentsName),
		failures:  client.Database(database).Collection(failuresName),
	}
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

// newID answers a fresh identifier: sixteen bytes of the machine's own chance, as hex.
func newID() (string, error) {
	raw := make([]byte, 16)
	if _, err := rand.Read(raw); err != nil {
		return "", fmt.Errorf("store: an identifier: %w", err)
	}
	return hex.EncodeToString(raw), nil
}
