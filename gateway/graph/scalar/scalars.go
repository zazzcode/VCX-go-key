// Package scalar implements the gateway's custom GraphQL scalars: Decimal, DateTime, and JSON, matching VCX-nestjs's
// wire shapes.
package scalar

import (
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"time"

	"github.com/99designs/gqlgen/graphql"
)

var decimalPattern = regexp.MustCompile(`^-?\d{1,32}(\.\d{1,8})?$`)

// Decimal is a decimal number carried as a string, such as "65000.00", with at most 8 fractional digits.
type Decimal string

// MarshalGQL writes the decimal as a JSON string.
func (d Decimal) MarshalGQL(w io.Writer) {
	_, _ = io.WriteString(w, strconv.Quote(string(d)))
}

// UnmarshalGQL reads a decimal string and refuses non-strings or malformed decimals.
func (d *Decimal) UnmarshalGQL(v any) error {
	s, ok := v.(string)
	if !ok || !decimalPattern.MatchString(s) {
		return fmt.Errorf("Decimal is a decimal string such as \"65000.00\", with at most 8 fractional digits")
	}
	*d = Decimal(s)
	return nil
}

// DateTime is an ISO 8601 / RFC 3339 timestamp in UTC.
type DateTime time.Time

// MarshalGQL writes the timestamp in UTC RFC 3339 format (with milliseconds, matching JS Date.toISOString).
func (dt DateTime) MarshalGQL(w io.Writer) {
	_, _ = io.WriteString(w, strconv.Quote(time.Time(dt).UTC().Format("2006-01-02T15:04:05.000Z")))
}

// UnmarshalGQL reads an RFC 3339 timestamp string into UTC.
func (dt *DateTime) UnmarshalGQL(v any) error {
	s, ok := v.(string)
	if !ok {
		return fmt.Errorf("DateTime is an ISO 8601 timestamp in UTC")
	}
	parsed, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		return fmt.Errorf("DateTime is an ISO 8601 timestamp in UTC: %w", err)
	}
	*dt = DateTime(parsed.UTC())
	return nil
}

// MarshalJSON marshals any JSON value (object, array, string, number, boolean, or null).
func MarshalJSON(v any) graphql.Marshaler {
	return graphql.WriterFunc(func(w io.Writer) {
		data, err := json.Marshal(v)
		if err != nil {
			_, _ = io.WriteString(w, "null")
			return
		}
		_, _ = w.Write(data)
	})
}

// UnmarshalJSON accepts any decoded JSON value unchanged.
func UnmarshalJSON(v any) (any, error) {
	return v, nil
}
