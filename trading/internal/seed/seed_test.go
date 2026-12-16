package seed

import (
	"testing"

	"github.com/zazzcode/VCX-go/internal/labdata"
)

// TestTheFakeDataIsTheFiveMarketsInCents: the fake data is the first lab's, with each reference price of
// internal/labdata as the cents the store holds and the one moment every record carries.
func TestTheFakeDataIsTheFiveMarketsInCents(t *testing.T) {
	records, err := markets()
	if err != nil {
		t.Fatalf("markets: %v", err)
	}
	fake := labdata.Markets()
	if len(records) != len(fake) {
		t.Fatalf("the fake data holds %d markets, and internal/labdata %d", len(records), len(fake))
	}
	want := map[string]int64{"BTC-USD": 6_500_000, "ETH-USD": 320_000, "SOL-USD": 15_000, "XRP-USD": 50, "DOGE-USD": 12}
	for i, record := range records {
		if record.Symbol != fake[i].Symbol || record.BaseAsset != fake[i].BaseAsset || record.QuoteAsset != fake[i].QuoteAsset ||
			!record.TickedAt.Valid || record.TickedAt.Time != labdata.Start {
			t.Errorf("market %d is %+v, and not the fake %s", i, record, fake[i].Symbol)
		}
		if record.ReferencePrice != want[record.Symbol] {
			t.Errorf("%s starts at %d cents, and not at %d", record.Symbol, record.ReferencePrice, want[record.Symbol])
		}
	}
}

// TestADecimalStringOfDollarsIsCents: a whole number, one digit of fraction and two are read as two.
func TestADecimalStringOfDollarsIsCents(t *testing.T) {
	for decimal, want := range map[string]int64{"65000.00": 6_500_000, "0.50": 50, "0.12": 12, "5": 500, "0.5": 50, "1.2": 120, "0": 0} {
		if got, err := centsOf(decimal); err != nil || got != want {
			t.Errorf("%q is %d cents, %v, and not %d", decimal, got, err, want)
		}
	}
}
