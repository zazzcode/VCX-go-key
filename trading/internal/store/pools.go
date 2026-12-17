// Package store is the service's store: the tables of the vcx_trading database on the engine's, reached through the
// lab's dialer by each of the service's two pools.
package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/go-sql-driver/mysql"
	gormmysql "gorm.io/driver/mysql"
	"gorm.io/gorm"

	"github.com/zazzcode/VCX-go/internal/labnet"
)

// The store's database, as the first lab names it.
const database = "vcx_trading"

// callTimeout is the longest one call to the engine takes: one the engine has not answered by then fails.
const callTimeout = 10 * time.Second

// A Pools are the service's two pools to the engine: the main one, through which the service reads and writes, and
// the legacy one, which the statements the service moved across keep their shape on.
type Pools struct {
	Main   *sql.DB
	Legacy *sql.DB
	orm    *gorm.DB
	ormOld *gorm.DB
}

// A Store is the service's store: its two pools, and the tables it reads and writes through the main one.
type Store struct {
	pools *Pools
}

// Open connects to the engine at address, makes the store's database when it is not there, opens the two pools on it,
// and makes the tables that are not there. Every connection goes through the dialer and to no other. It answers once
// the engine has answered a ping on each pool.
func Open(ctx context.Context, address string, dialer *labnet.Dialer) (*Store, error) {
	ctx, cancel := context.WithTimeout(ctx, callTimeout)
	defer cancel()
	pools, err := openPools(ctx, address, dialer)
	if err != nil {
		return nil, err
	}
	s := &Store{pools: pools}
	if err := s.makeTables(ctx); err != nil {
		end, free := context.WithTimeout(context.WithoutCancel(ctx), callTimeout)
		defer free()
		return nil, errors.Join(fmt.Errorf("store: the tables of %s: %w", database, err), s.Close(end))
	}
	return s, nil
}

// ErrClosing says that the driver had not finished the close when the context ended. The close goes on; a failure the
// caller names, as the launcher names a process it had to kill.
var ErrClosing = errors.New("store: the driver did not finish the close before the context ended")

// Close ends both pools' connections to the engine. It answers by the end of its context, whatever either pool's driver
// is doing: database/sql's close takes no context, so each pool is closed in its own goroutine, and a close the driver
// has not finished when the context ends goes on without it, the error saying so with ErrClosing.
func (s *Store) Close(ctx context.Context) error {
	mainDone := make(chan error, 1)
	legacyDone := make(chan error, 1)
	go func() { mainDone <- s.pools.Main.Close() }()
	go func() { legacyDone <- s.pools.Legacy.Close() }()
	ended := make(chan error, 1)
	go func() { ended <- errors.Join(<-mainDone, <-legacyDone) }()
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

// Pools is the store's two pools, for a test that reads what each reaches.
func (s *Store) Pools() *Pools {
	return s.pools
}

// Main is the pool every safe statement runs on.
func (s *Store) Main() *sql.DB {
	return s.pools.Main
}

// Legacy is the pool the statements the service moved across keep their shape on.
func (s *Store) Legacy() *sql.DB {
	return s.pools.Legacy
}

// ORM is the ORM over the main pool: it holds no pool of its own.
func (s *Store) ORM() *gorm.DB {
	return s.pools.orm
}

// ORMLegacy is the ORM over the legacy pool.
func (s *Store) ORMLegacy() *gorm.DB {
	return s.pools.ormOld
}

// Ping says whether the engine answers each of the two pools.
func (s *Store) Ping(ctx context.Context) error {
	return errors.Join(s.pools.Main.PingContext(ctx), s.pools.Legacy.PingContext(ctx))
}

// openPools makes the store's database when it is not there, through a connection that names no database, and opens
// the two pools on it.
func openPools(ctx context.Context, address string, dialer *labnet.Dialer) (*Pools, error) {
	first, err := pool(address, "", false, dialer)
	if err != nil {
		return nil, err
	}
	_, err = first.ExecContext(ctx, "CREATE DATABASE IF NOT EXISTS `"+database+"`")
	if joined := errors.Join(err, first.Close()); joined != nil {
		return nil, fmt.Errorf("store: making the database %s: %w", database, joined)
	}
	main, err := pool(address, database, false, dialer)
	if err != nil {
		return nil, err
	}
	legacy, err := pool(address, database, true, dialer)
	if err != nil {
		return nil, errors.Join(err, main.Close())
	}
	if err := errors.Join(main.PingContext(ctx), legacy.PingContext(ctx)); err != nil {
		return nil, errors.Join(fmt.Errorf("store: the engine at %s did not answer: %w", address, err), main.Close(), legacy.Close())
	}
	orm, err := gormOver(main)
	if err != nil {
		return nil, errors.Join(err, main.Close(), legacy.Close())
	}
	ormOld, err := gormOver(legacy)
	if err != nil {
		return nil, errors.Join(err, orm2Close(orm), main.Close(), legacy.Close())
	}
	return &Pools{Main: main, Legacy: legacy, orm: orm, ormOld: ormOld}, nil
}

// gormOver is the ORM over one of the store's pools: it holds no pool of its own and reaches the engine only through
// the pool given, so every statement it runs goes by the lab's dialer.
func gormOver(db *sql.DB) (*gorm.DB, error) {
	orm, err := gorm.Open(gormmysql.New(gormmysql.Config{Conn: db, SkipInitializeWithVersion: true}), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("store: the engine's ORM: %w", err)
	}
	return orm, nil
}

// orm2Close ends an ORM's session over its pool, for a start that failed after it was made.
func orm2Close(orm *gorm.DB) error {
	if sqlDB, err := orm.DB(); err == nil {
		return sqlDB.Close()
	}
	return nil
}

// pool is one pool to the engine at address: the root account the launcher starts the engine with, which has no
// password; the database named, or none; times read as UTC; and the dialer given, for every connection of it. The
// driver's other settings are its own: a statement is prepared for the values it takes, and a call is one statement.
// The legacy pool asks for more: a call of it may hold several statements, as the base the service moved from sent
// them, which is why nothing safe runs on it.
func pool(address, name string, multiStatements bool, dialer *labnet.Dialer) (*sql.DB, error) {
	cfg := mysql.NewConfig()
	cfg.User = "root"
	cfg.Net = "tcp"
	cfg.Addr = address
	cfg.DBName = name
	cfg.ParseTime = true
	cfg.Loc = time.UTC
	cfg.Timeout = callTimeout
	cfg.ReadTimeout = callTimeout
	cfg.WriteTimeout = callTimeout
	cfg.MultiStatements = multiStatements
	cfg.DialFunc = dialer.DialContext
	connector, err := mysql.NewConnector(cfg)
	if err != nil {
		return nil, fmt.Errorf("store: the engine's connector: %w", err)
	}
	opened := sql.OpenDB(connector)
	opened.SetMaxOpenConns(8)
	opened.SetMaxIdleConns(8)
	opened.SetConnMaxLifetime(5 * time.Minute)
	return opened, nil
}
