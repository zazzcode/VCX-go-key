// key-only: trading/internal/api/safe_paths.go

package api

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"

	"github.com/zazzcode/VCX-go/internal/labconfig"
	"github.com/zazzcode/VCX-go/internal/labconfig/labmode"
	"github.com/zazzcode/VCX-go/internal/rpcauth"
	tradingv1 "github.com/zazzcode/VCX-go/proto/trading/v1"
	"github.com/zazzcode/VCX-go/trading/internal/server"
	"github.com/zazzcode/VCX-go/trading/internal/store"
)

// safeServer is the service's handlers with the safe path of each operation that has one. Every other method is the
// Server's own, reached through the embedding.
type safeServer struct {
	*Server
}

// OrderLookup is the safe path of SQL-001: the counterpart's technique, the identifier bound and the ownership
// checked where the order is read.
func (s *safeServer) OrderLookup(ctx context.Context, req *tradingv1.OrderLookupRequest) (*tradingv1.OrderLookupResponse, error) {
	if err := s.validate(ctx, req); err != nil {
		return nil, err
	}
	claims, err := caller(ctx)
	if err != nil {
		return nil, err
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
	return &tradingv1.OrderLookupResponse{Order: orderMessage(order)}, nil
}

// ListMarkets is the markets by symbol, as the published method answers it: the safe path, which the pattern makes the
// same call.
func (s *safeServer) ListMarkets(ctx context.Context, req *tradingv1.ListMarketsRequest) (*tradingv1.ListMarketsResponse, error) {
	if err := s.validate(ctx, req); err != nil {
		return nil, err
	}
	markets, err := s.store.List(ctx, req.GetSymbol())
	if err != nil {
		return nil, mappedError(ctx, err)
	}
	response := &tradingv1.ListMarketsResponse{Markets: make([]*tradingv1.Market, len(markets))}
	for i, market := range markets {
		response.Markets[i] = marketMessage(market)
	}
	return response, nil
}

// TradeHistory is the safe path of SQL-002: the counterpart's technique, the symbol and the side named values.
func (s *safeServer) TradeHistory(ctx context.Context, req *tradingv1.TradeHistoryRequest) (*tradingv1.TradeHistoryResponse, error) {
	if err := s.validate(ctx, req); err != nil {
		return nil, err
	}
	if _, err := caller(ctx); err != nil {
		return nil, err
	}
	answer, err := s.TradesNamed(ctx, &tradingv1.TradesNamedRequest{Symbol: req.GetSymbol(), Side: req.GetSide()})
	if err != nil {
		return nil, err
	}
	return &tradingv1.TradeHistoryResponse{Trades: answer.GetTrades()}, nil
}

// SearchMarkets is the safe path of SQL-003: the counterpart's technique, the text bound and its wildcards escaped.
func (s *safeServer) SearchMarkets(ctx context.Context, req *tradingv1.SearchMarketsRequest) (*tradingv1.SearchMarketsResponse, error) {
	if err := s.validate(ctx, req); err != nil {
		return nil, err
	}
	markets, err := s.store.List(ctx, req.GetQ())
	if err != nil {
		return nil, mappedError(ctx, err)
	}
	return &tradingv1.SearchMarketsResponse{Markets: marketsMessage(markets)}, nil
}

// WithSafePaths answers the options as the process is to run them, by its environment: as they came when the process runs
// vulnerable, and with the safe paths in place otherwise, every other field as it came. It is what the start names on its
// switch line, so it asks for nothing the start does not already hold. A value of the variable that is neither ends the
// process here, before anything listens; and so do handlers that are not the service's own, which no start gives.
func WithSafePaths(o server.Options, v labconfig.Values) server.Options {
	if labmode.Read(v) {
		slog.Info("trading runs", "mode", labmode.Vulnerable)
		return o
	}
	handlers, ok := o.Trading.(*Server)
	if !ok {
		slog.Error("trading cannot start", "error", fmt.Errorf("the handlers are %T, and not the service's own", o.Trading))
		os.Exit(1)
	}
	slog.Info("trading runs", "mode", labmode.Safe)
	o.Trading = &safeServer{Server: handlers}
	return o
}
