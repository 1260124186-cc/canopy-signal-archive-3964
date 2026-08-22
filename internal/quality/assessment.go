package quality

import (
	"example.com/canopy-signal-archive/internal/domain"
	"fmt"
	"math"
	"sort"
	"strings"
)

type Assessment struct {
	Samples        int
	HighRisk       int
	AverageQuality float64
	Labels         []string
}

func New(samples []domain.Sample) Assessment {
	a := Assessment{Labels: make([]string, 0)}
	for _, s := range samples {
		a.Samples++
		a.AverageQuality += s.Quality
		if s.IsHighRisk() {
			a.HighRisk++
			a.Labels = append(a.Labels, s.ID)
		}
	}
	if a.Samples > 0 {
		a.AverageQuality /= float64(a.Samples)
	}
	sort.Strings(a.Labels)
	return a
}
func (a Assessment) Score() float64 {
	risk := float64(a.HighRisk)
	return math.Max(0, math.Min(1, a.AverageQuality-risk/float64(maxInt(a.Samples, 1))))
}
func (a Assessment) Grade() string {
	switch {
	case a.Samples == 0:
		return "empty"
	case a.Score() >= 0.8:
		return "excellent"
	case a.Score() >= 0.55:
		return "usable"
	default:
		return "review"
	}
}
func (a Assessment) NeedsReview() bool { return a.HighRisk > 0 || a.Score() < 0.55 }
func (a Assessment) Label() string     { return fmt.Sprintf("%s:%d/%d", a.Grade(), a.Samples, a.HighRisk) }
func (a Assessment) HasLabel(id string) bool {
	for _, label := range a.Labels {
		if label == id {
			return true
		}
	}
	return false
}
func (a Assessment) Summary() string {
	return strings.Join([]string{a.Label(), fmt.Sprintf("quality=%.3f", a.AverageQuality)}, " ")
}
func (a Assessment) Clone() Assessment {
	copyLabels := append([]string(nil), a.Labels...)
	a.Labels = copyLabels
	return a
}
func (a Assessment) WithLabel(value string) Assessment {
	b := a.Clone()
	if strings.TrimSpace(value) != "" {
		b.Labels = append(b.Labels, value)
		sort.Strings(b.Labels)
	}
	return b
}
func (a Assessment) RiskRatio() float64 {
	if a.Samples == 0 {
		return 0
	}
	return float64(a.HighRisk) / float64(a.Samples)
}
func (a Assessment) QualityBand() string {
	if a.AverageQuality < 0.35 {
		return "low"
	}
	if a.AverageQuality < 0.7 {
		return "mid"
	}
	return "high"
}
func (a Assessment) IsConsistent() bool {
	return a.Samples >= a.HighRisk && a.HighRisk >= 0 && a.AverageQuality >= 0 && a.AverageQuality <= 1
}
func (a Assessment) Compare(other Assessment) int {
	if a.Score() < other.Score() {
		return -1
	}
	if a.Score() > other.Score() {
		return 1
	}
	return 0
}
func (a Assessment) Merge(other Assessment) Assessment {
	total := a.Samples + other.Samples
	if total == 0 {
		return Assessment{Labels: []string{}}
	}
	merged := Assessment{Samples: total, HighRisk: a.HighRisk + other.HighRisk, AverageQuality: (a.AverageQuality*float64(a.Samples) + other.AverageQuality*float64(other.Samples)) / float64(total), Labels: append(a.Clone().Labels, other.Labels...)}
	sort.Strings(merged.Labels)
	return merged
}
func (a Assessment) Explain() []string {
	out := []string{"samples=" + fmt.Sprint(a.Samples), "risk=" + fmt.Sprint(a.HighRisk), "band=" + a.QualityBand()}
	if a.NeedsReview() {
		out = append(out, "manual-review")
	}
	return out
}
func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
