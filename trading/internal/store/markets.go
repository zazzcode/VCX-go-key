package store

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
)

// A Market is a row of the markets table. The price is in cents: dollars are the quote asset of every market, as in
// the first lab. The moment is absent for a market no tick has moved.
type Market struct {
	Symbol         string
	BaseAsset      string
	QuoteAsset     string
	ReferencePrice int64
	TickedAt       sql.NullTime
}

// makeTables makes the tables the store reads and writes when they are not there: the markets table, as the first
// lab's entity has it.
func (s *Store) makeTables(ctx context.Context) error {
	_, err := s.pools.Main.ExecContext(ctx, ""+
		"CREATE TABLE IF NOT EXISTS `markets` ("+
		"`symbol` varchar(16) NOT NULL,"+
		"`baseAsset` varchar(8) NOT NULL,"+
		"`quoteAsset` varchar(8) NOT NULL,"+
		"`referencePrice` bigint NOT NULL,"+
		"`tickedAt` datetime(3) NULL,"+
		"PRIMARY KEY (`symbol`)"+
		") ENGINE=InnoDB")
	return err
}

// List is the markets by symbol; those whose symbol holds the text, when the text is not empty.
func (s *Store) List(ctx context.Context, text string) ([]Market, error) {
	query := "SELECT symbol, baseAsset, quoteAsset, referencePrice, tickedAt FROM markets"
	var values []any
	if text != "" {
		query += " WHERE symbol LIKE ?"
		values = append(values, "%"+likeText(text)+"%")
	}
	query += " ORDER BY symbol"
	rows, err := s.pools.Main.QueryContext(ctx, query, values...)
	if err != nil {
		return nil, fmt.Errorf("store: reading the markets: %w", err)
	}
	defer rows.Close()
	var markets []Market
	for rows.Next() {
		var market Market
		if err := rows.Scan(&market.Symbol, &market.BaseAsset, &market.QuoteAsset, &market.ReferencePrice, &market.TickedAt); err != nil {
			return nil, fmt.Errorf("store: reading a market: %w", err)
		}
		markets = append(markets, market)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store: reading the markets: %w", err)
	}
	return markets, nil
}

// likeText is the text as the pattern of a LIKE holds it: each character that is a wildcard of the pattern is
// escaped, so that it matches itself.
func likeText(text string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(text)
}

// LoadMarkets empties the markets table and writes the markets given, in one transaction: what every start and every
// reset does. It answers how many rows the table holds after it.
func (s *Store) LoadMarkets(ctx context.Context, markets []Market) (int, error) {
	tx, err := s.pools.Main.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("store: writing the markets: %w", err)
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, "DELETE FROM markets"); err != nil {
		return 0, fmt.Errorf("store: emptying the markets: %w", err)
	}
	if len(markets) > 0 {
		query := "INSERT INTO markets (symbol, baseAsset, quoteAsset, referencePrice, tickedAt) VALUES "
		values := make([]any, 0, 5*len(markets))
		for i, market := range markets {
			if i > 0 {
				query += ", "
			}
			query += "(?, ?, ?, ?, ?)"
			values = append(values, market.Symbol, market.BaseAsset, market.QuoteAsset, market.ReferencePrice, market.TickedAt)
		}
		if _, err := tx.ExecContext(ctx, query, values...); err != nil {
			return 0, fmt.Errorf("store: writing the markets: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("store: writing the markets: %w", err)
	}
	return len(markets), nil
}
