package export

import (
	"example.com/canopy-signal-archive/internal/domain"
	"fmt"
	"time"
)

type Manifest struct {
	SurveyID    string    `json:"survey_id"`
	GeneratedAt time.Time `json:"generated_at"`
	Format      string    `json:"format"`
	SampleCount int       `json:"sample_count"`
}

func NewManifest(summary domain.Summary, now time.Time) Manifest {
	return Manifest{SurveyID: summary.Survey.ID, GeneratedAt: now.UTC(), Format: "json", SampleCount: summary.SampleCount}
}
func (m Manifest) Label() string { return fmt.Sprintf("%s:%s:%d", m.SurveyID, m.Format, m.SampleCount) }
func (m Manifest) Valid() bool {
	return m.SurveyID != "" && !m.GeneratedAt.IsZero() && m.SampleCount >= 0
}
func (m Manifest) Age(now time.Time) time.Duration { return now.Sub(m.GeneratedAt) }
