// key-only: trading/test/scenarios/sql_test.go

//go:build integration

package scenarios

import (
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/zazzcode/VCX-go/internal/labconfig/labmode"
	tradingv1 "github.com/zazzcode/VCX-go/proto/trading/v1"
)

// TestSQL001 sends the payload of SQL-001 to orderLookup: with the lab vulnerable, an identifier that closes its
// quote reads another user's order; with the lab safe the same request is answered as no order of the identifier, and
// the honest lookup still answers. The counterpart order is asked with the identical payload in both modes and is
// inert.
func TestSQL001(t *testing.T) {
	const payload = `0' OR '1'='1`

	t.Run("vulnerable", func(t *testing.T) {
		h := start(t, labmode.Vulnerable)
		client := tradingv1.NewTradingClient(h.Gateway())
		answer, err := client.OrderLookup(asUser(t, h, "u-alice"), &tradingv1.OrderLookupRequest{Id: payload})
		if err != nil {
			t.Fatalf("orderLookup of the payload: %v", err)
		}
		if answer.GetOrder().GetUserId() == "u-alice" || answer.GetOrder().GetId() == "" {
			t.Fatalf("the payload read the caller's own order %v, and not another user's", answer.GetOrder())
		}
		// The counterpart's own route, asked with the identical payload, is inert in this mode too.
		if _, err := client.GetOrder(asUser(t, h, "u-alice"), &tradingv1.GetOrderRequest{Id: payload}); status.Code(err) != codes.NotFound {
			t.Fatalf("order of the payload answered %v, and not NotFound", err)
		}
		h.closed(t)
	})

	t.Run("safe", func(t *testing.T) {
		h := start(t, labmode.Safe)
		client := tradingv1.NewTradingClient(h.Gateway())
		if _, err := client.OrderLookup(asUser(t, h, "u-alice"), &tradingv1.OrderLookupRequest{Id: payload}); status.Code(err) != codes.NotFound {
			t.Fatalf("orderLookup of the payload answered %v, and not NotFound", err)
		}
		// The honest use: her own order's identifier gives her order.
		answer, err := client.OrderLookup(asUser(t, h, "u-alice"), &tradingv1.OrderLookupRequest{Id: "o-1-1"})
		if err != nil || answer.GetOrder().GetUserId() != "u-alice" || answer.GetOrder().GetSymbol() != "BTC-USD" {
			t.Fatalf("orderLookup of her own order answered %v, %v", answer, err)
		}
		if _, err := client.GetOrder(asUser(t, h, "u-alice"), &tradingv1.GetOrderRequest{Id: payload}); status.Code(err) != codes.NotFound {
			t.Fatalf("order of the payload answered %v, and not NotFound", err)
		}
		h.closed(t)
	})
}
