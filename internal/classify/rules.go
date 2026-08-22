package classify

import "example.com/canopy-signal-archive/internal/domain"

type Rule struct {
	Name  string
	Class domain.SampleClass
	Match func(domain.Sample) bool
}

func DefaultRules() []Rule {
	return []Rule{
		{Name: "quiet-band", Class: domain.ClassQuiet, Match: func(s domain.Sample) bool { return s.PeakHz < 180 }},
		{Name: "alert-band", Class: domain.ClassAlert, Match: func(s domain.Sample) bool { return s.PeakHz > 11000 || s.Quality < 0.35 }},
		{Name: "routine-band", Class: domain.ClassRoutine, Match: func(s domain.Sample) bool { return s.PeakHz >= 180 && s.PeakHz <= 11000 }},
	}
}
func RuleNames(rules []Rule) []string {
	out := make([]string, 0, len(rules))
	for _, rule := range rules {
		out = append(out, rule.Name)
	}
	return out
}
func IsAlert(s domain.Sample) bool { return s.Class == domain.ClassAlert }
func IsQuiet(s domain.Sample) bool { return s.Class == domain.ClassQuiet }
