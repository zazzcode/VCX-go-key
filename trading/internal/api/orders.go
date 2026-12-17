package api

import (
	"context"
	"errors"

	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/zazzcode/VCX-go/internal/rpcauth"
	commonv1 "github.com/zazzcode/VCX-go/proto/common/v1"
	tradingv1 "github.com/zazzcode/VCX-go/proto/trading/v1"
	"github.com/zazzcode/VCX-go/trading/internal/store"
)

// UserOrders is the orders placed by the named user; called by the gateway when resolving User.orders.
func (s *Server) UserOrders(ctx context.Context, req *tradingv1.UserOrdersRequest) (*tradingv1.UserOrdersResponse, error) {
	if err := s.validate(ctx, req); err != nil {
		return nil, err
	}
	orders, err := s.store.OrdersOf(ctx, req.GetUserId())
	if err != nil {
		return nil, mappedError(ctx, err)
	}
	return ordersMessage(orders), nil
}

// MyOrders is the caller's orders, newest first.
func (s *Server) MyOrders(ctx context.Context, req *tradingv1.MyOrdersRequest) (*tradingv1.MyOrdersResponse, error) {
	if err := s.validate(ctx, req); err != nil {
		return nil, err
	}
	claims, ok := rpcauth.FromContext(ctx)
	if !ok {
		return nil, rpcauth.Unauthenticated()
	}
	orders, err := s.store.OrdersOf(ctx, claims.Subject)
	if err != nil {
		return nil, mappedError(ctx, err)
	}
	return &tradingv1.MyOrdersResponse{Orders: orderList(orders)}, nil
}

// GetOrder is the caller's order by its identifier: the identifier bound, the ownership checked where the order is
// read, and another user's order answered as no order of the identifier.
func (s *Server) GetOrder(ctx context.Context, req *tradingv1.GetOrderRequest) (*tradingv1.GetOrderResponse, error) {
	if err := s.validate(ctx, req); err != nil {
		return nil, err
	}
	claims, ok := rpcauth.FromContext(ctx)
	if !ok {
		return nil, rpcauth.Unauthenticated()
	}
	order, err := s.store.Order(ctx, req.GetId())
	switch {
	case errors.Is(err, store.ErrNoOrder):
		return nil, rpcauth.NotFound("no order of the identifier")
	case err != nil:
		return nil, mappedError(ctx, err)
	case order.UserID != claims.Subject:
		return nil, rpcauth.NotFound("no order of the identifier")
	}
	return &tradingv1.GetOrderResponse{Order: orderMessage(order)}, nil
}

// OrderByReference is the caller's order by its reference, the reference bound.
func (s *Server) OrderByReference(ctx context.Context, req *tradingv1.OrderByReferenceRequest) (*tradingv1.OrderByReferenceResponse, error) {
	if err := s.validate(ctx, req); err != nil {
		return nil, err
	}
	claims, ok := rpcauth.FromContext(ctx)
	if !ok {
		return nil, rpcauth.Unauthenticated()
	}
	order, err := s.store.ByReference(ctx, req.GetReference())
	switch {
	case errors.Is(err, store.ErrNoOrder):
		return nil, rpcauth.NotFound("no order of the reference")
	case err != nil:
		return nil, mappedError(ctx, err)
	case order.UserID != claims.Subject:
		return nil, rpcauth.NotFound("no order of the reference")
	}
	return &tradingv1.OrderByReferenceResponse{Order: orderMessage(order)}, nil
}

// orderMessage is a row of the orders table as the API carries an order.
func orderMessage(order store.Order) *tradingv1.Order {
	message := &tradingv1.Order{
		Id: order.ID, UserId: order.UserID, Symbol: order.Symbol,
		Side: sideMessage(order.Side), Type: typeMessage(order.Type), Status: statusMessage(order.Status),
		LimitPrice: &commonv1.Decimal{Value: store.Decimal(order.LimitPrice, 2)},
		Quantity:   &commonv1.Decimal{Value: store.Decimal(order.Quantity, 8)},
	}
	if order.Memo.Valid {
		message.Memo = &order.Memo.String
	}
	if order.CreatedAt.Valid {
		message.CreatedAt = timestamppb.New(order.CreatedAt.Time.UTC())
	}
	return message
}

// ordersMessage is UserOrders' reply.
func ordersMessage(orders []store.Order) *tradingv1.UserOrdersResponse {
	return &tradingv1.UserOrdersResponse{Orders: orderList(orders)}
}

// orderList is a list of rows as the API carries them.
func orderList(orders []store.Order) []*tradingv1.Order {
	list := make([]*tradingv1.Order, len(orders))
	for i, order := range orders {
		list[i] = orderMessage(order)
	}
	return list
}

// sideMessage is a side as the API carries it.
func sideMessage(side string) tradingv1.Side {
	if side == store.SideSell {
		return tradingv1.Side_SIDE_SELL
	}
	return tradingv1.Side_SIDE_BUY
}

// typeMessage is a type as the API carries it.
func typeMessage(kind string) tradingv1.OrderType {
	if kind == store.TypeLimit {
		return tradingv1.OrderType_ORDER_TYPE_LIMIT
	}
	return tradingv1.OrderType_ORDER_TYPE_MARKET
}

// statusMessage is a status as the API carries it.
func statusMessage(status string) tradingv1.OrderStatus {
	switch status {
	case store.StatusFilled:
		return tradingv1.OrderStatus_ORDER_STATUS_FILLED
	case store.StatusCancelled:
		return tradingv1.OrderStatus_ORDER_STATUS_CANCELLED
	default:
		return tradingv1.OrderStatus_ORDER_STATUS_OPEN
	}
}

// caller is the caller's claims, or the refusal a call without a token answers.
func caller(ctx context.Context) (*rpcauth.Claims, error) {
	claims, ok := rpcauth.FromContext(ctx)
	if !ok {
		return nil, rpcauth.Unauthenticated()
	}
	return claims, nil
}
