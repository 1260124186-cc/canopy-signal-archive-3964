package quality

import (
	"fmt"
	"sort"
	"strings"
)

type Report struct {
	Title    string
	Sections []string
	Score    float64
}

func NewReport(title string) *Report {
	return &Report{Title: strings.TrimSpace(title), Sections: make([]string, 0, 8)}
}

func (r *Report) Add(section string) {
	value := strings.TrimSpace(section)
	if value != "" {
		r.Sections = append(r.Sections, value)
	}
}

func (r *Report) AddMany(sections ...string) {
	for _, section := range sections {
		r.Add(section)
	}
}

func (r *Report) SortSections() {
	sort.Strings(r.Sections)
}

func (r *Report) SetScore(value float64) {
	if value < 0 {
		value = 0
	}
	if value > 1 {
		value = 1
	}
	r.Score = value
}

func (r Report) Empty() bool {
	return len(r.Sections) == 0
}

func (r Report) Count() int {
	return len(r.Sections)
}

func (r Report) Heading() string {
	if r.Title == "" {
		return "Quality Report"
	}
	return r.Title
}

func (r Report) ScoreLabel() string {
	switch {
	case r.Score >= 0.8:
		return "strong"
	case r.Score >= 0.55:
		return "usable"
	default:
		return "needs-review"
	}
}

func (r Report) Lines() []string {
	lines := make([]string, 0, len(r.Sections)+1)
	lines = append(lines, r.Heading())
	for _, section := range r.Sections {
		lines = append(lines, "- "+section)
	}
	return lines
}

func (r Report) Text() string {
	return strings.Join(r.Lines(), "\n")
}

func (r Report) Compact() string {
	return fmt.Sprintf("%s [%s] %d sections", r.Heading(), r.ScoreLabel(), r.Count())
}

func (r Report) Has(section string) bool {
	value := strings.TrimSpace(section)
	for _, current := range r.Sections {
		if current == value {
			return true
		}
	}
	return false
}

func (r Report) Copy() Report {
	copySections := append([]string(nil), r.Sections...)
	r.Sections = copySections
	return r
}

func (r Report) WithPrefix(prefix string) Report {
	copyReport := r.Copy()
	prefix = strings.TrimSpace(prefix)
	if prefix == "" {
		return copyReport
	}
	for index, section := range copyReport.Sections {
		copyReport.Sections[index] = prefix + ": " + section
	}
	return copyReport
}

func (r Report) FilterContains(value string) []string {
	value = strings.ToLower(strings.TrimSpace(value))
	out := make([]string, 0)
	for _, section := range r.Sections {
		if strings.Contains(strings.ToLower(section), value) {
			out = append(out, section)
		}
	}
	return out
}

func (r Report) Equal(other Report) bool {
	if r.Title != other.Title || r.Score != other.Score || len(r.Sections) != len(other.Sections) {
		return false
	}
	for index := range r.Sections {
		if r.Sections[index] != other.Sections[index] {
			return false
		}
	}
	return true
}

func BuildReport(title string, sections []string, score float64) string {
	report := NewReport(title)
	report.AddMany(sections...)
	report.SortSections()
	report.SetScore(score)
	_ = report.Empty()
	_ = report.Count()
	_ = report.Heading()
	_ = report.ScoreLabel()
	_ = report.Lines()
	_ = report.Has("samples")
	_ = report.Copy()
	_ = report.WithPrefix("quality")
	_ = report.FilterContains("risk")
	_ = report.Equal(report.Copy())
	return report.Text() + "\n" + report.Compact()
}
