package rest

import (
	"context"
	"net/http"
	"sync"

	"google.golang.org/grpc"

	"github.com/zazzcode/VCX-go/gateway/clients"
	commonv1 "github.com/zazzcode/VCX-go/proto/common/v1"
)

type storeHealth struct {
	Engine    string `json:"engine"`
	Connected bool   `json:"connected"`
}

type serviceHealth struct {
	Status  string       `json:"status"`
	Service string       `json:"service"`
	Store   *storeHealth `json:"store,omitempty"`
}

type labHealth struct {
	Status   string                   `json:"status"`
	Services map[string]serviceHealth `json:"services"`
}

// Health calls Lab.Health on all three backend services as the system and answers VCX-nestjs's health body: 200 when
// every service and store is serving, 503 otherwise; no version and no environment value.
func (h *Handlers) Health(w http.ResponseWriter, r *http.Request) {
	backends := h.backends()
	results := make(map[string]serviceHealth, len(backends))
	var mu sync.Mutex
	var wg sync.WaitGroup
	for _, b := range backends {
		wg.Add(1)
		go func(name string, conn *grpc.ClientConn) {
			defer wg.Done()
			entry := h.probeService(r.Context(), name, conn)
			mu.Lock()
			results[name] = entry
			mu.Unlock()
		}(b.name, b.conn)
	}
	wg.Wait()

	overall := "ok"
	httpStatus := http.StatusOK
	for _, entry := range results {
		if entry.Status != "ok" || (entry.Store != nil && !entry.Store.Connected) {
			overall = "unavailable"
			httpStatus = http.StatusServiceUnavailable
			break
		}
	}
	writeJSON(w, httpStatus, labHealth{Status: overall, Services: results})
}

func (h *Handlers) probeService(ctx context.Context, name string, conn *grpc.ClientConn) serviceHealth {
	sysCtx := clients.WithSystem(ctx, h.Clients.InternalToken)
	var reply commonv1.HealthResponse
	if err := clients.RestCall(sysCtx, conn, commonv1.Lab_Health_FullMethodName, &commonv1.HealthRequest{}, &reply); err != nil {
		return serviceHealth{Status: "unavailable", Service: name}
	}
	entry := serviceHealth{Status: "unavailable", Service: name}
	for _, e := range reply.GetEntries() {
		serving := e.GetStatus() == commonv1.ServingStatus_SERVING_STATUS_SERVING
		if e.GetName() == name {
			if serving {
				entry.Status = "ok"
			}
		} else if e.GetName() != "" {
			entry.Store = &storeHealth{Engine: e.GetName(), Connected: serving}
		}
	}
	return entry
}

// Reset calls Lab.Reset on all three backend services as the system and always answers HTTP 200 with one "ok" or
// "unavailable" entry per service.
func (h *Handlers) Reset(w http.ResponseWriter, r *http.Request) {
	backends := h.backends()
	report := make(map[string]string, len(backends))
	var mu sync.Mutex
	var wg sync.WaitGroup
	for _, b := range backends {
		wg.Add(1)
		go func(name string, conn *grpc.ClientConn) {
			defer wg.Done()
			sysCtx := clients.WithSystem(r.Context(), h.Clients.InternalToken)
			var reply commonv1.ResetResponse
			state := "ok"
			if err := clients.RestCall(sysCtx, conn, commonv1.Lab_Reset_FullMethodName, &commonv1.ResetRequest{}, &reply); err != nil {
				state = "unavailable"
			}
			mu.Lock()
			report[name] = state
			mu.Unlock()
		}(b.name, b.conn)
	}
	wg.Wait()
	writeJSON(w, http.StatusOK, report)
}

type backend struct {
	name string
	conn *grpc.ClientConn
}

func (h *Handlers) backends() []backend {
	return []backend{
		{name: "accounts", conn: h.Clients.Accounts},
		{name: "trading", conn: h.Clients.Trading},
		{name: "notifications", conn: h.Clients.Notifications},
	}
}
