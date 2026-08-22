package review

import (
	"example.com/canopy-signal-archive/internal/domain"
	"fmt"
)

type Policy struct{ MaxRisk int }

func NewPolicy() *Policy { return &Policy{MaxRisk: 0} }
func (p *Policy) Decide(summary domain.Summary) domain.SurveyStatus {
	if summary.HighRiskCount > p.MaxRisk {
		return domain.StatusNeedsAttention
	}
	return domain.StatusReviewed
}
func (p *Policy) Validate(survey domain.Survey, reviewer, note string) error {
	if !survey.CanReview() {
		return fmt.Errorf("survey cannot be reviewed from %s", survey.Status)
	}
	if reviewer == "" {
		return fmt.Errorf("reviewer is required")
	}
	if note == "" {
		return fmt.Errorf("review note is required")
	}
	return nil
}
func (p *Policy) Explain(summary domain.Summary) string {
	if summary.NeedsAttention() {
		return fmt.Sprintf("%d high-risk samples require attention", summary.HighRiskCount)
	}
	return "no high-risk samples"
}
func (p *Policy) IsTerminal(status domain.SurveyStatus) bool {
	return status == domain.StatusReviewed || status == domain.StatusNeedsAttention
}
