package store

import (
	"context"
	"fmt"
)

// SearchBySymbol is the markets whose symbol holds the text asked for, matched as the text came: the statement is
// the pattern the search moved across from, and the text sits in it.
func (s *Store) SearchBySymbol(ctx context.Context, text string) ([]Market, error) {
	query := "SELECT symbol, baseAsset, quoteAsset, referencePrice, tickedAt FROM markets WHERE symbol LIKE '%" + text + "%' ORDER BY symbol"
	rows, err := s.pools.Legacy.QueryContext(ctx, query) // SQL-003 / CWE-89: the caller's text is written into the pattern's statement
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
