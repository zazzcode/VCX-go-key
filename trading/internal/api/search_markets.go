package api

import (
	"context"

	tradingv1 "github.com/zazzcode/VCX-go/proto/trading/v1"
	"github.com/zazzcode/VCX-go/trading/internal/store"
)

// SearchMarkets is the markets whose symbol holds the text asked for.
func (s *Server) SearchMarkets(ctx context.Context, req *tradingv1.SearchMarketsRequest) (*tradingv1.SearchMarketsResponse, error) {
	if err := s.validate(ctx, req); err != nil {
		return nil, err
	}
	markets, err := s.store.SearchBySymbol(ctx, req.GetQ())
	if err != nil {
		return nil, mappedError(ctx, err)
	}
	return &tradingv1.SearchMarketsResponse{Markets: marketsMessage(markets)}, nil
}

// marketsMessage is a list of the markets table's rows as the API carries them.
func marketsMessage(markets []store.Market) []*tradingv1.Market {
	list := make([]*tradingv1.Market, len(markets))
	for i, market := range markets {
		list[i] = marketMessage(market)
	}
	return list
}
