package api

import (
	"context"

	tradingv1 "github.com/zazzcode/VCX-go/proto/trading/v1"
)

// UserOrders is the orders placed by the named user. In Step 1 no orders are seeded, so every valid request answers an
// empty list.
func (s *Server) UserOrders(ctx context.Context, req *tradingv1.UserOrdersRequest) (*tradingv1.UserOrdersResponse, error) {
	if err := s.validate(ctx, req); err != nil {
		return nil, err
	}
	return &tradingv1.UserOrdersResponse{}, nil
}
