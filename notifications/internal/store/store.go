// Package store is the service's store: an SQLite database held in the memory of this process. There is no engine
// process, no file and no directory: when the process ends, the store is gone.
package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	_ "modernc.org/sqlite" // the driver, which registers its name
)

// callTimeout is the longest one call to the store takes: one it has not answered by then fails.
const callTimeout = 10 * time.Second

// A Store is the service's store: the one connection through which the database is reached.
type Store struct {
	db *sql.DB
}

// Open opens the store: a database in this process's memory, reached through one connection that stays open, since
// the database is that connection's and closing the connection ends it. It answers once the store has answered, with
// the tables that were not there made.
func Open(ctx context.Context) (*Store, error) {
	ctx, cancel := context.WithTimeout(ctx, callTimeout)
	defer cancel()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		return nil, fmt.Errorf("store: opening the database in memory: %w", err)
	}
	// One connection, kept for the life of the store: a second connection would open a database of its own, empty.
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	db.SetConnMaxLifetime(0)
	db.SetConnMaxIdleTime(0)
	s := &Store{db: db}
	if err := s.Ping(ctx); err != nil {
		return nil, errors.Join(fmt.Errorf("store: the database in memory did not answer: %w", err), db.Close())
	}
	if err := s.makeTables(ctx); err != nil {
		return nil, errors.Join(fmt.Errorf("store: the tables: %w", err), db.Close())
	}
	return s, nil
}

// ErrClosing says that the driver had not finished the close when the context ended. The close goes on; a failure the
// caller names, as the launcher names a process it had to kill.
var ErrClosing = errors.New("store: the driver did not finish the close before the context ended")

// Close ends the connection, and with it the database. It answers by the end of its context, whatever the driver is
// doing: database/sql's close takes no context, so it is asked in a goroutine of its own, and a close the driver has
// not finished when the context ends goes on without it, the error saying so with ErrClosing. A close the driver
// finishes first answers as the driver did.
func (s *Store) Close(ctx context.Context) error {
	ended := make(chan error, 1)
	go func() { ended <- s.db.Close() }()
	select {
	case err := <-ended:
		return err
	case <-ctx.Done():
		select {
		case err := <-ended:
			return err
		default:
			return fmt.Errorf("%w: %w", ErrClosing, ctx.Err())
		}
	}
}

// Ping says whether the store answers.
func (s *Store) Ping(ctx context.Context) error {
	return s.db.PingContext(ctx)
}

// momentFormat is how a moment is written in a row and read from it: UTC, to the nanosecond.
const momentFormat = time.RFC3339Nano

// moment is a moment as a row holds it.
func moment(at time.Time) string {
	return at.UTC().Format(momentFormat)
}

// at reads a row's moment.
func at(text string) (time.Time, error) {
	return time.Parse(momentFormat, text)
}
