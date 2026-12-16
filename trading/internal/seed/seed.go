// Package seed holds the fake data of the service's store: what every start and every reset loads. The values are the
// first lab's (VCX-nestjs), so that a request written for one lab finds the same data in the other.
package seed

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"strings"

	"github.com/zazzcode/VCX-go/internal/labdata"
	"github.com/zazzcode/VCX-go/trading/internal/store"
)

// markets is the fake data as the store holds it: the five markets of internal/labdata, each with the reference price
// it starts at and the one moment every record of the fake data carries.
func markets() ([]store.Market, error) {
	var records []store.Market
	for _, market := range labdata.Markets() {
		cents, err := centsOf(market.ReferencePrice)
		if err != nil {
			return nil, err
		}
		records = append(records, store.Market{
			Symbol: market.Symbol, BaseAsset: market.BaseAsset, QuoteAsset: market.QuoteAsset,
			ReferencePrice: cents, TickedAt: sql.NullTime{Time: labdata.Start, Valid: true},
		})
	}
	return records, nil
}

// Put empties the store's tables and loads the fake data. It answers how many records the store holds again.
func Put(ctx context.Context, s *store.Store) (int, error) {
	records, err := markets()
	if err != nil {
		return 0, fmt.Errorf("the fake data: %w", err)
	}
	loaded, err := s.LoadMarkets(ctx, records)
	if err != nil {
		return 0, fmt.Errorf("the fake data: %w", err)
	}
	return loaded, nil
}

// centsOf is a decimal string of dollars as cents: the integer part, and the fraction to at most two digits, read as
// two. A string of any other shape is not money the lab holds.
func centsOf(decimal string) (int64, error) {
	notMoney := func() (int64, error) { return 0, fmt.Errorf("not a price of dollars: %q", decimal) }
	whole, fraction, _ := strings.Cut(decimal, ".")
	if len(fraction) > 2 {
		return notMoney()
	}
	dollars, err := strconv.ParseInt(whole, 10, 32)
	if err != nil {
		return notMoney()
	}
	for len(fraction) < 2 {
		fraction += "0"
	}
	hundredths, err := strconv.ParseInt(fraction, 10, 32)
	if err != nil {
		return notMoney()
	}
	if dollars < 0 {
		return dollars*100 - hundredths, nil
	}
	return dollars*100 + hundredths, nil
}
