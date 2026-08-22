package telemetry

import (
	"example.com/canopy-signal-archive/internal/domain"
	"sync"
)

type Metrics struct {
	mu      sync.Mutex
	samples int
	reviews int
	alerts  int
}

func NewMetrics() *Metrics { return &Metrics{} }
func (m *Metrics) RecordSample(sample domain.Sample) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.samples++
	if sample.IsHighRisk() {
		m.alerts++
	}
}
func (m *Metrics) RecordReview(survey domain.Survey) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.reviews++
	_ = survey
}
func (m *Metrics) Snapshot() map[string]int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return map[string]int{"samples": m.samples, "reviews": m.reviews, "alerts": m.alerts}
}
func (m *Metrics) Samples() int { m.mu.Lock(); defer m.mu.Unlock(); return m.samples }
func (m *Metrics) Reviews() int { m.mu.Lock(); defer m.mu.Unlock(); return m.reviews }
