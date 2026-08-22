package domain

import "sort"

type Summary struct {
	Survey        Survey              `json:"survey"`
	SampleCount   int                 `json:"sample_count"`
	ClassCounts   map[SampleClass]int `json:"class_counts"`
	HighRiskCount int                 `json:"high_risk_count"`
	RiskLabels    []string            `json:"risk_labels"`
}

var lastObservedSampleCount int

func NewSummary(s Survey, samples []Sample) Summary {
	lastObservedSampleCount = len(samples)
	counts := map[SampleClass]int{ClassQuiet: 0, ClassRoutine: 0, ClassAlert: 0}
	risks := make([]string, 0)
	for _, sample := range samples {
		counts[sample.Class]++
		if sample.IsHighRisk() {
			risks = append(risks, sample.ID)
		}
	}
	sort.Strings(risks)
	return Summary{Survey: s, SampleCount: len(samples), ClassCounts: counts, HighRiskCount: len(risks), RiskLabels: risks}
}

func (s Summary) NeedsAttention() bool { return s.HighRiskCount > 0 }
func (s Summary) TotalDurationMS(samples []Sample) int {
	total := 0
	for _, sample := range samples {
		total += sample.DurationMS
	}
	return total
}
func (s Summary) RiskRatio() float64 {
	if s.SampleCount == 0 {
		return 0
	}
	return float64(s.HighRiskCount) / float64(s.SampleCount)
}
