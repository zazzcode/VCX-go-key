package store

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// A Trade is a row of the trades table: one fill of an order on a tick. The price and the fee are in cents and the
// quantity in the base asset's minor units.
type Trade struct {
	ID         string
	OrderID    string
	TickID     string
	UserID     string
	Symbol     string
	Side       string
	Price      int64
	Quantity   int64
	Fee        int64
	ExecutedAt sql.NullTime
}

// A TradeRow is the trades table as the ORM reads it, a column a field.
type TradeRow struct {
	ID         string    `gorm:"column:id;primaryKey"`
	OrderID    string    `gorm:"column:orderId"`
	TickID     string    `gorm:"column:tickId"`
	UserID     string    `gorm:"column:userId"`
	Symbol     string    `gorm:"column:symbol"`
	Side       string    `gorm:"column:side"`
	Price      int64     `gorm:"column:price"`
	Quantity   int64     `gorm:"column:quantity"`
	Fee        int64     `gorm:"column:fee"`
	ExecutedAt time.Time `gorm:"column:executedAt"`
}

// TableName is the table the rows live in.
func (TradeRow) TableName() string { return "trades" }

// TradesOf is rows of the ORM's reading as the store holds them.
func TradesOf(rows []TradeRow) []Trade {
	trades := make([]Trade, len(rows))
	for i, row := range rows {
		trades[i] = Trade{
			ID: row.ID, OrderID: row.OrderID, TickID: row.TickID, UserID: row.UserID, Symbol: row.Symbol,
			Side: row.Side, Price: row.Price, Quantity: row.Quantity, Fee: row.Fee,
			ExecutedAt: sql.NullTime{Time: row.ExecutedAt, Valid: !row.ExecutedAt.IsZero()},
		}
	}
	return trades
}

// RowsOf is the store's trades as the ORM reads them.
func RowsOf(trades []Trade) []TradeRow {
	rows := make([]TradeRow, len(trades))
	for i, trade := range trades {
		rows[i] = TradeRow{
			ID: trade.ID, OrderID: trade.OrderID, TickID: trade.TickID, UserID: trade.UserID, Symbol: trade.Symbol,
			Side: trade.Side, Price: trade.Price, Quantity: trade.Quantity, Fee: trade.Fee,
			ExecutedAt: trade.ExecutedAt.Time,
		}
	}
	return rows
}

// makeTrades makes the trades table when it is not there.
func (s *Store) makeTrades(ctx context.Context) error {
	_, err := s.pools.Main.ExecContext(ctx, ""+
		"CREATE TABLE IF NOT EXISTS `trades` ("+
		"`id` varchar(64) NOT NULL,"+
		"`orderId` varchar(64) NOT NULL,"+
		"`tickId` varchar(64) NOT NULL,"+
		"`userId` varchar(64) NOT NULL,"+
		"`symbol` varchar(16) NOT NULL,"+
		"`side` varchar(8) NOT NULL,"+
		"`price` bigint NOT NULL,"+
		"`quantity` bigint NOT NULL,"+
		"`fee` bigint NOT NULL,"+
		"`executedAt` datetime(3) NOT NULL,"+
		"PRIMARY KEY (`id`),"+
		"UNIQUE KEY `a fill an order on a tick` (`orderId`, `tickId`),"+
		"KEY `the trades of a market` (`symbol`, `executedAt`)"+
		") ENGINE=InnoDB")
	return err
}

// tradeColumns is every column of the trades table, in the order a scan reads them.
const tradeColumns = "SELECT id, orderId, tickId, userId, symbol, side, price, quantity, fee, executedAt"

// TradesOfUser is the user's trades, of the market named when it is not empty, oldest first.
func (s *Store) TradesOfUser(ctx context.Context, userID, symbol string) ([]Trade, error) {
	query := tradeColumns + " FROM trades WHERE userId = ?"
	values := []any{userID}
	if symbol != "" {
		query += " AND symbol = ?"
		values = append(values, symbol)
	}
	query += " ORDER BY executedAt"
	return s.readTrades(ctx, query, values...)
}

// readTrades reads whole rows of trades from an open reading with the values given.
func (s *Store) readTrades(ctx context.Context, query string, values ...any) ([]Trade, error) {
	rows, err := s.pools.Main.QueryContext(ctx, query, values...)
	if err != nil {
		return nil, fmt.Errorf("store: reading the trades: %w", err)
	}
	defer rows.Close()
	var trades []Trade
	for rows.Next() {
		var trade Trade
		if err := rows.Scan(&trade.ID, &trade.OrderID, &trade.TickID, &trade.UserID, &trade.Symbol, &trade.Side,
			&trade.Price, &trade.Quantity, &trade.Fee, &trade.ExecutedAt); err != nil {
			return nil, fmt.Errorf("store: reading a trade: %w", err)
		}
		trades = append(trades, trade)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store: reading the trades: %w", err)
	}
	return trades, nil
}

// LoadTrades empties the trades and writes those given. It answers how many rows the table holds after.
func (s *Store) LoadTrades(ctx context.Context, trades []Trade) (int, error) {
	tx, err := s.pools.Main.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("store: writing the trades: %w", err)
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, "DELETE FROM trades"); err != nil {
		return 0, fmt.Errorf("store: emptying the trades: %w", err)
	}
	for _, trade := range trades {
		if _, err := tx.ExecContext(ctx,
			"INSERT INTO trades (id, orderId, tickId, userId, symbol, side, price, quantity, fee, executedAt) "+
				"VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)",
			trade.ID, trade.OrderID, trade.TickID, trade.UserID, trade.Symbol, trade.Side,
			trade.Price, trade.Quantity, trade.Fee, trade.ExecutedAt); err != nil {
			return 0, fmt.Errorf("store: writing the trades: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("store: writing the trades: %w", err)
	}
	return len(trades), nil
}
