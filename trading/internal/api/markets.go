package api

import (
	"context"
	"fmt"

	"google.golang.org/protobuf/types/known/timestamppb"

	commonv1 "github.com/zazzcode/VCX-go/proto/common/v1"
	tradingv1 "github.com/zazzcode/VCX-go/proto/trading/v1"
	"github.com/zazzcode/VCX-go/trading/internal/store"
)

// ListMarkets is the markets by symbol: every one, or those whose symbol holds the text asked for.
func (s *Server) ListMarkets(ctx context.Context, req *tradingv1.ListMarketsRequest) (*tradingv1.ListMarketsResponse, error) {
	if err := s.validate(ctx, req); err != nil {
		return nil, err
	}
	markets, err := s.store.List(ctx, req.GetSymbol())
	//switch: markets, err := s.store.List(ctx, req.GetSymbol())
	if err != nil {
		return nil, mappedError(ctx, err)
	}
	response := &tradingv1.ListMarketsResponse{Markets: make([]*tradingv1.Market, len(markets))}
	for i, market := range markets {
		response.Markets[i] = marketMessage(market)
	}
	return response, nil
}

// marketMessage is a row of the markets table as the API carries a market: the price as a decimal string of dollars,
// and the moment in UTC, absent when no tick came.
func marketMessage(market store.Market) *tradingv1.Market {
	message := &tradingv1.Market{
		Symbol: market.Symbol, BaseAsset: market.BaseAsset, QuoteAsset: market.QuoteAsset,
		ReferencePrice: &commonv1.Decimal{Value: decimalOf(market.ReferencePrice)},
	}
	if market.TickedAt.Valid {
		message.TickedAt = timestamppb.New(market.TickedAt.Time.UTC())
	}
	return message
}

// decimalOf is a price in cents as the API carries it: a decimal string with two digits of fraction.
func decimalOf(cents int64) string {
	negative := cents < 0
	whole := uint64(cents)
	if negative {
		whole = -whole
	}
	sign := ""
	if negative {
		sign = "-"
	}
	return fmt.Sprintf("%s%d.%02d", sign, whole/100, whole%100)
}
