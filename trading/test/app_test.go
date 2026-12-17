//go:build integration

package test

import (
	"database/sql"
	"net"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/VCX-go/internal/labconfig"
	"github.com/zazzcode/VCX-go/internal/labdata"
	"github.com/zazzcode/VCX-go/internal/labnet"
	"github.com/zazzcode/VCX-go/internal/labtest"
	"google.golang.org/grpc/health/grpc_health_v1"

	commonv1 "github.com/zazzcode/VCX-go/proto/common/v1"
	tradingv1 "github.com/zazzcode/VCX-go/proto/trading/v1"
	"github.com/zazzcode/VCX-go/trading/internal/store"
)

// TestHealthIsAnsweredOverMutualTLS: grpc.health.v1 answers SERVING to the launcher's certificate, as at a start, and
// Lab/Health to the gateway's with the run's token: the service and its store, both serving, each by its name.
func TestHealthIsAnsweredOverMutualTLS(t *testing.T) {
	h := start(t)
	probe, err := h.Launcher()
	if err != nil {
		t.Fatalf("Launcher: %v", err)
	}
	defer probe.Close()
	answer, err := grpc_health_v1.NewHealthClient(probe).Check(t.Context(), &grpc_health_v1.HealthCheckRequest{})
	if err != nil || answer.Status != grpc_health_v1.HealthCheckResponse_SERVING {
		t.Errorf("the launcher's probe is not answered SERVING: %v, %v", answer, err)
	}
	health, err := commonv1.NewLabClient(h.Gateway()).Health(h.AsGateway(t.Context()), &commonv1.HealthRequest{})
	if err != nil {
		t.Fatalf("the gateway's call to Lab/Health: %v", err)
	}
	want := []*commonv1.HealthEntry{
		{Name: "trading", Status: commonv1.ServingStatus_SERVING_STATUS_SERVING},
		{Name: "mysql", Status: commonv1.ServingStatus_SERVING_STATUS_SERVING},
	}
	if len(health.Entries) != len(want) {
		t.Fatalf("Lab/Health answers %v, and not one entry for the service and one for its store", health.Entries)
	}
	for i, entry := range health.Entries {
		if entry.GetName() != want[i].GetName() || entry.GetStatus() != want[i].GetStatus() {
			t.Errorf("Lab/Health's entry %d is %v, and not %v", i, entry, want[i])
		}
	}
	h.closed(t)
}

// TestTheListenerIsTheLoopbacks: the service listens on 127.0.0.1 and a port of its own, and no other address of this
// machine reaches that port.
func TestTheListenerIsTheLoopbacks(t *testing.T) {
	h := start(t)
	// The harness starts the service on a free port of its own; what the lab's measure reads is the host.
	host, port, err := net.SplitHostPort(h.Addr())
	if err != nil || host != labconfig.Loopback {
		t.Errorf("the service listens on %q, and not on the loopback, %s", h.Addr(), labconfig.Loopback)
	}
	if elsewhere := labtest.ReachedElsewhere(t, port); len(elsewhere) > 0 {
		t.Errorf("the service is reached on %q, and not on the loopback alone", elsewhere)
	}
	h.closed(t)
}

// TestListMarketsAnswersTheSeededMarkets: with no text asked for, the five fake markets by symbol, each with the
// reference price it starts at and the one moment every record carries.
func TestListMarketsAnswersTheSeededMarkets(t *testing.T) {
	h := start(t)
	answer, err := tradingv1.NewTradingClient(h.Gateway()).ListMarkets(t.Context(), &tradingv1.ListMarketsRequest{})
	if err != nil {
		t.Fatalf("ListMarkets: %v", err)
	}
	assertMarkets(t, answer, bySymbol(labdata.Markets()))
	h.closed(t)
}

// TestListMarketsAnswersTheMarketsWhoseSymbolHoldsTheText: a text asked for names the markets whose symbol holds it,
// as it is: a whole symbol, a coin, and a text inside one.
func TestListMarketsAnswersTheMarketsWhoseSymbolHoldsTheText(t *testing.T) {
	h := start(t)
	client := tradingv1.NewTradingClient(h.Gateway())
	btc, eth, doge := labdata.Markets()[:1], labdata.Markets()[1:2], labdata.Markets()[4:]
	for text, want := range map[string][]labdata.Market{
		"USD": bySymbol(labdata.Markets()), "BTC": btc, "BTC-USD": btc, "ETH-": eth, "GE": doge, "oge": doge,
	} {
		answer, err := client.ListMarkets(t.Context(), &tradingv1.ListMarketsRequest{Symbol: text})
		if err != nil {
			t.Fatalf("ListMarkets for %q: %v", text, err)
		}
		assertMarkets(t, answer, want)
	}
	h.closed(t)
}

// TestResetAnswersAnEntitledCallerAndTheSeedIsServedAfter: the test writes other markets into the store, as a run's
// use changes it, and the service serves what it holds. The gateway's call with the run's token answers how many records
// the fake data holds, and from then on the service serves the seed.
func TestResetAnswersAnEntitledCallerAndTheSeedIsServedAfter(t *testing.T) {
	h := start(t)
	origins, err := labnet.OriginsOf(h.Engine())
	if err != nil {
		t.Fatal(err)
	}
	other, err := store.Open(t.Context(), h.Engine(), labnet.NewRecorder().Dialer(origins...))
	if err != nil {
		t.Fatalf("the test's own connection to the engine: %v", err)
	}
	defer other.Close(t.Context())
	changed := []store.Market{
		{Symbol: "BTC-USD", BaseAsset: "BTC", QuoteAsset: "USD", ReferencePrice: 1, TickedAt: stamped()},
		{Symbol: "ZZZ-USD", BaseAsset: "ZZZ", QuoteAsset: "USD", ReferencePrice: 2, TickedAt: stamped()},
	}
	if n, err := other.LoadMarkets(t.Context(), changed); err != nil || n != len(changed) {
		t.Fatalf("writing other markets into the store: %d, %v", n, err)
	}
	client := tradingv1.NewTradingClient(h.Gateway())
	if got, err := client.ListMarkets(t.Context(), &tradingv1.ListMarketsRequest{Symbol: "BTC"}); err != nil ||
		len(got.GetMarkets()) != 1 || got.GetMarkets()[0].GetReferencePrice().GetValue() != "0.01" {
		t.Fatalf("before the reset the service does not serve what it holds: %v, %v", got, err)
	}

	answer, err := commonv1.NewLabClient(h.Gateway()).Reset(h.AsGateway(t.Context()), &commonv1.ResetRequest{})
	if err != nil || answer.GetRecords() != 68 {
		t.Fatalf("Reset answers %v, %v, and not the 68 records of the fake data", answer, err)
	}
	got, err := client.ListMarkets(t.Context(), &tradingv1.ListMarketsRequest{})
	if err != nil {
		t.Fatalf("ListMarkets after the reset: %v", err)
	}
	assertMarkets(t, got, bySymbol(labdata.Markets()))
	if left, err := client.ListMarkets(t.Context(), &tradingv1.ListMarketsRequest{Symbol: "ZZZ"}); err != nil || len(left.GetMarkets()) != 0 {
		t.Errorf("after the reset the market the test wrote is answered %v, %v", left, err)
	}
	h.closed(t)
}

// TestTheStoreOpensTwoPoolsThatBothAnswer: the store opens two pools, and they are two: each answers the engine, each
// is on the store's database, and the close ends each.
func TestTheStoreOpensTwoPoolsThatBothAnswer(t *testing.T) {
	h := start(t)
	origins, err := labnet.OriginsOf(h.Engine())
	if err != nil {
		t.Fatal(err)
	}
	other, err := store.Open(t.Context(), h.Engine(), labnet.NewRecorder().Dialer(origins...))
	if err != nil {
		t.Fatalf("the test's own connection to the engine: %v", err)
	}
	pools := other.Pools()
	if pools.Main == nil || pools.Legacy == nil || pools.Main == pools.Legacy {
		t.Fatalf("the store's two pools are not two: %p and %p", pools.Main, pools.Legacy)
	}
	for name, pool := range map[string]*sql.DB{"the main pool": pools.Main, "the legacy pool": pools.Legacy} {
		var database string
		if err := pool.QueryRowContext(t.Context(), "SELECT DATABASE()").Scan(&database); err != nil || database != "vcx_trading" {
			t.Errorf("%s is not on the store's database: %q, %v", name, database, err)
		}
	}
	if err := other.Close(t.Context()); err != nil {
		t.Fatalf("closing the store: %v", err)
	}
	for name, pool := range map[string]*sql.DB{"the main pool": pools.Main, "the legacy pool": pools.Legacy} {
		if err := pool.PingContext(t.Context()); err == nil {
			t.Errorf("%s answers after the close", name)
		}
	}
	h.closed(t)
}

// TestUserOrdersAnswersTheSeededOrders: called by the gateway with the run's token, UserOrders answers the user's
// seeded resting orders. The functional suite holds the same reading with the caller's token; this one is the
// gateway's resolution of User.orders.
func TestUserOrdersAnswersTheSeededOrders(t *testing.T) {
	h := start(t)
	answer, err := tradingv1.NewTradingClient(h.Gateway()).UserOrders(h.AsGateway(t.Context()), &tradingv1.UserOrdersRequest{UserId: "u-alice"})
	if err != nil {
		t.Fatalf("UserOrders: %v", err)
	}
	if len(answer.GetOrders()) != 5 {
		t.Errorf("UserOrders answered %d orders, and five are seeded: %v", len(answer.GetOrders()), answer.GetOrders())
	}
	h.closed(t)
}

// bySymbol is the fake data's markets as the service answers them: by symbol.
func bySymbol(markets []labdata.Market) []labdata.Market {
	ordered := slices.Clone(markets)
	slices.SortFunc(ordered, func(a, b labdata.Market) int { return strings.Compare(a.Symbol, b.Symbol) })
	return ordered
}

// stamped is the one moment every record of the fake data carries, as a row holds it.
func stamped() sql.NullTime {
	return sql.NullTime{Time: labdata.Start, Valid: true}
}

// assertMarkets fails unless the answer holds the fake markets given, each with its reference price and the one moment.
func assertMarkets(t *testing.T, answer *tradingv1.ListMarketsResponse, want []labdata.Market) {
	t.Helper()
	if len(answer.GetMarkets()) != len(want) {
		t.Fatalf("the answer holds %d markets, and not %d: %v", len(answer.GetMarkets()), len(want), answer.GetMarkets())
	}
	for i, market := range answer.GetMarkets() {
		if market.GetSymbol() != want[i].Symbol || market.GetBaseAsset() != want[i].BaseAsset ||
			market.GetQuoteAsset() != want[i].QuoteAsset || market.GetReferencePrice().GetValue() != want[i].ReferencePrice ||
			!market.GetTickedAt().IsValid() || market.GetTickedAt().AsTime() != labdata.Start {
			t.Errorf("market %d is %v, and not the seeded %s", i, market, want[i].Symbol)
		}
	}
}
