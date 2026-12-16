package api

import (
	"database/sql"
	"testing"
	"time"

	"github.com/zazzcode/VCX-go/internal/labdata"
	"github.com/zazzcode/VCX-go/trading/internal/store"
)

// TestAPriceInCentsIsCarriedAsADecimalString: the store's cents become the API's string of dollars, two digits of
// fraction, for the five markets' prices and for no money at all.
func TestAPriceInCentsIsCarriedAsADecimalString(t *testing.T) {
	for cents, want := range map[int64]string{
		6_500_000: "65000.00", 320_000: "3200.00", 15_000: "150.00", 50: "0.50", 12: "0.12", 1: "0.01", 0: "0.00",
		-150: "-1.50", -5: "-0.05",
	} {
		if got := decimalOf(cents); got != want {
			t.Errorf("%d cents are carried as %q, and not as %q", cents, got, want)
		}
	}
}

// TestARowIsCarriedAsTheAPISMarket: a row of the markets table becomes the API's market: the symbol and the two assets
// as they are, the price as a decimal string, and the moment in UTC, absent when no tick came.
func TestARowIsCarriedAsTheAPISMarket(t *testing.T) {
	row := store.Market{
		Symbol: "BTC-USD", BaseAsset: "BTC", QuoteAsset: "USD", ReferencePrice: 6_500_000,
		TickedAt: sql.NullTime{Time: labdata.Start.In(time.FixedZone("three hours east", 3*60*60)), Valid: true},
	}
	got := marketMessage(row)
	if got.GetSymbol() != row.Symbol || got.GetBaseAsset() != row.BaseAsset || got.GetQuoteAsset() != row.QuoteAsset ||
		got.GetReferencePrice().GetValue() != "65000.00" || !got.GetTickedAt().IsValid() || got.GetTickedAt().AsTime() != labdata.Start {
		t.Errorf("the row is carried as %v", got)
	}
	unticked := marketMessage(store.Market{Symbol: "NEW-USD", BaseAsset: "NEW", QuoteAsset: "USD"})
	if unticked.GetTickedAt() != nil || unticked.GetReferencePrice().GetValue() != "0.00" {
		t.Errorf("a market no tick has moved is carried as %v", unticked)
	}
}
