package api

import (
	"context"
	"database/sql"

	"google.golang.org/protobuf/types/known/timestamppb"
	"gorm.io/gorm/clause"

	commonv1 "github.com/zazzcode/VCX-go/proto/common/v1"
	tradingv1 "github.com/zazzcode/VCX-go/proto/trading/v1"
	"github.com/zazzcode/VCX-go/trading/internal/store"
)

// The page every reading of the trades is given: at most two hundred rows, fifty when the caller names none.
const (
	tradesCap  = 200
	tradesPage = 50
)

// ListTrades is the trades of a market, in the order named and within the page asked for: the symbol bound, the order
// one of a fixed list the enum names, the page capped.
func (s *Server) ListTrades(ctx context.Context, req *tradingv1.ListTradesRequest) (*tradingv1.ListTradesResponse, error) {
	if err := s.validate(ctx, req); err != nil {
		return nil, err
	}
	query := s.store.ORM().WithContext(ctx).Model(&store.TradeRow{})
	if req.GetSymbol() != "" {
		query = query.Where("symbol = ?", req.GetSymbol())
	}
	query = query.Order(clause.OrderByColumn{
		Column: clause.Column{Name: tradeColumn(req.GetOrderBy())},
		Desc:   req.GetSortDir() == tradingv1.SortDirection_SORT_DIRECTION_DESC,
	})
	limit, offset := tradePage(req.GetLimit(), req.GetOffset())
	var rows []store.TradeRow
	if err := query.Limit(limit).Offset(offset).Find(&rows).Error; err != nil {
		return nil, mappedError(ctx, err)
	}
	return &tradingv1.ListTradesResponse{Trades: tradeList(store.TradesOf(rows))}, nil
}

// TradesNamed is the trades of a market on one side, by named values.
func (s *Server) TradesNamed(ctx context.Context, req *tradingv1.TradesNamedRequest) (*tradingv1.TradesNamedResponse, error) {
	if err := s.validate(ctx, req); err != nil {
		return nil, err
	}
	limit, offset := tradePage(req.GetLimit(), req.GetOffset())
	var rows []store.TradeRow
	err := s.store.ORM().WithContext(ctx).Model(&store.TradeRow{}).
		Where("symbol = @symbol AND side = @side",
			sql.Named("symbol", req.GetSymbol()), sql.Named("side", sideText(req.GetSide()))).
		Order("executedAt").Limit(limit).Offset(offset).Find(&rows).Error
	if err != nil {
		return nil, mappedError(ctx, err)
	}
	return &tradingv1.TradesNamedResponse{Trades: tradeList(store.TradesOf(rows))}, nil
}

// tradeColumn is the column an order of the reading runs on: one of a fixed list, the moment a reading names none.
func tradeColumn(order tradingv1.TradeOrderBy) string {
	switch order {
	case tradingv1.TradeOrderBy_TRADE_ORDER_BY_PRICE:
		return "price"
	case tradingv1.TradeOrderBy_TRADE_ORDER_BY_QUANTITY:
		return "quantity"
	case tradingv1.TradeOrderBy_TRADE_ORDER_BY_FEE:
		return "fee"
	default:
		return "executedAt"
	}
}

// tradePage is the page a reading of the trades takes: capped, and the page of the house when none is named.
func tradePage(limit, offset int32) (int, int) {
	if limit == 0 {
		limit = tradesPage
	}
	if limit > tradesCap {
		limit = tradesCap
	}
	return int(limit), int(offset)
}

// sideText is a side as the store holds it.
func sideText(side tradingv1.Side) string {
	if side == tradingv1.Side_SIDE_SELL {
		return store.SideSell
	}
	return store.SideBuy
}

// tradeMessage is a row of the trades table as the API carries a trade.
func tradeMessage(trade store.Trade) *tradingv1.Trade {
	message := &tradingv1.Trade{
		Id: trade.ID, OrderId: trade.OrderID, TickId: trade.TickID, UserId: trade.UserID, Symbol: trade.Symbol,
		Side:     sideMessage(trade.Side),
		Price:    &commonv1.Decimal{Value: store.Decimal(trade.Price, 2)},
		Quantity: &commonv1.Decimal{Value: store.Decimal(trade.Quantity, 8)},
		Fee:      &commonv1.Decimal{Value: store.Decimal(trade.Fee, 2)},
	}
	if trade.ExecutedAt.Valid {
		message.ExecutedAt = timestamppb.New(trade.ExecutedAt.Time.UTC())
	}
	return message
}

// tradeList is a list of rows as the API carries them.
func tradeList(trades []store.Trade) []*tradingv1.Trade {
	list := make([]*tradingv1.Trade, len(trades))
	for i, trade := range trades {
		list[i] = tradeMessage(trade)
	}
	return list
}
