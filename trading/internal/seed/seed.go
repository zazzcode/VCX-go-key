// Package seed holds the fake data of the service's store: what every start and every reset loads. The values are
// the first lab's (VCX-nestjs), so that a request written for one lab finds the same data in the other.
package seed

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/zazzcode/VCX-go/internal/labdata"
	"github.com/zazzcode/VCX-go/trading/internal/reports"
	"github.com/zazzcode/VCX-go/trading/internal/store"
)

// sqlNullStart is the one moment every record of the fake data carries, as a row holds it.
func sqlNullStart() sql.NullTime {
	return sql.NullTime{Time: labdata.Start, Valid: true}
}

// centsOf is a decimal string of dollars as cents, as the store reads it.
func centsOf(decimal string) (int64, error) {
	return store.Minor(decimal, 2)
}

// markets is the fake data as the store holds it: the five markets of internal/labdata, each with the reference price
// it starts at and the one moment every record of the fake data carries.
func markets() ([]store.Market, error) {
	var records []store.Market
	for _, market := range labdata.Markets() {
		cents, err := store.Minor(market.ReferencePrice, 2)
		if err != nil {
			return nil, err
		}
		records = append(records, store.Market{
			Symbol: market.Symbol, BaseAsset: market.BaseAsset, QuoteAsset: market.QuoteAsset,
			ReferencePrice: cents, TickedAt: sqlNullStart(),
		})
	}
	return records, nil
}

// wallets is every user's wallets: the starting dollars of internal/labdata and every coin at zero.
func wallets() []store.Wallet {
	var records []store.Wallet
	for _, user := range labdata.Users() {
		if !user.Wallet {
			continue
		}
		records = append(records, store.Wallet{UserID: user.ID, Asset: "USD", Balance: user.StartingUSDCents})
		for _, market := range labdata.Markets() {
			records = append(records, store.Wallet{UserID: user.ID, Asset: market.BaseAsset, Balance: 0})
		}
	}
	return records
}

// limits is the daily limits of USD withdrawal: alice, bob and carol at 2,000.00; dave and erin hold no row.
func limits() map[string]int64 {
	return map[string]int64{"u-alice": 200_000, "u-bob": 200_000, "u-carol": 200_000}
}

// orders is two resting limit orders a market, from different users: a buy five per cent under the reference price
// and a sell five per cent over it, each a moment of its own after the one the records share. One order of the ten
// carries the plain note.
func orders() ([]store.Order, error) {
	var records []store.Order
	for i, market := range labdata.Markets() {
		cents, err := store.Minor(market.ReferencePrice, 2)
		if err != nil {
			return nil, err
		}
		for j, rest := range []struct {
			user  string
			side  string
			shift int64
		}{{"u-alice", store.SideBuy, 95}, {"u-bob", store.SideSell, 105}} {
			var memo sql.NullString
			if i == 0 && j == 1 {
				memo = sql.NullString{String: "standing order", Valid: true}
			}
			at := sql.NullTime{Time: labdata.Start.Add(time.Duration(i*2+j) * time.Second), Valid: true}
			records = append(records, store.Order{
				ID: fmt.Sprintf("o-%d-%d", i+1, j+1), Reference: fmt.Sprintf("ref-%d-%d", i+1, j+1),
				UserID: rest.user, Symbol: market.Symbol, Side: rest.side, Type: store.TypeLimit,
				LimitPrice: cents * rest.shift / 100, Quantity: 50_000_000, Memo: memo,
				Status: store.StatusOpen, CreatedAt: at, UpdatedAt: at,
			})
		}
	}
	return records, nil
}

// trades is three trades a market, from different users, within two per cent of the reference price, each with its
// fee of a thousandth of what it paid.
func trades() ([]store.Trade, error) {
	users := []string{"u-alice", "u-bob", "u-carol"}
	var records []store.Trade
	for i, market := range labdata.Markets() {
		cents, err := store.Minor(market.ReferencePrice, 2)
		if err != nil {
			return nil, err
		}
		for j, shift := range []int64{98, 100, 102} {
			price := cents * shift / 100
			records = append(records, store.Trade{
				ID: fmt.Sprintf("t-%d-%d", i+1, j+1), OrderID: fmt.Sprintf("of-%d-%d", i+1, j+1),
				TickID: fmt.Sprintf("k-%d-%d", i+1, j+1), UserID: users[j], Symbol: market.Symbol,
				Side: store.SideBuy, Price: price, Quantity: 50_000_000, Fee: price / 2_000,
				ExecutedAt: sqlNullStart(),
			})
		}
	}
	return records, nil
}

// reportsRows is one report a user, of their trades, with the file the row names.
func reportsRows() ([]store.Report, map[string][]byte) {
	var rows []store.Report
	files := map[string][]byte{}
	for _, user := range labdata.Users() {
		if !user.Wallet {
			continue
		}
		name := fmt.Sprintf("trades-%s.csv", user.ID)
		rows = append(rows, store.Report{
			ID: fmt.Sprintf("rep-%s", user.ID), UserID: user.ID, Kind: "trades",
			StoredName: name, CreatedAt: sqlNullStart(),
		})
		files[name] = []byte("id,symbol,side,price,quantity,fee\n" +
			"t-1-1,BTC-USD,BUY,65000.00,0.50000000,3.25\n" +
			"the trades of " + user.ID + ", as the lab starts\n")
	}
	return rows, files
}

// Put empties the store's tables and loads the fake data, and stores the report files under the run's reports
// directory. It answers how many records the store holds again.
func Put(ctx context.Context, s *store.Store, files *reports.Files) (int, error) {
	marketsRows, err := markets()
	if err != nil {
		return 0, fmt.Errorf("the fake data: %w", err)
	}
	ordersRows, err := orders()
	if err != nil {
		return 0, fmt.Errorf("the fake data: %w", err)
	}
	tradesRows, err := trades()
	if err != nil {
		return 0, fmt.Errorf("the fake data: %w", err)
	}
	reportRows, reportFiles := reportsRows()
	loaded := 0
	for _, load := range []struct {
		name string
		work func() (int, error)
	}{
		{"markets", func() (int, error) { return s.LoadMarkets(ctx, marketsRows) }},
		{"wallets", func() (int, error) { return s.LoadWallets(ctx, wallets()) }},
		{"daily limits", func() (int, error) { return s.LoadLimits(ctx, limits()) }},
		{"orders", func() (int, error) { return s.LoadOrders(ctx, ordersRows) }},
		{"trades", func() (int, error) { return s.LoadTrades(ctx, tradesRows) }},
		{"reports", func() (int, error) { return s.LoadReports(ctx, reportRows) }},
	} {
		n, err := load.work()
		if err != nil {
			return 0, fmt.Errorf("the fake data, %s: %w", load.name, err)
		}
		loaded += n
	}
	for name, content := range reportFiles {
		if err := files.Write(name, content); err != nil {
			return 0, fmt.Errorf("the fake data, the report %s: %w", name, err)
		}
	}
	return loaded, nil
}
