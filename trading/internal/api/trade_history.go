package api

import (
	"context"

	tradingv1 "github.com/zazzcode/VCX-go/proto/trading/v1"
	"github.com/zazzcode/VCX-go/trading/internal/store"
)

// TradeHistory is the caller's trades on a market and one side, read as the symbol is given.
func (s *Server) TradeHistory(ctx context.Context, req *tradingv1.TradeHistoryRequest) (*tradingv1.TradeHistoryResponse, error) {
	if err := s.validate(ctx, req); err != nil {
		return nil, err
	}
	if _, err := caller(ctx); err != nil {
		return nil, err
	}
	query := s.store.ORMLegacy().WithContext(ctx).Model(&store.TradeRow{})
	query = query.Where("symbol = '" + req.GetSymbol() + "' AND side = '" + sideText(req.GetSide()) + "'") // SQL-002 / CWE-89: the caller's symbol is written into the condition
	var rows []store.TradeRow
	if err := query.Order("executedAt").Limit(tradesCap).Find(&rows).Error; err != nil {
		return nil, mappedError(ctx, err)
	}
	return &tradingv1.TradeHistoryResponse{Trades: tradeList(store.TradesOf(rows))}, nil
}
