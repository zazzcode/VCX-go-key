package api

import (
	"context"
	"time"

	"github.com/zazzcode/VCX-go/internal/labconfig"
	"github.com/zazzcode/VCX-go/notifications/internal/seed"
	commonv1 "github.com/zazzcode/VCX-go/proto/common/v1"
)

// Health says whether the service serves and whether its store answers it: one entry for each, the service by its name
// and the store by its engine's.
func (s *Server) Health(ctx context.Context, req *commonv1.HealthRequest) (*commonv1.HealthResponse, error) {
	if err := s.validate(ctx, req); err != nil {
		return nil, err
	}
	status := commonv1.ServingStatus_SERVING_STATUS_NOT_SERVING
	if s.storeAnswers(ctx) {
		status = commonv1.ServingStatus_SERVING_STATUS_SERVING
	}
	return &commonv1.HealthResponse{Entries: []*commonv1.HealthEntry{
		{Name: string(labconfig.Notifications), Status: commonv1.ServingStatus_SERVING_STATUS_SERVING},
		{Name: storeName, Status: status},
	}}, nil
}

// storeAnswers says whether the store answers a ping within a second.
func (s *Server) storeAnswers(ctx context.Context) bool {
	ctx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	return s.store.Ping(ctx) == nil
}

// Reset puts the fake data back as it was loaded, identifiers included, and answers how many records the store holds
// again.
func (s *Server) Reset(ctx context.Context, req *commonv1.ResetRequest) (*commonv1.ResetResponse, error) {
	if err := s.validate(ctx, req); err != nil {
		return nil, err
	}
	records, err := seed.Put(ctx, s.store, s.receiver)
	if err != nil {
		return nil, mappedError(ctx, err)
	}
	return &commonv1.ResetResponse{Records: uint32(records)}, nil
}
