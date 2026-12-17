package store

import "testing"

// TestADecimalIsMinorUnits: a decimal string of dollars or of a coin is its minor units, and the minor units are the
// decimal string again, with the digits of fraction named; a string of any other shape is not money the lab holds.
func TestADecimalIsMinorUnits(t *testing.T) {
	for _, c := range []struct {
		decimal string
		digits  int
		minor   int64
	}{
		{"8.20", 2, 820}, {"8.2", 2, 820}, {"0.00", 2, 0}, {"65000.00", 2, 6_500_000},
		{"-500.00", 2, -50_000}, {"0.00010000", 8, 10_000}, {"1", 8, 100_000_000},
		{"0.50", 2, 50}, {"-0.50", 2, -50}, {"30000000.00000000", 8, 3_000_000_000_000_000},
	} {
		minor, err := Minor(c.decimal, c.digits)
		if err != nil || minor != c.minor {
			t.Errorf("Minor(%q, %d) = %d, %v; %d was expected", c.decimal, c.digits, minor, err, c.minor)
			continue
		}
		back := Decimal(minor, c.digits)
		again, err := Minor(back, c.digits)
		if err != nil || again != c.minor {
			t.Errorf("the minor units %d are written %q and read back %d, %v; %d was expected", c.minor, back, again, err, c.minor)
		}
	}
	for _, not := range []struct {
		decimal string
		digits  int
	}{{"8.200", 2}, {"", 2}, {"8.", 2}, {".5", 2}, {"eight", 2}, {"8,20", 2}, {"+8.20", 2}, {"--8.20", 2}} {
		if minor, err := Minor(not.decimal, not.digits); err == nil {
			t.Errorf("Minor(%q, %d) = %d, and not the refusal it is to be", not.decimal, not.digits, minor)
		}
	}
}

// TestMinorUnitsAreADecimalOfTheirDigits: minor units are written with exactly the digits of fraction their asset
// holds, sign and all.
func TestMinorUnitsAreADecimalOfTheirDigits(t *testing.T) {
	for _, c := range []struct {
		minor   int64
		digits  int
		decimal string
	}{{820, 2, "8.20"}, {0, 2, "0.00"}, {-50_000, 2, "-500.00"}, {10_000, 8, "0.00010000"},
		{3_000_000_000, 8, "30.00000000"}, {-1, 2, "-0.01"}, {5, 8, "0.00000005"}, {99, 2, "0.99"}} {
		if got := Decimal(c.minor, c.digits); got != c.decimal {
			t.Errorf("Decimal(%d, %d) = %q, and not %q", c.minor, c.digits, got, c.decimal)
		}
	}
}

// TestDigitsOfAnAsset: dollars hold two digits of fraction, every coin eight.
func TestDigitsOfAnAsset(t *testing.T) {
	for asset, digits := range map[string]int{"USD": 2, "BTC": 8, "DOGE": 8, "": 8} {
		if got := Digits(asset); got != digits {
			t.Errorf("Digits(%q) = %d, and not %d", asset, got, digits)
		}
	}
}
