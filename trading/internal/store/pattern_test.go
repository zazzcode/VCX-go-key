// key-only: trading/internal/store/pattern_test.go

package store

import "testing"

// TestTheTextsWildcardsAreEscapedInThePattern: each character that would be a wildcard of the LIKE pattern, or its
// escape, is escaped in the text's stead, so that the pattern's wildcards are the two the store puts around the text.
func TestTheTextsWildcardsAreEscapedInThePattern(t *testing.T) {
	for text, want := range map[string]string{
		"USD": "USD", "%": `\%`, "_": `\_`, `\`: `\\`, "100%": `100\%`, `a_b`: `a\_b`,
		`BTC%") OR ("1"="1`: `BTC\%") OR ("1"="1`, `\_`: `\\\_`,
	} {
		if got := likeText(text); got != want {
			t.Errorf("the text %q is put into the pattern as %q, and not as %q", text, got, want)
		}
	}
}
