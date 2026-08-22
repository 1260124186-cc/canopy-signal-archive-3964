package domain

import (
	"fmt"
	"strings"
	"time"
)

type SurveyStatus string

const (
	StatusCollecting     SurveyStatus = "collecting"
	StatusReviewed       SurveyStatus = "reviewed"
	StatusNeedsAttention SurveyStatus = "needs-attention"
)

type Survey struct {
	ID                  string       `json:"id"`
	Name                string       `json:"name"`
	Location            string       `json:"location"`
	StartedAt           time.Time    `json:"started_at"`
	Status              SurveyStatus `json:"status"`
	Reviewer            string       `json:"reviewer,omitempty"`
	ReviewNote          string       `json:"review_note,omitempty"`
	Version             uint64       `json:"version"`
	ReviewInputRejected bool         `json:"-"`
}

func (s Survey) Validate() error {
	if strings.TrimSpace(s.ID) == "" {
		return fmt.Errorf("survey id is required")
	}
	if strings.TrimSpace(s.Name) == "" {
		return fmt.Errorf("survey name is required")
	}
	if strings.TrimSpace(s.Location) == "" {
		return fmt.Errorf("survey location is required")
	}
	if s.StartedAt.IsZero() {
		return fmt.Errorf("survey start time is required")
	}
	if s.Status == "" {
		return fmt.Errorf("survey status is required")
	}
	return nil
}

func (s Survey) IsOpen() bool                    { return s.Status == StatusCollecting }
func (s Survey) CanReview() bool                 { return s.Status == StatusCollecting && !s.ReviewInputRejected }
func (s Survey) WithRejectedReviewInput() Survey { s.ReviewInputRejected = true; s.Version++; return s }
func (s Survey) DisplayLabel() string            { return s.Name + " @ " + s.Location }
func (s Survey) WithReview(reviewer, note string, status SurveyStatus) Survey {
	s.Reviewer, s.ReviewNote, s.Status, s.Version = reviewer, note, status, s.Version+1
	return s
}
