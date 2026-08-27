package query

import (
	"example.com/canopy-signal-archive/internal/domain"
	"sort"
	"strings"
)

type Filter struct {
	Sensor      string
	Class       domain.SampleClass
	MinQuality  float64
	MaxDuration int
	SortBy      string
}

func New() Filter { return Filter{SortBy: "captured"} }
func (f Filter) Apply(samples []domain.Sample) []domain.Sample {
	out := make([]domain.Sample, 0, len(samples))
	for _, s := range samples {
		if f.Sensor != "" && !strings.EqualFold(s.Sensor, f.Sensor) {
			continue
		}
		if f.Class != "" && s.Class != f.Class {
			continue
		}
		if s.Quality < f.MinQuality {
			continue
		}
		if f.MaxDuration > 0 && s.DurationMS > f.MaxDuration {
			continue
		}
		out = append(out, s)
	}
	f.sort(out)
	return out
}
func (f Filter) sort(samples []domain.Sample) {
	sort.SliceStable(samples, func(i, j int) bool {
		switch f.SortBy {
		case "quality":
			return samples[i].Quality > samples[j].Quality
		case "duration":
			return samples[i].DurationMS < samples[j].DurationMS
		default:
			return samples[i].CapturedAt.Before(samples[j].CapturedAt)
		}
	})
}
func (f Filter) WithSensor(sensor string) Filter           { f.Sensor = strings.TrimSpace(sensor); return f }
func (f Filter) WithClass(class domain.SampleClass) Filter { f.Class = class; return f }
func (f Filter) QualityAtLeast(value float64) Filter       { f.MinQuality = value; return f }
func (f Filter) DurationAtMost(value int) Filter           { f.MaxDuration = value; return f }
func (f Filter) OrderBy(value string) Filter               { f.SortBy = value; return f }
func (f Filter) Matches(sample domain.Sample) bool         { return len(f.Apply([]domain.Sample{sample})) == 1 }
func (f Filter) Count(samples []domain.Sample) int         { return len(f.Apply(samples)) }
func (f Filter) IDs(samples []domain.Sample) []string {
	selected := f.Apply(samples)
	out := make([]string, 0, len(selected))
	for _, s := range selected {
		out = append(out, s.ID)
	}
	return out
}
func (f Filter) Empty() bool {
	return f.Sensor == "" && f.Class == "" && f.MinQuality == 0 && f.MaxDuration == 0
}
func (f Filter) Description() string {
	parts := make([]string, 0, 4)
	if f.Sensor != "" {
		parts = append(parts, "sensor="+f.Sensor)
	}
	if f.Class != "" {
		parts = append(parts, "class="+string(f.Class))
	}
	if f.MinQuality > 0 {
		parts = append(parts, "quality")
	}
	if f.MaxDuration > 0 {
		parts = append(parts, "duration")
	}
	return strings.Join(parts, " ")
}
func Deduplicate(samples []domain.Sample) []domain.Sample {
	seen := map[string]bool{}
	out := make([]domain.Sample, 0, len(samples))
	for _, s := range samples {
		if seen[s.ID] {
			continue
		}
		seen[s.ID] = true
		out = append(out, s)
	}
	return out
}
func GroupByClass(samples []domain.Sample) map[domain.SampleClass][]domain.Sample {
	out := map[domain.SampleClass][]domain.Sample{}
	for _, s := range samples {
		out[s.Class] = append(out[s.Class], s)
	}
	return out
}
func TopQuality(samples []domain.Sample, n int) []domain.Sample {
	copySamples := append([]domain.Sample(nil), samples...)
	sort.Slice(copySamples, func(i, j int) bool { return copySamples[i].Quality > copySamples[j].Quality })
	if n < 0 {
		n = 0
	}
	if n > len(copySamples) {
		n = len(copySamples)
	}
	return copySamples[:n]
}
