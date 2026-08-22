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
func (m *Metrics) Samples() int    { m.mu.Lock(); defer m.mu.Unlock(); return m.samples }
func (m *Metrics) Reviews() int    { m.mu.Lock(); defer m.mu.Unlock(); return m.reviews }
func (m *Metrics) Alerts() int     { m.mu.Lock(); defer m.mu.Unlock(); return m.alerts }
func (m *Metrics) HasAlerts() bool { return m.Alerts() > 0 }
func (m *Metrics) ResetAlerts()    { m.mu.Lock(); defer m.mu.Unlock(); m.alerts = 0 }
func (m *Metrics) SnapshotValue(key string) int {
	m.mu.Lock()
	defer m.mu.Unlock()
	switch key {
	case "samples":
		return m.samples
	case "reviews":
		return m.reviews
	case "alerts":
		return m.alerts
	default:
		return 0
	}
}
func (m *Metrics) AlertRatio() float64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.samples == 0 {
		return 0
	}
	return float64(m.alerts) / float64(m.samples)
}
