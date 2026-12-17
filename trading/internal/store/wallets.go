package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// A Wallet is a row of the wallets table: one user's holding of one asset, in that asset's minor units.
type Wallet struct {
	UserID  string
	Asset   string
	Balance int64
}

// A LedgerEntry is a row of the ledger_entries table: one signed change to a wallet, with what made it.
type LedgerEntry struct {
	ID        int64
	UserID    string
	Asset     string
	Amount    int64
	Kind      string
	Reference string
	CreatedAt sql.NullTime
}

// The kinds of change a ledger entry names.
const (
	KindSeed       = "seed"
	KindDeposit    = "deposit"
	KindWithdrawal = "withdrawal"
	KindHold       = "hold"
	KindRefund     = "refund"
	KindFill       = "fill"
)

// ErrOverBalance and ErrOverLimit are answered when a withdrawal asks for more than the rules allow, and ErrNoWallet
// when a user holds no wallet of the asset.
var (
	ErrOverBalance = errors.New("over the balance")
	ErrOverLimit   = errors.New("over the daily limit")
	ErrNoWallet    = errors.New("no wallet of the asset")
)

// DefaultLimit is the daily limit a user with no row of the daily_limits table is given: 2,000.00.
const DefaultLimit = 200_000

// clock is the moment a written row is stamped with.
func clock() time.Time {
	return time.Now().UTC().Truncate(time.Millisecond)
}

// makeWallets makes the wallets, the ledger and the daily limits when they are not there.
func (s *Store) makeWallets(ctx context.Context) error {
	for _, table := range []string{
		"CREATE TABLE IF NOT EXISTS `wallets` (" +
			"`userId` varchar(64) NOT NULL," +
			"`asset` varchar(8) NOT NULL," +
			"`balance` bigint NOT NULL," +
			"PRIMARY KEY (`userId`, `asset`)" +
			") ENGINE=InnoDB",
		"CREATE TABLE IF NOT EXISTS `ledger_entries` (" +
			"`id` bigint NOT NULL AUTO_INCREMENT," +
			"`userId` varchar(64) NOT NULL," +
			"`asset` varchar(8) NOT NULL," +
			"`amount` bigint NOT NULL," +
			"`kind` varchar(16) NOT NULL," +
			"`reference` varchar(64) NOT NULL," +
			"`createdAt` datetime(3) NOT NULL," +
			"PRIMARY KEY (`id`)," +
			"KEY `ledger of a user` (`userId`, `createdAt`)" +
			") ENGINE=InnoDB",
		"CREATE TABLE IF NOT EXISTS `daily_limits` (" +
			"`userId` varchar(64) NOT NULL," +
			"`amount` bigint NOT NULL," +
			"PRIMARY KEY (`userId`)" +
			") ENGINE=InnoDB",
	} {
		if _, err := s.pools.Main.ExecContext(ctx, table); err != nil {
			return err
		}
	}
	return nil
}

// WalletsOf is the wallets of the user named, by asset.
func (s *Store) WalletsOf(ctx context.Context, userID string) ([]Wallet, error) {
	rows, err := s.pools.Main.QueryContext(ctx,
		"SELECT userId, asset, balance FROM wallets WHERE userId = ? ORDER BY asset", userID)
	if err != nil {
		return nil, fmt.Errorf("store: reading the wallets: %w", err)
	}
	defer rows.Close()
	return readWallets(rows)
}

// readWallets reads whole rows of wallets from an open reading.
func readWallets(rows *sql.Rows) ([]Wallet, error) {
	var wallets []Wallet
	for rows.Next() {
		var wallet Wallet
		if err := rows.Scan(&wallet.UserID, &wallet.Asset, &wallet.Balance); err != nil {
			return nil, fmt.Errorf("store: reading a wallet: %w", err)
		}
		wallets = append(wallets, wallet)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store: reading the wallets: %w", err)
	}
	return wallets, nil
}

// LedgerOf is the user's ledger, of the asset named when it is not empty, newest first within the page asked for.
func (s *Store) LedgerOf(ctx context.Context, userID, asset string, limit, offset int) ([]LedgerEntry, error) {
	query := "SELECT id, userId, asset, amount, kind, reference, createdAt FROM ledger_entries WHERE userId = ?"
	values := []any{userID}
	if asset != "" {
		query += " AND asset = ?"
		values = append(values, asset)
	}
	query += " ORDER BY id DESC LIMIT ? OFFSET ?"
	values = append(values, limit, offset)
	rows, err := s.pools.Main.QueryContext(ctx, query, values...)
	if err != nil {
		return nil, fmt.Errorf("store: reading the ledger: %w", err)
	}
	defer rows.Close()
	var entries []LedgerEntry
	for rows.Next() {
		var entry LedgerEntry
		if err := rows.Scan(&entry.ID, &entry.UserID, &entry.Asset, &entry.Amount, &entry.Kind, &entry.Reference, &entry.CreatedAt); err != nil {
			return nil, fmt.Errorf("store: reading a ledger entry: %w", err)
		}
		entries = append(entries, entry)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store: reading the ledger: %w", err)
	}
	return entries, nil
}

// Credit adds the amount to the user's wallet of the asset and writes the ledger entry, in one transaction. The
// amount is signed as the ledger entry is to hold it.
func (s *Store) Credit(ctx context.Context, userID, asset string, amount int64, kind, reference string) error {
	return s.within(ctx, func(ctx context.Context, tx *sql.Tx) error {
		return credit(ctx, tx, userID, asset, amount, kind, reference)
	})
}

// credit is Credit inside a transaction already begun.
func credit(ctx context.Context, tx *sql.Tx, userID, asset string, amount int64, kind, reference string) error {
	if _, err := tx.ExecContext(ctx,
		"INSERT INTO wallets (userId, asset, balance) VALUES (?, ?, ?) "+
			"ON DUPLICATE KEY UPDATE balance = balance + VALUES(balance)", userID, asset, amount); err != nil {
		return fmt.Errorf("store: writing the wallet: %w", err)
	}
	return writeEntry(ctx, tx, userID, asset, amount, kind, reference)
}

// writeEntry appends one row to the ledger.
func writeEntry(ctx context.Context, tx *sql.Tx, userID, asset string, amount int64, kind, reference string) error {
	_, err := tx.ExecContext(ctx,
		"INSERT INTO ledger_entries (userId, asset, amount, kind, reference, createdAt) VALUES (?, ?, ?, ?, ?, ?)",
		userID, asset, amount, kind, reference, clock())
	if err != nil {
		return fmt.Errorf("store: writing the ledger entry: %w", err)
	}
	return nil
}

// debit takes the amount from the user's wallet of the asset when the balance covers it, and writes the ledger
// entry, in one transaction. It answers ErrNoWallet or ErrOverBalance when it takes nothing.
func (s *Store) debit(ctx context.Context, userID, asset string, amount int64, kind, reference string) error {
	return s.within(ctx, func(ctx context.Context, tx *sql.Tx) error {
		result, err := tx.ExecContext(ctx,
			"UPDATE wallets SET balance = balance - ? WHERE userId = ? AND asset = ? AND balance >= ?",
			amount, userID, asset, amount)
		if err != nil {
			return fmt.Errorf("store: taking from the wallet: %w", err)
		}
		taken, err := result.RowsAffected()
		if err != nil {
			return fmt.Errorf("store: taking from the wallet: %w", err)
		}
		if taken == 0 {
			var held bool
			err := tx.QueryRowContext(ctx,
				"SELECT EXISTS(SELECT 1 FROM wallets WHERE userId = ? AND asset = ?)", userID, asset).Scan(&held)
			if err != nil || !held {
				return ErrNoWallet
			}
			return ErrOverBalance
		}
		return writeEntry(ctx, tx, userID, asset, -amount, kind, reference)
	})
}

// Withdraw takes the amount of USD from the user's wallet, within the balance and the daily limit, and answers the
// wallets after. A user with no row of the daily limits is given the default; any other error of that reading
// refuses the withdrawal.
func (s *Store) Withdraw(ctx context.Context, userID string, amount int64) ([]Wallet, error) {
	limit, err := s.DailyLimit(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("store: reading the daily limit: %w", err)
	}
	if amount > limit {
		return nil, ErrOverLimit
	}
	if err := s.debit(ctx, userID, "USD", amount, KindWithdrawal, "withdraw"); err != nil {
		return nil, err
	}
	return s.WalletsOf(ctx, userID)
}

// DailyLimit is the user's daily limit of USD withdrawal. A user with no row is given the default, as no row is the
// table's own answer that the caller is not limited beyond it.
func (s *Store) DailyLimit(ctx context.Context, userID string) (int64, error) {
	var amount int64
	err := s.pools.Main.QueryRowContext(ctx,
		"SELECT amount FROM daily_limits WHERE userId = ?", userID).Scan(&amount)
	if errors.Is(err, sql.ErrNoRows) {
		return DefaultLimit, nil
	}
	return amount, err
}

// within runs what the store does in one transaction on the main pool.
func (s *Store) within(ctx context.Context, work func(ctx context.Context, tx *sql.Tx) error) error {
	tx, err := s.pools.Main.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("store: beginning a transaction: %w", err)
	}
	if err := work(ctx, tx); err != nil {
		_ = tx.Rollback()
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("store: committing: %w", err)
	}
	return nil
}

// LoadWallets empties the wallets and the ledger and writes the wallets given, each with the ledger entry that
// opens it. It answers how many wallets the table holds after.
func (s *Store) LoadWallets(ctx context.Context, wallets []Wallet) (int, error) {
	err := s.within(ctx, func(ctx context.Context, tx *sql.Tx) error {
		for _, empty := range []string{"DELETE FROM ledger_entries", "DELETE FROM wallets"} {
			if _, err := tx.ExecContext(ctx, empty); err != nil {
				return fmt.Errorf("store: emptying the wallets: %w", err)
			}
		}
		for _, wallet := range wallets {
			if err := credit(ctx, tx, wallet.UserID, wallet.Asset, wallet.Balance, KindSeed, "start"); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	return len(wallets), nil
}

// LoadLimits empties the daily limits and writes those given. It answers how many rows the table holds after.
func (s *Store) LoadLimits(ctx context.Context, limits map[string]int64) (int, error) {
	tx, err := s.pools.Main.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("store: writing the daily limits: %w", err)
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, "DELETE FROM daily_limits"); err != nil {
		return 0, fmt.Errorf("store: emptying the daily limits: %w", err)
	}
	for userID, amount := range limits {
		if _, err := tx.ExecContext(ctx,
			"INSERT INTO daily_limits (userId, amount) VALUES (?, ?)", userID, amount); err != nil {
			return 0, fmt.Errorf("store: writing the daily limits: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("store: writing the daily limits: %w", err)
	}
	return len(limits), nil
}
