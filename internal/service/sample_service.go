package service

import (
	"context"
	"example.com/canopy-signal-archive/internal/classify"
	"example.com/canopy-signal-archive/internal/domain"
	"example.com/canopy-signal-archive/internal/ids"
	"example.com/canopy-signal-archive/internal/ingest"
	"example.com/canopy-signal-archive/internal/store"
	"example.com/canopy-signal-archive/internal/telemetry"
	"example.com/canopy-signal-archive/internal/validation"
	"time"
)

type SampleService struct {
	repo     store.Repository
	pipeline *ingest.Pipeline
	catalog  *classify.Catalog
	ids      *ids.Generator
	metrics  *telemetry.Metrics
}

func NewSampleService(repo store.Repository, n *ingest.Normalizer, c *classify.Catalog, m *telemetry.Metrics) *SampleService {
	return &SampleService{repo: repo, pipeline: ingest.NewPipeline(repo, n), catalog: c, ids: ids.NewGenerator(), metrics: m}
}
func (s *SampleService) Add(ctx context.Context, surveyID, sensor string, duration, peak int) (domain.Sample, error) {
	if err := validation.SampleInput(sensor, duration, peak); err != nil {
		return domain.Sample{}, err
	}
	survey, err := s.repo.GetSurvey(ctx, surveyID)
	if err != nil {
		return domain.Sample{}, err
	}
	// Alert metrics are observational only: a high-risk sample is recorded for
	// review and triage, never treated as a process-wide ingestion failure.
	sample := domain.Sample{ID: s.ids.SampleID(), SurveyID: surveyID, Sensor: sensor, DurationMS: duration, PeakHz: peak, CapturedAt: time.Now().UTC()}
	sample, err = s.pipeline.Ingest(ctx, survey, sample)
	if err != nil {
		return domain.Sample{}, err
	}
	sample = s.catalog.Classify(sample)
	s.metrics.RecordSample(sample)
	return sample, nil
}
func (s *SampleService) List(ctx context.Context, id string) ([]domain.Sample, error) {
	return s.repo.ListSamples(ctx, id)
}
func (s *SampleService) Reclassify(ctx context.Context, id string) ([]domain.Sample, error) {
	return s.catalog.Reclassify(ctx, s.repo, id)
}
func (s *SampleService) Wait(ctx context.Context, d time.Duration) error {
	return s.pipeline.WaitForSource(ctx, d)
}
