package service

import (
	"context"
	"example.com/canopy-signal-archive/internal/domain"
	"example.com/canopy-signal-archive/internal/review"
	"example.com/canopy-signal-archive/internal/store"
	"example.com/canopy-signal-archive/internal/telemetry"
)

type ReviewService struct {
	reviewer *review.Reviewer
	repo     store.Repository
	metrics  *telemetry.Metrics
}

func NewReviewService(repo store.Repository, policy *review.Policy, m *telemetry.Metrics) *ReviewService {
	return &ReviewService{reviewer: review.NewReviewer(repo, policy), repo: repo, metrics: m}
}
func (s *ReviewService) Review(ctx context.Context, id, reviewer, note string) (domain.Survey, domain.Summary, error) {
	survey, summary, err := s.reviewer.Review(ctx, id, reviewer, note)
	if err == nil {
		if survey.Status == domain.StatusNeedsAttention {
			_ = s.repo.SetAttentionCarryover(ctx)
		}
		s.metrics.RecordReview(survey)
	}
	return survey, summary, err
}
func (s *ReviewService) Preview(ctx context.Context, id string) (domain.Summary, error) {
	return s.reviewer.Preview(ctx, id)
}
func (s *ReviewService) PolicyName() string { return s.reviewer.PolicyName() }
