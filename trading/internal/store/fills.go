package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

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
