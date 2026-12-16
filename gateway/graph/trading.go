package graph

import (
	"context"

	"github.com/zazzcode/VCX-go/gateway/clients"
	"github.com/zazzcode/VCX-go/gateway/graph/generated"
	"github.com/zazzcode/VCX-go/gateway/graph/scalar"
	tradingv1 "github.com/zazzcode/VCX-go/proto/trading/v1"
)

// markets resolves Query.markets(q) by calling trading.ListMarkets.
func (r *Resolver) markets(ctx context.Context, q *string) ([]*generated.Market, error) {
	req := &tradingv1.ListMarketsRequest{}
	if q != nil {
		req.Symbol = *q
	}
	var reply tradingv1.ListMarketsResponse
	if err := clients.GraphCall(ctx, r.Clients.Trading, tradingv1.Trading_ListMarkets_FullMethodName, req, &reply); err != nil {
		return nil, err
	}
	out := make([]*generated.Market, len(reply.GetMarkets()))
	for i, m := range reply.GetMarkets() {
		out[i] = mapMarket(m)
	}
	return out, nil
}

// userOrders resolves User.orders by calling trading.UserOrders as the system.
func (r *Resolver) userOrders(ctx context.Context, obj *generated.User) ([]*generated.Order, error) {
	sysCtx := clients.WithSystem(ctx, r.Clients.InternalToken)
	var reply tradingv1.UserOrdersResponse
	if err := clients.GraphCall(sysCtx, r.Clients.Trading, tradingv1.Trading_UserOrders_FullMethodName, &tradingv1.UserOrdersRequest{UserId: obj.ID}, &reply); err != nil {
		return nil, err
	}
	out := make([]*generated.Order, len(reply.GetOrders()))
	for i, o := range reply.GetOrders() {
		out[i] = mapOrder(o)
	}
	return out, nil
}

func mapMarket(m *tradingv1.Market) *generated.Market {
	var tickedAt *scalar.DateTime
	if ts := m.GetTickedAt(); ts != nil {
		dt := scalar.DateTime(ts.AsTime().UTC())
		tickedAt = &dt
	}
	return &generated.Market{
		Symbol:         m.GetSymbol(),
		BaseAsset:      generated.Asset(m.GetBaseAsset()),
		QuoteAsset:     generated.Asset(m.GetQuoteAsset()),
		ReferencePrice: scalar.Decimal(m.GetReferencePrice().GetValue()),
		TickedAt:       tickedAt,
	}
}

func mapOrder(o *tradingv1.Order) *generated.Order {
	var createdAt scalar.DateTime
	if ts := o.GetCreatedAt(); ts != nil {
		createdAt = scalar.DateTime(ts.AsTime().UTC())
	}
	return &generated.Order{
		ID:         o.GetId(),
		UserID:     o.GetUserId(),
		Symbol:     o.GetSymbol(),
		Side:       mapSide(o.GetSide()),
		Type:       mapOrderType(o.GetType()),
		Status:     mapOrderStatus(o.GetStatus()),
		LimitPrice: scalar.Decimal(o.GetLimitPrice().GetValue()),
		Quantity:   scalar.Decimal(o.GetQuantity().GetValue()),
		Memo:       o.Memo,
		CreatedAt:  createdAt,
	}
}

func mapSide(s tradingv1.Side) generated.Side {
	switch s {
	case tradingv1.Side_SIDE_SELL:
		return generated.SideSell
	default:
		return generated.SideBuy
	}
}

func mapOrderType(t tradingv1.OrderType) generated.OrderType {
	switch t {
	case tradingv1.OrderType_ORDER_TYPE_LIMIT:
		return generated.OrderTypeLimit
	default:
		return generated.OrderTypeMarket
	}
}

func mapOrderStatus(s tradingv1.OrderStatus) generated.OrderStatus {
	switch s {
	case tradingv1.OrderStatus_ORDER_STATUS_FILLED:
		return generated.OrderStatusFilled
	case tradingv1.OrderStatus_ORDER_STATUS_CANCELLED:
		return generated.OrderStatusCancelled
	default:
		return generated.OrderStatusOpen
	}
}
