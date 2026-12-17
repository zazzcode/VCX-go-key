package delivery

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/zazzcode/VCX-go/internal/labnet"
)

// A FeedAlert is one alert of a feed as the feed writes it: a market, a side and a level.
type FeedAlert struct {
	Symbol    string `json:"symbol"`
	Direction string `json:"direction"`
	Threshold string `json:"threshold"`
}

// ParseFeed is the alerts a feed's content holds: a JSON array of them, each a market, a side and a level. What is not
// that is refused.
func ParseFeed(body []byte) ([]FeedAlert, error) {
	var feed []FeedAlert
	if err := json.Unmarshal(body, &feed); err != nil {
		return nil, fmt.Errorf("delivery: the feed: %w", err)
	}
	for _, alert := range feed {
		if alert.Symbol == "" || (alert.Direction != "ABOVE" && alert.Direction != "BELOW") || alert.Threshold == "" {
			return nil, fmt.Errorf("delivery: the feed holds an alert that is not one: %q %q %q", alert.Symbol, alert.Direction, alert.Threshold)
		}
	}
	return feed, nil
}

// Get reads what is at the URL and answers it, through the lab's own transport: an address outside the origins the
// run allows is refused before it is dialed.
func (c *Client) Get(ctx context.Context, url string) (string, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", fmt.Errorf("delivery: the URL: %w", err)
	}
	response, err := c.http.Do(request)
	if err != nil {
		if errors.Is(err, labnet.ErrBlocked) {
			return "", fmt.Errorf("%w: %s", ErrNotReachable, url)
		}
		return "", fmt.Errorf("delivery: reading %s: %w", url, err)
	}
	defer response.Body.Close()
	body, err := io.ReadAll(io.LimitReader(response.Body, readAtMost))
	if err != nil {
		return "", fmt.Errorf("delivery: reading %s: %w", url, err)
	}
	if response.StatusCode < 200 || response.StatusCode > 299 {
		return string(body), fmt.Errorf("delivery: %s answered %d", url, response.StatusCode)
	}
	return string(body), nil
}
