package store

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
)

// An Order is a row of the orders table. The price is in cents and the quantity in the base asset's minor units.
type Order struct {
	ID         string
	Reference  string
	UserID     string
	Symbol     string
	Side       string // BUY or SELL
	Type       string // MARKET or LIMIT
	Status     string // OPEN, FILLED or CANCELLED
	LimitPrice int64
	Quantity   int64
	Memo       sql.NullString
	CreatedAt  sql.NullTime
	UpdatedAt  sql.NullTime
}

// The sides, types and statuses an order holds.
const (
	SideBuy  = "BUY"
	SideSell = "SELL"

	TypeMarket = "MARKET"
	TypeLimit  = "LIMIT"

	StatusOpen      = "OPEN"
	StatusFilled    = "FILLED"
	StatusCancelled = "CANCELLED"
)

// ErrNoOrder and ErrOrderNotOpen are answered when the order named is not there, or is there and no longer open.
var (
	ErrNoOrder       = errors.New("no order of the identifier")
	ErrOrderNotOpen  = errors.New("the order is not open")
	ErrAlreadyFilled = errors.New("the order is already filled on that tick")
)

// FeeRate is the part of a fill's proceeds the market keeps: a thousandth.
const FeeRate = 1000

// makeOrders makes the orders table when it is not there.
func (s *Store) makeOrders(ctx context.Context) error {
	_, err := s.pools.Main.ExecContext(ctx, ""+
		"CREATE TABLE IF NOT EXISTS `orders` ("+
		"`id` varchar(64) NOT NULL,"+
		"`reference` varchar(64) NOT NULL,"+
		"`userId` varchar(64) NOT NULL,"+
		"`symbol` varchar(16) NOT NULL,"+
		"`side` varchar(8) NOT NULL,"+
		"`type` varchar(8) NOT NULL,"+
		"`limitPrice` bigint NOT NULL,"+
		"`quantity` bigint NOT NULL,"+
		"`memo` varchar(140) NULL,"+
		"`status` varchar(16) NOT NULL,"+
		"`createdAt` datetime(3) NOT NULL,"+
		"`updatedAt` datetime(3) NOT NULL,"+
		"PRIMARY KEY (`id`),"+
		"UNIQUE KEY `the order's reference` (`reference`),"+
		"KEY `the orders of a market` (`symbol`, `status`),"+
		"KEY `the orders of a user` (`userId`, `createdAt`)"+
		") ENGINE=InnoDB")
	return err
}

// Order is the order of the identifier named.
func (s *Store) Order(ctx context.Context, id string) (Order, error) {
	var order Order
	err := s.pools.Main.QueryRowContext(ctx, orderColumns+" FROM orders WHERE id = ?", id).
		Scan(&order.ID, &order.Reference, &order.UserID, &order.Symbol, &order.Side, &order.Type,
			&order.LimitPrice, &order.Quantity, &order.Memo, &order.Status, &order.CreatedAt, &order.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return order, ErrNoOrder
	}
	if err != nil {
		return order, fmt.Errorf("store: reading the order: %w", err)
	}
	return order, nil
}

// ByReference is the order of the reference named.
func (s *Store) ByReference(ctx context.Context, reference string) (Order, error) {
	var order Order
	err := s.pools.Main.QueryRowContext(ctx, orderColumns+" FROM orders WHERE reference = ?", reference).
		Scan(&order.ID, &order.Reference, &order.UserID, &order.Symbol, &order.Side, &order.Type,
			&order.LimitPrice, &order.Quantity, &order.Memo, &order.Status, &order.CreatedAt, &order.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return order, ErrNoOrder
	}
	if err != nil {
		return order, fmt.Errorf("store: reading the order: %w", err)
	}
	return order, nil
}

// orderColumns is every column of the orders table, in the order a scan reads them.
const orderColumns = "SELECT id, reference, userId, symbol, side, type, limitPrice, quantity, memo, status, createdAt, updatedAt"

// AmongForUser is the user's orders among the identifiers named: one placeholder an identifier, the caller bound
// with them.
func (s *Store) AmongForUser(ctx context.Context, ids []string, userID string) ([]Order, error) {
	query := orderColumns + " FROM orders WHERE userId = ? AND id IN ("
	values := make([]any, 0, len(ids)+1)
	values = append(values, userID)
	for i, id := range ids {
		if i > 0 {
			query += ", "
		}
		query += "?"
		values = append(values, id)
	}
	query += ") ORDER BY createdAt"
	return s.readOrders(ctx, query, values...)
}

// OrdersOf is the user's orders, newest first.
func (s *Store) OrdersOf(ctx context.Context, userID string) ([]Order, error) {
	return s.readOrders(ctx, orderColumns+" FROM orders WHERE userId = ? ORDER BY createdAt DESC", userID)
}

// readOrders reads whole rows of orders from an open reading with the values given.
func (s *Store) readOrders(ctx context.Context, query string, values ...any) ([]Order, error) {
	rows, err := s.pools.Main.QueryContext(ctx, query, values...)
	if err != nil {
		return nil, fmt.Errorf("store: reading the orders: %w", err)
	}
	defer rows.Close()
	var orders []Order
	for rows.Next() {
		var order Order
		if err := rows.Scan(&order.ID, &order.Reference, &order.UserID, &order.Symbol, &order.Side, &order.Type,
			&order.LimitPrice, &order.Quantity, &order.Memo, &order.Status, &order.CreatedAt, &order.UpdatedAt); err != nil {
			return nil, fmt.Errorf("store: reading an order: %w", err)
		}
		orders = append(orders, order)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store: reading the orders: %w", err)
	}
	return orders, nil
}

// Place writes the order open and takes what it holds at once: a buy holds its cost in dollars, a sell holds its
// quantity of the base asset, within the balance. The cost is in cents.
func (s *Store) Place(ctx context.Context, order *Order, cost int64) error {
	order.ID = newID("o-")
	order.Reference = newID("r-")
	order.Status = StatusOpen
	return s.within(ctx, func(ctx context.Context, tx *sql.Tx) error {
		if order.Side == SideSell {
			if err := take(ctx, tx, order.UserID, order.Symbol, order.Quantity, KindHold, order.ID); err != nil {
				return err
			}
		} else if err := take(ctx, tx, order.UserID, "USD", cost, KindHold, order.ID); err != nil {
			return err
		}
		order.CreatedAt, order.UpdatedAt = stamp(), stamp()
		_, err := tx.ExecContext(ctx,
			"INSERT INTO orders (id, reference, userId, symbol, side, type, limitPrice, quantity, memo, status, createdAt, updatedAt) "+
				"VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)",
			order.ID, order.Reference, order.UserID, order.Symbol, order.Side, order.Type,
			order.LimitPrice, order.Quantity, order.Memo, order.Status, order.CreatedAt, order.UpdatedAt)
		if err != nil {
			return fmt.Errorf("store: writing the order: %w", err)
		}
		return nil
	})
}

// take is debit inside a transaction already begun.
func take(ctx context.Context, tx *sql.Tx, userID, asset string, amount int64, kind, reference string) error {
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
}

// SetMemo sets the memo of the order named and answers it after.
func (s *Store) SetMemo(ctx context.Context, id, memo string) (Order, error) {
	if _, err := s.pools.Main.ExecContext(ctx,
		"UPDATE orders SET memo = ?, updatedAt = ? WHERE id = ?", memo, stamp(), id); err != nil {
		return Order{}, fmt.Errorf("store: writing the memo: %w", err)
	}
	return s.Order(ctx, id)
}

// Save writes the order whole, by its identifier, and answers it after.
func (s *Store) Save(ctx context.Context, order Order) (Order, error) {
	_, err := s.pools.Main.ExecContext(ctx,
		"UPDATE orders SET userId = ?, symbol = ?, side = ?, type = ?, limitPrice = ?, quantity = ?, memo = ?, "+
			"status = ?, updatedAt = ? WHERE id = ?",
		order.UserID, order.Symbol, order.Side, order.Type, order.LimitPrice, order.Quantity, order.Memo,
		order.Status, stamp(), order.ID)
	if err != nil {
		return Order{}, fmt.Errorf("store: writing the order: %w", err)
	}
	return s.Order(ctx, order.ID)
}

// Cancel refunds what the open order holds, marks it cancelled and answers it after.
func (s *Store) Cancel(ctx context.Context, id string) (Order, error) {
	var cancelled Order
	err := s.within(ctx, func(ctx context.Context, tx *sql.Tx) error {
		order, err := readOrder(ctx, tx, "WHERE id = ?", id)
		if err != nil {
			return err
		}
		if order.Status != StatusOpen {
			return ErrOrderNotOpen
		}
		if order.Side == SideSell {
			err = credit(ctx, tx, order.UserID, order.Symbol, order.Quantity, KindRefund, order.ID)
		} else {
			err = credit(ctx, tx, order.UserID, "USD", Cost(order.LimitPrice, order.Quantity), KindRefund, order.ID)
		}
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx,
			"UPDATE orders SET status = ?, updatedAt = ? WHERE id = ?", StatusCancelled, stamp(), id); err != nil {
			return fmt.Errorf("store: cancelling the order: %w", err)
		}
		cancelled, err = readOrder(ctx, tx, "WHERE id = ?", id)
		return err
	})
	return cancelled, err
}

// FillLocked fills the order named on the tick named at the price named, in one transaction with the order read
// under a lock: a second caller of the same order waits, finds it no longer open and is refused.
func (s *Store) FillLocked(ctx context.Context, orderID, tickID string, price int64) (Order, error) {
	var filled Order
	err := s.within(ctx, func(ctx context.Context, tx *sql.Tx) error {
		order, err := readOrderLocked(ctx, tx, "WHERE id = ?", orderID)
		if err != nil {
			return err
		}
		if err := fillOrder(ctx, tx, order, tickID, price); err != nil {
			return err
		}
		filled, err = readOrder(ctx, tx, "WHERE id = ?", orderID)
		return err
	})
	return filled, err
}

// PayFill credits what the fill pays: a buy is delivered its quantity of the base asset, a sell its proceeds in
// dollars less the market's fee.
func (s *Store) PayFill(ctx context.Context, order Order, price int64) error {
	if order.Side == SideBuy {
		return s.Credit(ctx, order.UserID, order.Symbol, order.Quantity, KindFill, order.ID)
	}
	proceeds, fee := proceedsOf(price, order.Quantity)
	return s.within(ctx, func(ctx context.Context, tx *sql.Tx) error {
		if err := credit(ctx, tx, order.UserID, "USD", proceeds-fee, KindFill, order.ID); err != nil {
			return err
		}
		if fee > 0 {
			return writeEntry(ctx, tx, order.UserID, "USD", -fee, "fee", order.ID)
		}
		return nil
	})
}

// RecordFill writes the fill's trade and marks the order filled, as statements of their own. The table's unique key
// of order and tick refuses a repeat of the same fill.
func (s *Store) RecordFill(ctx context.Context, order Order, tickID string, price int64) error {
	if err := s.writeTrade(ctx, order, tickID, price); err != nil {
		return err
	}
	return s.setStatus(ctx, order.ID, StatusFilled)
}

// fillOrder is one fill inside a transaction already begun.
func fillOrder(ctx context.Context, tx *sql.Tx, order Order, tickID string, price int64) error {
	if order.Status != StatusOpen {
		return ErrOrderNotOpen
	}
	if order.Side == SideBuy {
		if err := credit(ctx, tx, order.UserID, order.Symbol, order.Quantity, KindFill, order.ID); err != nil {
			return err
		}
	} else {
		proceeds, fee := proceedsOf(price, order.Quantity)
		if err := credit(ctx, tx, order.UserID, "USD", proceeds-fee, KindFill, order.ID); err != nil {
			return err
		}
		if fee > 0 {
			if err := writeEntry(ctx, tx, order.UserID, "USD", -fee, "fee", order.ID); err != nil {
				return err
			}
		}
	}
	if err := insertTrade(ctx, tx, order, tickID, price); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx,
		"UPDATE orders SET status = ?, updatedAt = ? WHERE id = ?", StatusFilled, stamp(), order.ID); err != nil {
		return fmt.Errorf("store: filling the order: %w", err)
	}
	return nil
}

// setStatus sets the order's status.
func (s *Store) setStatus(ctx context.Context, id, status string) error {
	if _, err := s.pools.Main.ExecContext(ctx,
		"UPDATE orders SET status = ?, updatedAt = ? WHERE id = ?", status, stamp(), id); err != nil {
		return fmt.Errorf("store: writing the order's status: %w", err)
	}
	return nil
}

// writeTrade writes the order's trade on the tick named.
func (s *Store) writeTrade(ctx context.Context, order Order, tickID string, price int64) error {
	return s.within(ctx, func(ctx context.Context, tx *sql.Tx) error {
		return insertTrade(ctx, tx, order, tickID, price)
	})
}

// insertTrade writes one row of the trades table; the unique key of order and tick refuses a repeat.
func insertTrade(ctx context.Context, tx *sql.Tx, order Order, tickID string, price int64) error {
	_, fee := proceedsOf(price, order.Quantity)
	if order.Side == SideBuy {
		fee = 0
	}
	_, err := tx.ExecContext(ctx,
		"INSERT INTO trades (id, orderId, tickId, userId, symbol, side, price, quantity, fee, executedAt) "+
			"VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)",
		newID("t-"), order.ID, tickID, order.UserID, order.Symbol, order.Side, price, order.Quantity, fee, stamp())
	if err != nil {
		return fmt.Errorf("%w: %w", ErrAlreadyFilled, err)
	}
	return nil
}

// readOrder reads one order inside a transaction already begun, by the condition and its values.
func readOrder(ctx context.Context, tx *sql.Tx, where string, values ...any) (Order, error) {
	var order Order
	err := tx.QueryRowContext(ctx, orderColumns+" FROM orders "+where, values...).
		Scan(&order.ID, &order.Reference, &order.UserID, &order.Symbol, &order.Side, &order.Type,
			&order.LimitPrice, &order.Quantity, &order.Memo, &order.Status, &order.CreatedAt, &order.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return order, ErrNoOrder
	}
	if err != nil {
		return order, fmt.Errorf("store: reading the order: %w", err)
	}
	return order, nil
}

// readOrderLocked reads one order under a lock, inside a transaction already begun, by the condition and its values.
func readOrderLocked(ctx context.Context, tx *sql.Tx, where string, values ...any) (Order, error) {
	var order Order
	err := tx.QueryRowContext(ctx, orderColumns+" FROM orders "+where+" FOR UPDATE", values...).
		Scan(&order.ID, &order.Reference, &order.UserID, &order.Symbol, &order.Side, &order.Type,
			&order.LimitPrice, &order.Quantity, &order.Memo, &order.Status, &order.CreatedAt, &order.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return order, ErrNoOrder
	}
	if err != nil {
		return order, fmt.Errorf("store: reading the order: %w", err)
	}
	return order, nil
}

// Cost is what a buy of the quantity at the price holds, in cents: rounded up, so the market is never short.
func Cost(price int64, quantity int64) int64 {
	return (price*quantity + 1e8 - 1) / 1e8
}

// proceedsOf is what a sell of the quantity at the price is paid, in cents, and the market's fee on it: the
// proceeds rounded down, the fee a thousandth of them.
func proceedsOf(price int64, quantity int64) (proceeds, fee int64) {
	proceeds = price * quantity / 1e8
	return proceeds, proceeds / FeeRate
}

// stamp is the moment a written row is stamped with, as a nullable time.
func stamp() sql.NullTime {
	return sql.NullTime{Time: clock(), Valid: true}
}

// newID is a fresh identifier of the table it names: the prefix and eight random bytes.
func newID(prefix string) string {
	raw := make([]byte, 8)
	if _, err := rand.Read(raw); err != nil {
		panic("store: the identifiers of the lab: " + err.Error())
	}
	return prefix + hex.EncodeToString(raw)
}

// LoadOrders empties the orders and writes those given. It answers how many rows the table holds after.
func (s *Store) LoadOrders(ctx context.Context, orders []Order) (int, error) {
	tx, err := s.pools.Main.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("store: writing the orders: %w", err)
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, "DELETE FROM orders"); err != nil {
		return 0, fmt.Errorf("store: emptying the orders: %w", err)
	}
	for _, order := range orders {
		if _, err := tx.ExecContext(ctx,
			"INSERT INTO orders (id, reference, userId, symbol, side, type, limitPrice, quantity, memo, status, createdAt, updatedAt) "+
				"VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)",
			order.ID, order.Reference, order.UserID, order.Symbol, order.Side, order.Type,
			order.LimitPrice, order.Quantity, order.Memo, order.Status, order.CreatedAt, order.UpdatedAt); err != nil {
			return 0, fmt.Errorf("store: writing the orders: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("store: writing the orders: %w", err)
	}
	return len(orders), nil
}
