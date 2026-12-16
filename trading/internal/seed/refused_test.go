// key-only: trading/internal/seed/refused_test.go

package seed

import "testing"

// TestAStringThatIsNotMoneyIsRefused: a decimal string with a fraction longer than two digits, with no integer part,
// or with a character of its own, is not a price the lab holds. The error names the string, never a number read from it.
func TestAStringThatIsNotMoneyIsRefused(t *testing.T) {
	for _, decimal := range []string{"", "abc", "1.234", ".50", "1,50", "1.2.3", " 1", "0x10", "-1.505"} {
		if got, err := centsOf(decimal); err == nil {
			t.Errorf("%q is read as %d cents, and is not a price the lab holds", decimal, got)
		}
	}
}
