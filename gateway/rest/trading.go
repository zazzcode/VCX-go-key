package rest

import "net/http"

// Step 1 stubs for trading REST routes (deposits, ticks, withdrawals, orders, and reports).
func (h *Handlers) AdminDeposit(w http.ResponseWriter, r *http.Request)        { NotImplemented(w, r) }
func (h *Handlers) AdminTickPrices(w http.ResponseWriter, r *http.Request)     { NotImplemented(w, r) }
func (h *Handlers) Withdraw(w http.ResponseWriter, r *http.Request)            { NotImplemented(w, r) }
func (h *Handlers) ReplaceOrderMemo(w http.ResponseWriter, r *http.Request)    { NotImplemented(w, r) }
func (h *Handlers) PatchOrder(w http.ResponseWriter, r *http.Request)          { NotImplemented(w, r) }
func (h *Handlers) ListReports(w http.ResponseWriter, r *http.Request)         { NotImplemented(w, r) }
func (h *Handlers) GetReport(w http.ResponseWriter, r *http.Request)           { NotImplemented(w, r) }
func (h *Handlers) ReportFile(w http.ResponseWriter, r *http.Request)          { NotImplemented(w, r) }
func (h *Handlers) ReportFiles(w http.ResponseWriter, r *http.Request)         { NotImplemented(w, r) }
func (h *Handlers) TradesCSV(w http.ResponseWriter, r *http.Request)           { NotImplemented(w, r) }
func (h *Handlers) TradesJSON(w http.ResponseWriter, r *http.Request)          { NotImplemented(w, r) }
func (h *Handlers) TradesRawCSV(w http.ResponseWriter, r *http.Request)        { NotImplemented(w, r) }
func (h *Handlers) ImportBundle(w http.ResponseWriter, r *http.Request)        { NotImplemented(w, r) }
func (h *Handlers) ImportBundleChecked(w http.ResponseWriter, r *http.Request) { NotImplemented(w, r) }
