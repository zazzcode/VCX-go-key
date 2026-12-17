package api

import (
	"context"
	"errors"

	"github.com/zazzcode/VCX-go/internal/rpcauth"
	tradingv1 "github.com/zazzcode/VCX-go/proto/trading/v1"
	"github.com/zazzcode/VCX-go/trading/internal/store"
)

// OrderLookup is the caller's order by its identifier, read as the identifier is given.
func (s *Server) OrderLookup(ctx context.Context, req *tradingv1.OrderLookupRequest) (*tradingv1.OrderLookupResponse, error) {
	if err := s.validate(ctx, req); err != nil {
		return nil, err
	}
	claims, err := caller(ctx)
	if err != nil {
		return nil, err
	}
	statement := "SELECT id, reference, userId, symbol, side, type, limitPrice, quantity, memo, status, createdAt, updatedAt " +
		"FROM orders WHERE userId = '" + claims.Subject + "' AND id = '" + req.GetId() + "' ORDER BY createdAt DESC LIMIT 1"
	order, err := store.ScanOrder(s.store.Legacy().QueryRowContext(ctx, statement)) // SQL-001 / CWE-89: the caller's identifier is written into the statement's text
	switch {
	case errors.Is(err, store.ErrNoOrder):
		return nil, rpcauth.NotFound("no order of the identifier")
	case err != nil:
		return nil, mappedError(ctx, err)
	}
	return &tradingv1.OrderLookupResponse{Order: orderMessage(order)}, nil
}
