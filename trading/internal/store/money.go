package store

import (
	"fmt"
	"strconv"
	"strings"
)

// Digits is how many digits of fraction an asset's minor units hold: dollars two, every coin eight, as the markets
// are coin-against-dollar.
func Digits(asset string) int {
	if asset == "USD" {
		return 2
	}
	return 8
}

// Minor is a decimal string as minor units of digits fraction: "8.20" of dollars is 820, "0.00010000" of a coin is
// 10000. A string of any other shape is not money the lab holds.
func Minor(decimal string, digits int) (int64, error) {
	notMoney := func() (int64, error) { return 0, fmt.Errorf("not a decimal of %d digits: %q", digits, decimal) }
	negative := strings.HasPrefix(decimal, "-")
	if negative {
		decimal = decimal[1:]
	}
	whole, fraction, cut := strings.Cut(decimal, ".")
	if len(fraction) > digits || cut && fraction == "" {
		return notMoney()
	}
	if !isDigits(whole) || (fraction != "" && !isDigits(fraction)) {
		return notMoney()
	}
	for len(fraction) < digits {
		fraction += "0"
	}
	units, err := strconv.ParseInt(whole+fraction, 10, 64)
	if err != nil {
		return notMoney()
	}
	if negative {
		units = -units
	}
	return units, nil
}

// Decimal is minor units of digits fraction as a decimal string: 820 of dollars is "8.20", 10000 of a coin is
// "0.00010000".
func Decimal(minor int64, digits int) string {
	negative := minor < 0
	units := minor
	if negative {
		units = -units
	}
	text := strconv.FormatInt(units, 10)
	for len(text) <= digits {
		text = "0" + text
	}
	text = text[:len(text)-digits] + "." + text[len(text)-digits:]
	if negative {
		text = "-" + text
	}
	return text
}

// isDigits says whether every character of text is a digit and text is not empty.
func isDigits(text string) bool {
	if text == "" {
		return false
	}
	for _, one := range text {
		if one < '0' || one > '9' {
			return false
		}
	}
	return true
}
