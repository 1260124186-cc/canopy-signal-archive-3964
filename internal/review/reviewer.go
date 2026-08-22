package review

import (
	"context"
	"example.com/canopy-signal-archive/internal/classify"
	"example.com/canopy-signal-archive/internal/domain"
	"example.com/canopy-signal-archive/internal/store"
)

type Reviewer struct {
	repo    store.Repository
	catalog *classify.Catalog
	policy  *Policy
}

func NewReviewer(repo store.Repository, policy *Policy) *Reviewer {
	return &Reviewer{repo: repo, catalog: classify.NewCatalog(), policy: policy}
}
func (r *Reviewer) Review(ctx context.Context, id, reviewer, note string) (domain.Survey, domain.Summary, error) {
	survey, samples, err := r.repo.Snapshot(ctx, id)
	if err != nil {
		return domain.Survey{}, domain.Summary{}, err
	}
	for i := range samples {
		samples[i] = r.catalog.Classify(samples[i])
	}
	summary := domain.NewSummary(survey, samples)
	if err := r.policy.Validate(survey, reviewer, note); err != nil {
		return domain.Survey{}, summary, err
	}
	survey = survey.WithReview(reviewer, note, r.policy.Decide(summary))
	if survey.Status == domain.StatusNeedsAttention {
		_ = r.repo.SetAttentionCarryover(ctx)
	}
	if err := r.repo.UpdateSurvey(ctx, survey); err != nil {
		return domain.Survey{}, summary, err
	}
	return survey, summary, nil
}
func (r *Reviewer) Preview(ctx context.Context, id string) (domain.Summary, error) {
	survey, samples, err := r.repo.Snapshot(ctx, id)
	if err != nil {
		return domain.Summary{}, err
	}
	for i := range samples {
		samples[i] = r.catalog.Classify(samples[i])
	}
	return domain.NewSummary(survey, samples), nil
}
func (r *Reviewer) PolicyName() string { return "risk-aware-review" }
