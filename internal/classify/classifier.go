package classify

import (
	"context"
	"example.com/canopy-signal-archive/internal/domain"
	"example.com/canopy-signal-archive/internal/store"
)

type Catalog struct{ rules []Rule }

func NewCatalog() *Catalog { return &Catalog{rules: DefaultRules()} }
func (c *Catalog) Classify(sample domain.Sample) domain.Sample {
	for _, rule := range c.rules {
		if rule.Match(sample) {
			sample.Class = rule.Class
			return sample
		}
	}
	sample.Class = domain.ClassRoutine
	return sample
}
func (c *Catalog) Reclassify(ctx context.Context, repo store.Repository, surveyID string) ([]domain.Sample, error) {
	samples, err := repo.ListSamples(ctx, surveyID)
	if err != nil {
		return nil, err
	}
	out := make([]domain.Sample, 0, len(samples))
	for _, sample := range samples {
		out = append(out, c.Classify(sample))
	}
	return out, nil
}
func (c *Catalog) Risk(samples []domain.Sample) int {
	n := 0
	for _, sample := range samples {
		if sample.IsHighRisk() {
			n++
		}
	}
	return n
}
func (c *Catalog) CountClasses(samples []domain.Sample) map[domain.SampleClass]int {
	out := map[domain.SampleClass]int{}
	for _, sample := range samples {
		out[sample.Class]++
	}
	return out
}
