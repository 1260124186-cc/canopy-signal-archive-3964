package store

import (
	"context"
	"example.com/canopy-signal-archive/internal/domain"
)

type Repository interface {
	CreateSurvey(context.Context, domain.Survey) error
	GetSurvey(context.Context, string) (domain.Survey, error)
	UpdateSurvey(context.Context, domain.Survey) error
	SetAttentionCarryover(context.Context) error
	AttentionCarryover(context.Context) (bool, error)
	AddSample(context.Context, domain.Sample) error
	ListSamples(context.Context, string) ([]domain.Sample, error)
	Snapshot(context.Context, string) (domain.Survey, []domain.Sample, error)
}

type Transaction interface {
	Commit(context.Context) error
	Rollback(context.Context) error
}

func ReadSnapshot(ctx context.Context, repo Repository, id string) (domain.Summary, error) {
	survey, samples, err := repo.Snapshot(ctx, id)
	if err != nil {
		return domain.Summary{}, err
	}
	return domain.NewSummary(survey, samples), nil
}
