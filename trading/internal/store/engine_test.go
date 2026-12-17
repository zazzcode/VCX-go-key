//go:build integration

package store

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/zazzcode/VCX-go/internal/labnet"
	"github.com/zazzcode/VCX-go/internal/labtest"
	"github.com/zazzcode/VCX-go/internal/launcher"
)

// opened is the store over the engine a test of this file starts alone: the engine, the two pools and the tables,
// all stopped and removed at the test's end, the test's temporary folder proven empty after.
func opened(t *testing.T) *Store {
	t.Helper()
	folder := labtest.OwnFolder(t)
	labtest.HoldsNothing(t, folder, "before the start")
	dir, err := os.MkdirTemp("", "vcx-")
	if err != nil {
		t.Fatal(err)
	}
	run, err := launcher.Begin(t.Context(), launcher.Options{Dir: dir})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if err := run.Stop(ctx); err != nil {
			t.Errorf("stopping the engine: %v", err)
		}
		os.RemoveAll(dir)
		labtest.HoldsNothing(t, folder, "after the stop")
	})
	engines, err := run.Engines(t.Context(), launcher.MySQL)
	if err != nil {
		t.Fatal(err)
	}
	origins, err := labnet.OriginsOf(engines[0].Addr)
	if err != nil {
		t.Fatal(err)
	}
	s, err := Open(t.Context(), engines[0].Addr, labnet.NewRecorder().Dialer(origins...))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := s.Close(ctx); err != nil {
		t.Fatalf("closing the store of the start: %v", err)
	}
	s, err = Open(t.Context(), engines[0].Addr, labnet.NewRecorder().Dialer(origins...))
	if err != nil {
		t.Fatalf("Open again: %v", err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := s.Close(ctx); err != nil {
			t.Errorf("closing the store: %v", err)
		}
	})
	return s
}

// TestTheStoreMakesItsEightTables: the store of a fresh engine makes the eight tables of its schema, and every
// statement the store answers with reaches both pools.
func TestTheStoreMakesItsEightTables(t *testing.T) {
	s := opened(t)
	rows, err := s.pools.Main.QueryContext(t.Context(),
		"SELECT table_name FROM information_schema.tables WHERE table_schema = ? ORDER BY table_name", database)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var made []string
	for rows.Next() {
		var table string
		if err := rows.Scan(&table); err != nil {
			t.Fatal(err)
		}
		made = append(made, table)
	}
	want := []string{"daily_limits", "ledger_entries", "markets", "orders", "price_ticks", "reports", "trades", "wallets"}
	if len(made) != len(want) {
		t.Fatalf("the store made %v, and not the eight tables %v", made, want)
	}
	for i, table := range made {
		if table != want[i] {
			t.Errorf("table %d is %s, and not %s", i, table, want[i])
		}
	}
}

// TestWalletsAreCreditedTakenAndLimited: a load opens a wallet with its ledger entry; a credit and a withdrawal
// write theirs; a withdrawal over the daily limit or the balance is refused and takes nothing; a user with no row
// of the daily limits is given the default.
func TestWalletsAreCreditedTakenAndLimited(t *testing.T) {
	s := opened(t)
	loaded, err := s.LoadWallets(t.Context(), []Wallet{
		{UserID: "u-alice", Asset: "USD", Balance: 1_000_000},
		{UserID: "u-alice", Asset: "BTC", Balance: 0},
		{UserID: "u-erin", Asset: "USD", Balance: 50_000},
	})
	if err != nil || loaded != 3 {
		t.Fatalf("LoadWallets: %d, %v", loaded, err)
	}
	if _, err := s.LoadLimits(t.Context(), map[string]int64{"u-alice": 2_000_000}); err != nil {
		t.Fatal(err)
	}
	alice, err := s.WalletsOf(t.Context(), "u-alice")
	if err != nil || len(alice) != 2 || alice[0].Asset != "BTC" || alice[0].Balance != 0 || alice[1].Balance != 1_000_000 {
		t.Fatalf("the wallets after the load: %v, %v", alice, err)
	}
	if err := s.Credit(t.Context(), "u-alice", "USD", 500, KindDeposit, "test"); err != nil {
		t.Fatal(err)
	}
	alice, _ = s.WalletsOf(t.Context(), "u-alice")
	if alice[1].Balance != 1_000_500 {
		t.Fatalf("the credit: %v", alice)
	}
	after, err := s.Withdraw(t.Context(), "u-alice", 100_000)
	if err != nil || after[1].Balance != 900_500 {
		t.Fatalf("the withdrawal: %v, %v", after, err)
	}
	if _, err := s.Withdraw(t.Context(), "u-alice", 1_500_000); err != ErrOverBalance {
		t.Fatalf("a withdrawal over the balance answered %v, and not the refusal", err)
	}
	if _, err := s.Withdraw(t.Context(), "u-erin", 400_000); err != ErrOverLimit {
		t.Fatalf("a withdrawal over the default limit answered %v, and not the refusal", err)
	}
	if limit, err := s.DailyLimit(t.Context(), "u-erin"); err != nil || limit != DefaultLimit {
		t.Fatalf("erin's limit, with no row: %d, %v", limit, err)
	}
	entries, err := s.LedgerOf(t.Context(), "u-alice", "", 100, 0)
	if err != nil || len(entries) != 4 {
		t.Fatalf("the ledger of alice holds %d entries, %v; four were written", len(entries), err)
	}
	erin, err := s.WalletsOf(t.Context(), "u-erin")
	if err != nil || len(erin) != 1 || erin[0].Balance != 50_000 {
		t.Fatalf("erin's wallet after the refused withdrawal: %v, %v", erin, err)
	}
}

// TestOrdersArePlacedFilledAndCancelled: a buy holds its cost and a refund returns it; a fill credits and marks the
// order, and the unique key of order and tick refuses the same fill again.
func TestOrdersArePlacedFilledAndCancelled(t *testing.T) {
	s := opened(t)
	if _, err := s.LoadMarkets(t.Context(), []Market{
		{Symbol: "BTC-USD", BaseAsset: "BTC", QuoteAsset: "USD", ReferencePrice: 6_500_000, TickedAt: stamp()},
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.LoadWallets(t.Context(), []Wallet{
		{UserID: "u-bob", Asset: "USD", Balance: 6_500_000}, {UserID: "u-bob", Asset: "BTC", Balance: 0},
	}); err != nil {
		t.Fatal(err)
	}
	order := &Order{UserID: "u-bob", Symbol: "BTC-USD", Side: SideBuy, Type: TypeLimit,
		LimitPrice: 6_500_000, Quantity: 100_000_000}
	if err := s.Place(t.Context(), order, Cost(order.LimitPrice, order.Quantity)); err != nil {
		t.Fatalf("Place: %v", err)
	}
	wallets, _ := s.WalletsOf(t.Context(), "u-bob")
	if wallets[0].Balance != 0 || wallets[1].Balance != 0 {
		t.Fatalf("the placed buy did not hold its cost: %v", wallets)
	}
	read, err := s.Order(t.Context(), order.ID)
	if err != nil || read.Status != StatusOpen || read.Reference == "" {
		t.Fatalf("the placed order reads back %v, %v", read, err)
	}
	among, err := s.AmongForUser(t.Context(), []string{order.ID, "o-none"}, "u-bob")
	if err != nil || len(among) != 1 || among[0].ID != order.ID {
		t.Fatalf("AmongForUser: %v, %v", among, err)
	}
	if _, err := s.AmongForUser(t.Context(), []string{order.ID}, "u-alice"); err != nil || len(among) != 1 {
		t.Fatalf("AmongForUser of another user: %v, %v", among, err)
	}
	if memo, err := s.SetMemo(t.Context(), order.ID, "zazzles-lab-marker"); err != nil || !memo.Memo.Valid || memo.Memo.String != "zazzles-lab-marker" {
		t.Fatalf("SetMemo: %v, %v", memo, err)
	}
	filled, err := s.FillLocked(t.Context(), order.ID, "k-first", order.LimitPrice)
	if err != nil || filled.Status != StatusFilled {
		t.Fatalf("FillLocked: %v, %v", filled, err)
	}
	wallets, _ = s.WalletsOf(t.Context(), "u-bob")
	if wallets[1].Balance != 100_000_000 {
		t.Fatalf("the filled buy did not deliver the coin: %v", wallets)
	}
	if _, err := s.FillLocked(t.Context(), order.ID, "k-first", order.LimitPrice); err == nil {
		t.Fatal("the same fill on the same tick answered no refusal")
	}
	trades, err := s.TradesOfUser(t.Context(), "u-bob", "BTC-USD")
	if err != nil || len(trades) != 1 || trades[0].TickID != "k-first" || trades[0].Quantity != 100_000_000 {
		t.Fatalf("the fill's trade: %v, %v", trades, err)
	}
	sell := &Order{UserID: "u-bob", Symbol: "BTC-USD", Side: SideSell, Type: TypeLimit,
		LimitPrice: 6_500_000, Quantity: 50_000_000}
	if err := s.Place(t.Context(), sell, 0); err != nil {
		t.Fatalf("Place of the sell: %v", err)
	}
	cancelled, err := s.Cancel(t.Context(), sell.ID)
	if err != nil || cancelled.Status != StatusCancelled {
		t.Fatalf("Cancel: %v, %v", cancelled, err)
	}
	wallets, _ = s.WalletsOf(t.Context(), "u-bob")
	if wallets[1].Balance != 100_000_000 {
		t.Fatalf("the cancelled sell did not refund the coin: %v", wallets)
	}
}

// TestMarketsSettleTickAndReport: the settlement and the high price read the trades bound; a written reference
// price answers the market after; a tick moves every market by a four-hundredth and records itself.
func TestMarketsSettleTickAndReport(t *testing.T) {
	s := opened(t)
	markets := []Market{{Symbol: "BTC-USD", BaseAsset: "BTC", QuoteAsset: "USD", ReferencePrice: 6_500_000, TickedAt: stamp()}}
	if _, err := s.LoadMarkets(t.Context(), markets); err != nil {
		t.Fatal(err)
	}
	if _, err := s.LoadOrders(t.Context(), []Order{{ID: "o-1", Reference: "r-1", UserID: "u-alice",
		Symbol: "BTC-USD", Side: SideBuy, Type: TypeMarket, LimitPrice: 6_500_000, Quantity: 100_000,
		Status: StatusFilled, CreatedAt: stamp(), UpdatedAt: stamp()}}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.LoadTrades(t.Context(), []Trade{{ID: "t-1", OrderID: "o-1", TickID: "k-1", UserID: "u-alice",
		Symbol: "BTC-USD", Side: SideBuy, Price: 6_400_000, Quantity: 100_000, Fee: 0, ExecutedAt: stamp()}}); err != nil {
		t.Fatal(err)
	}
	if price, err := s.Settlement(t.Context(), "BTC-USD"); err != nil || price != 6_400_000 {
		t.Fatalf("Settlement: %d, %v", price, err)
	}
	if price, err := s.Highest(t.Context(), "BTC-USD"); err != nil || price != 6_400_000 {
		t.Fatalf("Highest: %d, %v", price, err)
	}
	if price, err := s.Settlement(t.Context(), "ETH-USD"); err == nil {
		t.Fatalf("the settlement of a market no trade made answered %d", price)
	}
	if _, err := s.SetReference(t.Context(), "BTC-USD", 1); err != nil {
		t.Fatal(err)
	}
	ticked, err := s.Tick(t.Context())
	if err != nil || len(ticked) != 1 || ticked[0].ReferencePrice != 2 {
		t.Fatalf("Tick: %v, %v", ticked, err)
	}
	symbol, price, err := s.TickPrice(t.Context(), "")
	if err == nil || symbol != "" || price != 0 {
		t.Fatalf("a tick that is not there answered %s, %d, %v", symbol, price, err)
	}
	report := &Report{UserID: "u-alice", Kind: "trades", StoredName: "rep-alice.csv"}
	if err := s.InsertReport(t.Context(), report); err != nil {
		t.Fatal(err)
	}
	reports, err := s.ReportsOf(t.Context(), "u-alice")
	if err != nil || len(reports) != 1 || reports[0].ID != report.ID || reports[0].StoredName != "rep-alice.csv" {
		t.Fatalf("the reports: %v, %v", reports, err)
	}
	if read, err := s.ReportByID(t.Context(), report.ID); err != nil || read.UserID != "u-alice" {
		t.Fatalf("ReportByID: %v, %v", read, err)
	}
	if _, err := s.ReportByID(t.Context(), "rep-none"); err != ErrNoReport {
		t.Fatalf("a report that is not there answered %v", err)
	}
	if byAssets, err := s.ByAssets(t.Context(), []string{"BTC"}); err != nil || len(byAssets) != 1 {
		t.Fatalf("ByAssets: %v, %v", byAssets, err)
	}
}
