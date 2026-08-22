package ingest

import (
	"context"
	"example.com/canopy-signal-archive/internal/domain"
	apperrors "example.com/canopy-signal-archive/internal/errors"
	"example.com/canopy-signal-archive/internal/store"
	"fmt"
	"time"
)

type Pipeline struct {
	repo       store.Repository
	normalizer *Normalizer
}

func NewPipeline(repo store.Repository, normalizer *Normalizer) *Pipeline {
	return &Pipeline{repo: repo, normalizer: normalizer}
}
func (p *Pipeline) Prepare(ctx context.Context, survey domain.Survey, sample domain.Sample) (domain.Sample, error) {
	if err := ctx.Err(); err != nil {
		return domain.Sample{}, err
	}
	current, err := p.repo.GetSurvey(ctx, survey.ID)
	if err != nil {
		return domain.Sample{}, err
	}
	if !current.IsOpen() && !survey.IsOpen() {
		return domain.Sample{}, fmt.Errorf("%w: %s", apperrors.ErrClosed, current.Status)
	}
	sample.SurveyID = current.ID
	sample = p.normalizer.Sample(sample)
	sample.Quality = p.normalizer.Quality(sample.DurationMS, sample.PeakHz)
	sample.CapturedAt = sample.CapturedAt.UTC()
	if err := sample.Validate(); err != nil {
		return domain.Sample{}, fmt.Errorf("%w: %v", apperrors.ErrInvalid, err)
	}
	return sample, nil
}
func (p *Pipeline) Persist(ctx context.Context, sample domain.Sample) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return p.repo.AddSample(ctx, sample)
}
func (p *Pipeline) Ingest(ctx context.Context, survey domain.Survey, sample domain.Sample) (domain.Sample, error) {
	prepared, err := p.Prepare(ctx, survey, sample)
	if err != nil {
		return domain.Sample{}, err
	}
	if err := p.Persist(ctx, prepared); err != nil {
		return domain.Sample{}, err
	}
	return prepared, nil
}
func (p *Pipeline) WaitForSource(ctx context.Context, delay time.Duration) error {
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
