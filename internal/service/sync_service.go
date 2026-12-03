package service

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/intechsysdev/eva-api-go/internal/domain"
)

// SourceReader defines the contract to fetch data from the Source API.
type SourceReader interface {
	FetchResource(ctx context.Context, id string) (*domain.SourceResource, error)
}

// TargetWriter defines the contract to send data to the Target API.
type TargetWriter interface {
	PushResource(ctx context.Context, payload domain.TargetResource) error
}

// SyncService orchestrates data retrieval, transformation, and delivery between APIs.
type SyncService struct {
	source SourceReader
	target TargetWriter
	logger *slog.Logger
}

// NewSyncService creates a new SyncService.
func NewSyncService(source SourceReader, target TargetWriter, logger *slog.Logger) *SyncService {
	return &SyncService{
		source: source,
		target: target,
		logger: logger,
	}
}

// SyncResource fetches a resource from Source API, transforms it, and sends it to Target API.
func (s *SyncService) SyncResource(ctx context.Context, req domain.SyncRequest) (*domain.SyncResult, error) {
	if req.ResourceID == "" {
		return nil, fmt.Errorf("resource_id is required")
	}

	srcData, err := s.source.FetchResource(ctx, req.ResourceID)
	if err != nil {
		return nil, fmt.Errorf("fetch from source api: %w", err)
	}

	// Transform Source API model into Target API model.
	targetPayload := domain.TargetResource{
		ExternalID: srcData.ID,
		Title:      srcData.Name,
		Data:       srcData.Payload,
	}

	if err := s.target.PushResource(ctx, targetPayload); err != nil {
		return nil, fmt.Errorf("push to target api: %w", err)
	}

	s.logger.Info("resource_synced", slog.String("resource_id", req.ResourceID))

	return &domain.SyncResult{
		ResourceID: req.ResourceID,
		Status:     "synced",
	}, nil
}
