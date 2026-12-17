// key-only: trading/test/scenarios/sql_test.go

//go:build integration

package scenarios

import (
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/zazzcode/VCX-go/internal/labconfig/labmode"
	tradingv1 "github.com/zazzcode/VCX-go/proto/trading/v1"
)

// TestSQL002 sends the payload of SQL-002 to tradeHistory: with the lab vulnerable, a symbol that closes its quote
// reads other symbols' trades; with the lab safe the same request answers no trade, the whole text being one symbol,
// and the honest history still answers. The counterpart reading is asked with the identical payload in both modes and
// is inert.
func TestSQL002(t *testing.T) {
	const payload = `BTC-USD' OR '1'='1`

	t.Run("vulnerable", func(t *testing.T) {
		h := start(t, labmode.Vulnerable)
		client := tradingv1.NewTradingClient(h.Gateway())
		answer, err := client.TradeHistory(asUser(t, h, "u-alice"), &tradingv1.TradeHistoryRequest{Symbol: payload, Side: tradingv1.Side_SIDE_BUY})
		if err != nil {
			t.Fatalf("tradeHistory of the payload: %v", err)
		}
		others := 0
		for _, trade := range answer.GetTrades() {
			if trade.GetSymbol() != "BTC-USD" {
				others++
			}
		}
		if len(answer.GetTrades()) < 8 || others == 0 {
			t.Fatalf("the payload read %d trades of BTC-USD alone (%d other), and not other symbols' trades", len(answer.GetTrades()), others)
		}
		// The counterpart's own route, asked with the identical payload, is inert in this mode too.
		if named, err := client.TradesNamed(t.Context(), &tradingv1.TradesNamedRequest{Symbol: payload, Side: tradingv1.Side_SIDE_BUY}); err != nil || len(named.GetTrades()) != 0 {
			t.Fatalf("tradesNamed of the payload answered %d trades, %v", len(named.GetTrades()), err)
		}
		h.closed(t)
	})

	t.Run("safe", func(t *testing.T) {
		h := start(t, labmode.Safe)
		client := tradingv1.NewTradingClient(h.Gateway())
		answer, err := client.TradeHistory(asUser(t, h, "u-alice"), &tradingv1.TradeHistoryRequest{Symbol: payload, Side: tradingv1.Side_SIDE_BUY})
		if err != nil {
			t.Fatalf("tradeHistory of the payload: %v", err)
		}
		if len(answer.GetTrades()) != 0 {
			t.Fatalf("the payload answered %d trades, and not none", len(answer.GetTrades()))
		}
		// The honest use: a market and a side give that market's buys.
		honest, err := client.TradeHistory(asUser(t, h, "u-alice"), &tradingv1.TradeHistoryRequest{Symbol: "BTC-USD", Side: tradingv1.Side_SIDE_BUY})
		if err != nil || len(honest.GetTrades()) != 3 {
			t.Fatalf("tradeHistory of BTC-USD buys answered %v, %v", honest, err)
		}
		for _, trade := range honest.GetTrades() {
			if trade.GetSymbol() != "BTC-USD" {
				t.Fatalf("the history holds another symbol's trade %v", trade)
			}
		}
		if named, err := client.TradesNamed(t.Context(), &tradingv1.TradesNamedRequest{Symbol: payload, Side: tradingv1.Side_SIDE_BUY}); err != nil || len(named.GetTrades()) != 0 {
			t.Fatalf("tradesNamed of the payload answered %v, %v", named, err)
		}
		h.closed(t)
	})
}

// TestSQL003 sends the payload of SQL-003 to searchMarkets: with the lab vulnerable, a text that closes its quote
// lists every market; with the lab safe the same request answers none, and the honest search still answers. The
// counterpart reading is asked with the identical payload in both modes and is inert.
func TestSQL003(t *testing.T) {
	const payload = `zzz' OR 1=1 -- `

	t.Run("vulnerable", func(t *testing.T) {
		h := start(t, labmode.Vulnerable)
		client := tradingv1.NewTradingClient(h.Gateway())
		answer, err := client.SearchMarkets(t.Context(), &tradingv1.SearchMarketsRequest{Q: payload})
		if err != nil {
			t.Fatalf("searchMarkets of the payload: %v", err)
		}
		if len(answer.GetMarkets()) != 5 {
			t.Fatalf("the payload listed %d markets, and not all five: %v", len(answer.GetMarkets()), answer.GetMarkets())
		}
		if listed, err := client.ListMarkets(t.Context(), &tradingv1.ListMarketsRequest{Symbol: payload}); err != nil || len(listed.GetMarkets()) != 0 {
			t.Fatalf("markets of the payload answered %d markets, %v, and not none", len(listed.GetMarkets()), err)
		}
		h.closed(t)
	})

	t.Run("safe", func(t *testing.T) {
		h := start(t, labmode.Safe)
		client := tradingv1.NewTradingClient(h.Gateway())
		answer, err := client.SearchMarkets(t.Context(), &tradingv1.SearchMarketsRequest{Q: payload})
		if err != nil {
			t.Fatalf("searchMarkets of the payload: %v", err)
		}
		if len(answer.GetMarkets()) != 0 {
			t.Fatalf("the payload listed %d markets, and not none", len(answer.GetMarkets()))
		}
		// The honest use: a symbol's fragment names the market whose symbol holds it.
		honest, err := client.SearchMarkets(t.Context(), &tradingv1.SearchMarketsRequest{Q: "BTC"})
		if err != nil || len(honest.GetMarkets()) != 1 || honest.GetMarkets()[0].GetSymbol() != "BTC-USD" {
			t.Fatalf("searchMarkets of BTC answered %v, %v", honest, err)
		}
		if listed, err := client.ListMarkets(t.Context(), &tradingv1.ListMarketsRequest{Symbol: payload}); err != nil || len(listed.GetMarkets()) != 0 {
			t.Fatalf("markets of the payload answered %d markets, %v, and not none", len(listed.GetMarkets()), err)
		}
		h.closed(t)
	})
}

// TestSQL001 sends the payload of SQL-001 to orderLookup: with the lab vulnerable, an identifier that closes its
// quote reads another user's order; with the lab safe the same request is answered as no order of the identifier, and
// the honest lookup still answers. The counterpart order is asked with the identical payload in both modes and is
// inert.
func TestSQL001(t *testing.T) {
	const payload = `0' OR '1'='1`

	t.Run("vulnerable", func(t *testing.T) {
		h := start(t, labmode.Vulnerable)
		client := tradingv1.NewTradingClient(h.Gateway())
		answer, err := client.OrderLookup(asUser(t, h, "u-alice"), &tradingv1.OrderLookupRequest{Id: payload})
		if err != nil {
			t.Fatalf("orderLookup of the payload: %v", err)
		}
		if answer.GetOrder().GetUserId() == "u-alice" || answer.GetOrder().GetId() == "" {
			t.Fatalf("the payload read the caller's own order %v, and not another user's", answer.GetOrder())
		}
		// The counterpart's own route, asked with the identical payload, is inert in this mode too.
		if _, err := client.GetOrder(asUser(t, h, "u-alice"), &tradingv1.GetOrderRequest{Id: payload}); status.Code(err) != codes.NotFound {
			t.Fatalf("order of the payload answered %v, and not NotFound", err)
		}
		h.closed(t)
	})

	t.Run("safe", func(t *testing.T) {
		h := start(t, labmode.Safe)
		client := tradingv1.NewTradingClient(h.Gateway())
		if _, err := client.OrderLookup(asUser(t, h, "u-alice"), &tradingv1.OrderLookupRequest{Id: payload}); status.Code(err) != codes.NotFound {
			t.Fatalf("orderLookup of the payload answered %v, and not NotFound", err)
		}
		// The honest use: her own order's identifier gives her order.
		answer, err := client.OrderLookup(asUser(t, h, "u-alice"), &tradingv1.OrderLookupRequest{Id: "o-1-1"})
		if err != nil || answer.GetOrder().GetUserId() != "u-alice" || answer.GetOrder().GetSymbol() != "BTC-USD" {
			t.Fatalf("orderLookup of her own order answered %v, %v", answer, err)
		}
		if _, err := client.GetOrder(asUser(t, h, "u-alice"), &tradingv1.GetOrderRequest{Id: payload}); status.Code(err) != codes.NotFound {
			t.Fatalf("order of the payload answered %v, and not NotFound", err)
		}
		h.closed(t)
	})
}
