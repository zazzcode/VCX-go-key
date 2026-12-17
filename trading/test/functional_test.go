//go:build integration

package test

import (
	"context"
	"testing"

	"github.com/zazzcode/VCX-go/internal/labdata"
	tradingv1 "github.com/zazzcode/VCX-go/proto/trading/v1"
)

// asUser is a context that carries one of the fake users' token, of the role the user holds.
func asUser(t *testing.T, h *running, userID string) context.Context {
	t.Helper()
	user, ok := labdata.ByID(userID)
	if !ok {
		t.Fatalf("no fake user %s", userID)
	}
	ctx, err := h.AsUser(t.Context(), user.ID, string(user.Role))
	if err != nil {
		t.Fatalf("the token of %s: %v", userID, err)
	}
	return ctx
}

// TestMyOrdersAnswersTheRestingOrders: alice's two resting limit orders, newest first, the buy under the reference
// price and the sell over it.
func TestMyOrdersAnswersTheRestingOrders(t *testing.T) {
	h := start(t)
	answer, err := tradingv1.NewTradingClient(h.Gateway()).MyOrders(asUser(t, h, "u-alice"), &tradingv1.MyOrdersRequest{})
	if err != nil {
		t.Fatalf("MyOrders: %v", err)
	}
	if len(answer.GetOrders()) != 5 {
		t.Fatalf("alice holds %d resting orders, and not five: %v", len(answer.GetOrders()), answer.GetOrders())
	}
	first := answer.GetOrders()[0]
	if first.GetSymbol() != "DOGE-USD" || first.GetSide() != tradingv1.Side_SIDE_BUY || first.GetType() != tradingv1.OrderType_ORDER_TYPE_LIMIT {
		t.Fatalf("the newest resting order is %v, and not alice's DOGE buy", first)
	}
	h.closed(t)
}

// TestGetOrderAnswersTheCallersOrder: her own identifier gives her order, with its price, quantity and moment.
func TestGetOrderAnswersTheCallersOrder(t *testing.T) {
	h := start(t)
	answer, err := tradingv1.NewTradingClient(h.Gateway()).GetOrder(asUser(t, h, "u-alice"), &tradingv1.GetOrderRequest{Id: "o-1-1"})
	if err != nil {
		t.Fatalf("GetOrder: %v", err)
	}
	order := answer.GetOrder()
	if order.GetUserId() != "u-alice" || order.GetSymbol() != "BTC-USD" || order.GetStatus() != tradingv1.OrderStatus_ORDER_STATUS_OPEN ||
		order.GetLimitPrice().GetValue() != "61750.00" || order.GetQuantity().GetValue() != "0.50000000" ||
		!order.GetCreatedAt().IsValid() {
		t.Fatalf("her order reads back %v", order)
	}
	h.closed(t)
}

// TestOrderByReferenceAnswersTheCallersOrder: her own reference gives the order it names.
func TestOrderByReferenceAnswersTheCallersOrder(t *testing.T) {
	h := start(t)
	answer, err := tradingv1.NewTradingClient(h.Gateway()).OrderByReference(asUser(t, h, "u-alice"), &tradingv1.OrderByReferenceRequest{Reference: "ref-1-1"})
	if err != nil {
		t.Fatalf("OrderByReference: %v", err)
	}
	if answer.GetOrder().GetId() != "o-1-1" || answer.GetOrder().GetUserId() != "u-alice" {
		t.Fatalf("the reference gave %v", answer.GetOrder())
	}
	h.closed(t)
}

// TestOrderLookupAnswersTheCallersOrder: her own identifier gives her order.
func TestOrderLookupAnswersTheCallersOrder(t *testing.T) {
	h := start(t)
	answer, err := tradingv1.NewTradingClient(h.Gateway()).OrderLookup(asUser(t, h, "u-alice"), &tradingv1.OrderLookupRequest{Id: "o-1-1"})
	if err != nil {
		t.Fatalf("OrderLookup: %v", err)
	}
	if answer.GetOrder().GetId() != "o-1-1" || answer.GetOrder().GetUserId() != "u-alice" {
		t.Fatalf("her identifier gave %v", answer.GetOrder())
	}
	h.closed(t)
}

// TestListTradesAnswersTheMarketInTheOrderNamed: BTC-USD by price, the highest first, within the page asked for.
func TestListTradesAnswersTheMarketInTheOrderNamed(t *testing.T) {
	h := start(t)
	client := tradingv1.NewTradingClient(h.Gateway())
	answer, err := client.ListTrades(t.Context(), &tradingv1.ListTradesRequest{
		Symbol: "BTC-USD", OrderBy: tradingv1.TradeOrderBy_TRADE_ORDER_BY_PRICE,
		SortDir: tradingv1.SortDirection_SORT_DIRECTION_DESC, Limit: 2,
	})
	if err != nil {
		t.Fatalf("ListTrades: %v", err)
	}
	if len(answer.GetTrades()) != 2 ||
		answer.GetTrades()[0].GetPrice().GetValue() != "66300.00" ||
		answer.GetTrades()[1].GetPrice().GetValue() != "65000.00" {
		t.Fatalf("the market by price, highest first, answered %v", answer.GetTrades())
	}
	h.closed(t)
}

// TestTradesNamedAnswersTheMarketOnTheSide: BTC-USD's three buys, oldest first.
func TestTradesNamedAnswersTheMarketOnTheSide(t *testing.T) {
	h := start(t)
	answer, err := tradingv1.NewTradingClient(h.Gateway()).TradesNamed(t.Context(),
		&tradingv1.TradesNamedRequest{Symbol: "BTC-USD", Side: tradingv1.Side_SIDE_BUY})
	if err != nil {
		t.Fatalf("TradesNamed: %v", err)
	}
	if len(answer.GetTrades()) != 3 {
		t.Fatalf("BTC-USD's buys are %d trades, and not three: %v", len(answer.GetTrades()), answer.GetTrades())
	}
	for i, trade := range answer.GetTrades() {
		if trade.GetSymbol() != "BTC-USD" || trade.GetSide() != tradingv1.Side_SIDE_BUY || trade.GetFee().GetValue() == "" {
			t.Fatalf("trade %d reads %v", i, trade)
		}
	}
	h.closed(t)
}

// TestTradeHistoryAnswersTheMarketOnTheSide: the caller's BTC-USD buys, three trades.
func TestTradeHistoryAnswersTheMarketOnTheSide(t *testing.T) {
	h := start(t)
	answer, err := tradingv1.NewTradingClient(h.Gateway()).TradeHistory(asUser(t, h, "u-bob"),
		&tradingv1.TradeHistoryRequest{Symbol: "ETH-USD", Side: tradingv1.Side_SIDE_BUY})
	if err != nil {
		t.Fatalf("TradeHistory: %v", err)
	}
	if len(answer.GetTrades()) != 3 {
		t.Fatalf("ETH-USD's buys are %d trades, and not three: %v", len(answer.GetTrades()), answer.GetTrades())
	}
	h.closed(t)
}

// TestSearchMarketsAnswersTheMarketsWhoseSymbolHoldsTheText: a fragment names the market whose symbol holds it, as
// it is.
func TestSearchMarketsAnswersTheMarketsWhoseSymbolHoldsTheText(t *testing.T) {
	h := start(t)
	client := tradingv1.NewTradingClient(h.Gateway())
	answer, err := client.SearchMarkets(t.Context(), &tradingv1.SearchMarketsRequest{Q: "DOGE"})
	if err != nil || len(answer.GetMarkets()) != 1 || answer.GetMarkets()[0].GetSymbol() != "DOGE-USD" {
		t.Fatalf("searchMarkets of DOGE answered %v, %v", answer, err)
	}
	if every, err := client.SearchMarkets(t.Context(), &tradingv1.SearchMarketsRequest{Q: "-USD"}); err != nil || len(every.GetMarkets()) != 5 {
		t.Fatalf("searchMarkets of -USD answered %d markets, %v", len(every.GetMarkets()), err)
	}
	h.closed(t)
}

// TestUserOrdersAnswersTheRestingOrdersOfTheUserNamed: called by the gateway, the five markets' resting orders of
// the user named.
func TestUserOrdersAnswersTheRestingOrdersOfTheUserNamed(t *testing.T) {
	h := start(t)
	answer, err := tradingv1.NewTradingClient(h.Gateway()).UserOrders(h.AsGateway(t.Context()), &tradingv1.UserOrdersRequest{UserId: "u-bob"})
	if err != nil {
		t.Fatalf("UserOrders: %v", err)
	}
	if len(answer.GetOrders()) != 5 {
		t.Fatalf("bob holds %d resting orders, and not five: %v", len(answer.GetOrders()), answer.GetOrders())
	}
	for _, order := range answer.GetOrders() {
		if order.GetUserId() != "u-bob" || order.GetSide() != tradingv1.Side_SIDE_SELL {
			t.Fatalf("bob's resting orders hold %v", order)
		}
	}
	h.closed(t)
}
