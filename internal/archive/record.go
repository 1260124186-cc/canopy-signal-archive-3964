package archive

import (
	"encoding/json"
	"example.com/canopy-signal-archive/internal/domain"
	"fmt"
	"strings"
	"time"
)

type Record struct {
	ID        string         `json:"id"`
	SurveyID  string         `json:"survey_id"`
	State     string         `json:"state"`
	CreatedAt time.Time      `json:"created_at"`
	Summary   domain.Summary `json:"summary"`
}

func New(summary domain.Summary, now time.Time) Record {
	return Record{ID: summary.Survey.ID + "-archive", SurveyID: summary.Survey.ID, State: string(summary.Survey.Status), CreatedAt: now.UTC(), Summary: summary}
}
func (r Record) Valid() bool {
	return r.ID != "" && r.SurveyID != "" && !r.CreatedAt.IsZero() && r.Summary.Survey.ID == r.SurveyID
}
func (r Record) JSON() ([]byte, error)   { return json.Marshal(r) }
func (r Record) Pretty() ([]byte, error) { return json.MarshalIndent(r, "", "  ") }
func (r Record) Label() string {
	return fmt.Sprintf("%s/%s/%d", r.SurveyID, r.State, r.Summary.SampleCount)
}
func (r Record) ContainsSample(id string) bool {
	for _, risk := range r.Summary.RiskLabels {
		if risk == id {
			return true
		}
	}
	return false
}
func (r Record) RiskState() string {
	if r.Summary.NeedsAttention() {
		return "attention"
	}
	return "clear"
}
func (r Record) Age(now time.Time) time.Duration { return now.Sub(r.CreatedAt) }
func (r Record) IsRecent(now time.Time, window time.Duration) bool {
	age := r.Age(now)
	return age >= 0 && age <= window
}
func (r Record) WithState(state string) Record             { r.State = strings.TrimSpace(state); return r }
func (r Record) WithSummary(summary domain.Summary) Record { r.Summary = summary; return r }
func Merge(records []Record) Record {
	if len(records) == 0 {
		return Record{}
	}
	out := records[0]
	for _, r := range records[1:] {
		out.Summary = domain.Summary{Survey: out.Summary.Survey, SampleCount: out.Summary.SampleCount + r.Summary.SampleCount, HighRiskCount: out.Summary.HighRiskCount + r.Summary.HighRiskCount, RiskLabels: append(out.Summary.RiskLabels, r.Summary.RiskLabels...)}
	}
	return out
}
