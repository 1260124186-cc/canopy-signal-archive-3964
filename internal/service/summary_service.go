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
func (s *SummaryService) Get(ctx context.Context, id string) (domain.Summary, error) {
	survey, samples, err := s.repo.Snapshot(ctx, id)
	if err != nil {
		return domain.Summary{}, err
	}
	for i := range samples {
		samples[i].Quality = 0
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
