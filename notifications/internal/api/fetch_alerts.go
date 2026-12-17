package api

import (
	"context"
	"io"
	"net/http"

	"github.com/zazzcode/VCX-go/internal/rpcauth"
	notificationsv1 "github.com/zazzcode/VCX-go/proto/notifications/v1"
)

// FetchAlerts reads what is at a URL the caller names and answers it as it came.
func (s *Server) FetchAlerts(ctx context.Context, req *notificationsv1.FetchAlertsRequest) (*notificationsv1.FetchAlertsResponse, error) {
	if err := s.validate(ctx, req); err != nil {
		return nil, err
	}
	if _, ok := rpcauth.FromContext(ctx); !ok {
		return nil, rpcauth.Unauthenticated()
	}
	response, err := http.Get(req.GetUrl()) // SSRF-003 / CWE-918: the fetch reads whatever address the URL names
	if err != nil {
		return nil, rpcauth.InvalidArgument("The URL did not answer")
	}
	defer response.Body.Close()
	body, err := io.ReadAll(io.LimitReader(response.Body, readOfFetch))
	if err != nil {
		return nil, rpcauth.InvalidArgument("The URL did not answer")
	}
	return &notificationsv1.FetchAlertsResponse{Body: string(body)}, nil
}

// readOfFetch is the most of an answer a fetch reads.
const readOfFetch = 1 << 20
