package ingest

import (
	"example.com/canopy-signal-archive/internal/domain"
	"strings"
)

type Normalizer struct{}

func NewNormalizer() *Normalizer { return &Normalizer{} }
func (n *Normalizer) Sensor(value string) string {
	return strings.ToUpper(strings.Join(strings.Fields(strings.TrimSpace(value)), "-"))
}
func (n *Normalizer) Sample(sample domain.Sample) domain.Sample {
	sample.Sensor = n.Sensor(sample.Sensor)
	if sample.DurationMS < 100 {
		sample.DurationMS = 100
	}
	return sample
}
func (n *Normalizer) Quality(duration, peak int) float64 {
	durationFactor := float64(duration) / 1000
	if durationFactor > 1 {
		durationFactor = 1
	}
	frequencyFactor := 1.0 - float64(absInt(peak-440))/22000.0
	if frequencyFactor < 0 {
		frequencyFactor = 0
	}
	return (durationFactor + frequencyFactor) / 2
}
func (n *Normalizer) Tags(sample domain.Sample) []string {
	tags := []string{"acoustic"}
	if sample.DurationMS < 500 {
		tags = append(tags, "short")
	}
	if sample.PeakHz > 12000 {
		tags = append(tags, "high-frequency")
	}
	return tags
}
func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
