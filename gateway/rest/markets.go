package rest

import (
	"net/http"

	"github.com/zazzcode/VCX-go/gateway/clients"
	tradingv1 "github.com/zazzcode/VCX-go/proto/trading/v1"
)

type marketPriceJSON struct {
	Symbol         string `json:"symbol"`
	ReferencePrice string `json:"referencePrice"`
}

type tickerJSON struct {
	Markets []marketPriceJSON `json:"markets"`
}

// Ticker serves GET /api/v1/markets/ticker by calling trading.ListMarkets and answering VCX-nestjs's ticker body.
func (h *Handlers) Ticker(w http.ResponseWriter, r *http.Request) {
	h.serveTicker(w, r)
}

// PartnerTicker serves GET /api/v1/partner/ticker by calling trading.ListMarkets without reflecting arbitrary Origin
// headers.
func (h *Handlers) PartnerTicker(w http.ResponseWriter, r *http.Request) {
	h.serveTicker(w, r)
}

func (h *Handlers) serveTicker(w http.ResponseWriter, r *http.Request) {
	var reply tradingv1.ListMarketsResponse
	if err := clients.RestCall(r.Context(), h.Clients.Trading, tradingv1.Trading_ListMarkets_FullMethodName, &tradingv1.ListMarketsRequest{}, &reply); err != nil {
		writeGRPCError(w, err)
		return
	}
	markets := make([]marketPriceJSON, len(reply.GetMarkets()))
	for i, m := range reply.GetMarkets() {
		markets[i] = marketPriceJSON{
			Symbol:         m.GetSymbol(),
			ReferencePrice: m.GetReferencePrice().GetValue(),
		}
	}
	writeJSON(w, http.StatusOK, tickerJSON{Markets: markets})
}

// Step 1 stubs for the public ticker and diagnostics routes.
func (h *Handlers) PublicTicker(w http.ResponseWriter, r *http.Request)      { NotImplemented(w, r) }
func (h *Handlers) PublicDiagnostics(w http.ResponseWriter, r *http.Request) { NotImplemented(w, r) }
