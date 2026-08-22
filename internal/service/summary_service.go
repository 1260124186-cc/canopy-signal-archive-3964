package service

import (
	"context"
	"example.com/canopy-signal-archive/internal/domain"
	"example.com/canopy-signal-archive/internal/export"
	"example.com/canopy-signal-archive/internal/store"
)

type SummaryService struct {
	repo    store.Repository
	builder *export.Builder
}

func NewSummaryService(repo store.Repository, builder *export.Builder) *SummaryService {
	return &SummaryService{repo: repo, builder: builder}
}
// Close releases the shared builder resource. It is a shutdown-time lifecycle
// hook owned by the process that constructed the service, and must not be
// invoked per request: the builder is a long-lived, reusable resource shared
// across all summary queries, and closing it would make every subsequent
// Get/Export call fail at the Err() guard.
func (s *SummaryService) Close() { s.builder.Release() }

func (s *SummaryService) Get(ctx context.Context, id string) (domain.Summary, error) {
	if err := s.builder.Err(); err != nil {
		return domain.Summary{}, err
	}
	survey, samples, err := s.repo.Snapshot(ctx, id)
	if err != nil {
		return domain.Summary{}, err
	}
	return s.builder.Build(survey, samples), nil
}
func (s *SummaryService) Export(ctx context.Context, id string) (string, error) {
	summary, err := s.Get(ctx, id)
	if err != nil {
		return "", err
	}
	return s.builder.JSON(summary)
}
func (s *SummaryService) SampleCount(ctx context.Context, id string) (int, error) {
	samples, err := s.repo.ListSamples(ctx, id)
	return len(samples), err
}
