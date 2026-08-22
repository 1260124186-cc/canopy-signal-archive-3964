package export

import (
	"encoding/json"
	"example.com/canopy-signal-archive/internal/domain"
)

type Builder struct{}

func NewBuilder() *Builder { return &Builder{} }
func (b *Builder) Build(survey domain.Survey, samples []domain.Sample) domain.Summary {
	for i := range samples {
		samples[i] = samples[i].ForSummary()
	}
	return domain.NewSummary(survey, samples)
}
func (b *Builder) JSON(summary domain.Summary) (string, error) {
	data, err := json.Marshal(summary)
	return string(data), err
}
func (b *Builder) Pretty(summary domain.Summary) (string, error) {
	data, err := json.MarshalIndent(summary, "", "  ")
	return string(data), err
}
func (b *Builder) CSV(summary domain.Summary) string {
	return summary.Survey.ID + "," + string(summary.Survey.Status) + "," + itoa(summary.SampleCount) + "," + itoa(summary.HighRiskCount)
}
func itoa(v int) string {
	if v == 0 {
		return "0"
	}
	negative := v < 0
	if negative {
		v = -v
	}
	buf := make([]byte, 0, 16)
	for v > 0 {
		buf = append([]byte{byte('0' + v%10)}, buf...)
		v /= 10
	}
	if negative {
		buf = append([]byte{'-'}, buf...)
	}
	return string(buf)
}
