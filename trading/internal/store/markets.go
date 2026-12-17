package store

import (
	"context"
	"database/sql"
	"errors"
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

// makeTables makes the tables the store reads and writes when they are not there, a maker a table.
func (s *Store) makeTables(ctx context.Context) error {
	for _, make := range []func(context.Context) error{
		s.makeMarkets, s.makeWallets, s.makeOrders, s.makeTrades, s.makeTicks, s.makeReports,
	} {
		if err := make(ctx); err != nil {
			return err
		}
	}
	return nil
}

// makeMarkets makes the markets table when it is not there.
func (s *Store) makeMarkets(ctx context.Context) error {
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

// makeTicks makes the price ticks table when it is not there.
func (s *Store) makeTicks(ctx context.Context) error {
	_, err := s.pools.Main.ExecContext(ctx, ""+
		"CREATE TABLE IF NOT EXISTS `price_ticks` ("+
		"`id` varchar(64) NOT NULL,"+
		"`symbol` varchar(16) NOT NULL,"+
		"`previousPrice` bigint NOT NULL,"+
		"`newPrice` bigint NOT NULL,"+
		"`createdAt` datetime(3) NOT NULL,"+
		"PRIMARY KEY (`id`),"+
		"KEY `the ticks by their moment` (`createdAt`)"+
		") ENGINE=InnoDB")
	return err
}

// ByAssets is the markets whose base or quote asset is one of those named, by symbol.
func (s *Store) ByAssets(ctx context.Context, assets []string) ([]Market, error) {
	query := "SELECT symbol, baseAsset, quoteAsset, referencePrice, tickedAt FROM markets WHERE baseAsset IN ("
	values := make([]any, 0, 2*len(assets))
	for i, asset := range assets {
		if i > 0 {
			query += ", "
		}
		query += "?"
		values = append(values, asset)
	}
	query += ") OR quoteAsset IN ("
	for i, asset := range assets {
		if i > 0 {
			query += ", "
		}
		query += "?"
		values = append(values, asset)
	}
	query += ") ORDER BY symbol"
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

// Settlement is the price the market's last trade settled at: the statement prepared once, the symbol given to the
// query and not written into it. A market no trade has made settles at its reference price.
func (s *Store) Settlement(ctx context.Context, symbol string) (int64, error) {
	statement, err := s.pools.Main.PrepareContext(ctx,
		"SELECT price FROM trades WHERE symbol = ? ORDER BY executedAt DESC, id LIMIT 1")
	if err != nil {
		return 0, fmt.Errorf("store: reading the settlement price: %w", err)
	}
	defer statement.Close()
	var price int64
	err = statement.QueryRowContext(ctx, symbol).Scan(&price)
	if errors.Is(err, sql.ErrNoRows) {
		market, err := s.one(ctx, symbol)
		if err != nil {
			return 0, err
		}
		return market.ReferencePrice, nil
	}
	if err != nil {
		return 0, fmt.Errorf("store: reading the settlement price: %w", err)
	}
	return price, nil
}

// Highest is the highest price a trade of the market made, bound; a market no trade has made answers its reference
// price.
func (s *Store) Highest(ctx context.Context, symbol string) (int64, error) {
	var price sql.NullInt64
	err := s.pools.Main.QueryRowContext(ctx,
		"SELECT MAX(price) FROM trades WHERE symbol = ?", symbol).Scan(&price)
	if err != nil {
		return 0, fmt.Errorf("store: reading the high price: %w", err)
	}
	if !price.Valid {
		market, err := s.one(ctx, symbol)
		if err != nil {
			return 0, err
		}
		return market.ReferencePrice, nil
	}
	return price.Int64, nil
}

// one is the market of the symbol named.
func (s *Store) one(ctx context.Context, symbol string) (Market, error) {
	var market Market
	err := s.pools.Main.QueryRowContext(ctx,
		"SELECT symbol, baseAsset, quoteAsset, referencePrice, tickedAt FROM markets WHERE symbol = ?", symbol).
		Scan(&market.Symbol, &market.BaseAsset, &market.QuoteAsset, &market.ReferencePrice, &market.TickedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return market, fmt.Errorf("store: no market %s", symbol)
	}
	if err != nil {
		return market, fmt.Errorf("store: reading the market: %w", err)
	}
	return market, nil
}

// SetReference writes where the price of the market named stands and stamps the moment, answering the market after.
func (s *Store) SetReference(ctx context.Context, symbol string, price int64) (Market, error) {
	if _, err := s.pools.Main.ExecContext(ctx,
		"UPDATE markets SET referencePrice = ?, tickedAt = ? WHERE symbol = ?", price, stamp(), symbol); err != nil {
		return Market{}, fmt.Errorf("store: writing the reference price: %w", err)
	}
	return s.one(ctx, symbol)
}

// Tick moves every market by one tick of its own size, in one transaction with every market read under a lock: each
// price rises by a four-hundredth of itself, at the least one cent, and each move is recorded as a tick. It answers
// the markets after.
func (s *Store) Tick(ctx context.Context) ([]Market, error) {
	var markets []Market
	err := s.within(ctx, func(ctx context.Context, tx *sql.Tx) error {
		rows, err := tx.QueryContext(ctx,
			"SELECT symbol, baseAsset, quoteAsset, referencePrice, tickedAt FROM markets ORDER BY symbol FOR UPDATE")
		if err != nil {
			return fmt.Errorf("store: reading the markets: %w", err)
		}
		var locked []Market
		for rows.Next() {
			var market Market
			if err := rows.Scan(&market.Symbol, &market.BaseAsset, &market.QuoteAsset, &market.ReferencePrice, &market.TickedAt); err != nil {
				rows.Close()
				return fmt.Errorf("store: reading a market: %w", err)
			}
			locked = append(locked, market)
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return fmt.Errorf("store: reading the markets: %w", err)
		}
		rows.Close()
		now := stamp()
		for _, market := range locked {
			step := market.ReferencePrice / 400
			if step < 1 {
				step = 1
			}
			if _, err := tx.ExecContext(ctx,
				"UPDATE markets SET referencePrice = ?, tickedAt = ? WHERE symbol = ?",
				market.ReferencePrice+step, now, market.Symbol); err != nil {
				return fmt.Errorf("store: ticking the markets: %w", err)
			}
			if _, err := tx.ExecContext(ctx,
				"INSERT INTO price_ticks (id, symbol, previousPrice, newPrice, createdAt) VALUES (?, ?, ?, ?, ?)",
				newID("k-"), market.Symbol, market.ReferencePrice, market.ReferencePrice+step, now); err != nil {
				return fmt.Errorf("store: writing the tick: %w", err)
			}
			market.ReferencePrice += step
			market.TickedAt = now
			markets = append(markets, market)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return markets, nil
}

// TickPrice is the new price the tick named moved its market to.
func (s *Store) TickPrice(ctx context.Context, tickID string) (string, int64, error) {
	var symbol string
	var price int64
	err := s.pools.Main.QueryRowContext(ctx,
		"SELECT symbol, newPrice FROM price_ticks WHERE id = ?", tickID).Scan(&symbol, &price)
	if errors.Is(err, sql.ErrNoRows) {
		return "", 0, fmt.Errorf("store: no tick %s", tickID)
	}
	if err != nil {
		return "", 0, fmt.Errorf("store: reading the tick: %w", err)
	}
	return symbol, price, nil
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
