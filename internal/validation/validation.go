package validation

import (
	"example.com/canopy-signal-archive/internal/domain"
	apperrors "example.com/canopy-signal-archive/internal/errors"
	"fmt"
	"strings"
	"time"
)

func SurveyInput(name, location string, started time.Time) error {
	if strings.TrimSpace(name) == "" || strings.TrimSpace(location) == "" {
		return fmt.Errorf("%w: name and location are required", apperrors.ErrInvalid)
	}
	if started.IsZero() {
		return fmt.Errorf("%w: start time is required", apperrors.ErrInvalid)
	}
	return nil
}
func SampleInput(sensor string, duration, peak int) error {
	sample := domain.Sample{ID: "sample-check", SurveyID: "survey-check", Sensor: sensor, DurationMS: duration, PeakHz: peak, CapturedAt: time.Now()}
	if err := sample.Validate(); err != nil {
		return fmt.Errorf("%w: %v", apperrors.ErrInvalid, err)
	}
	return nil
}
func ReviewInput(reviewer, note string) error {
	if strings.TrimSpace(reviewer) == "" {
		return fmt.Errorf("%w: reviewer is required", apperrors.ErrInvalid)
	}
	if len(strings.TrimSpace(note)) < 3 {
		return fmt.Errorf("%w: review note is too short", apperrors.ErrInvalid)
	}
	return nil
}
func NormalizeText(value string) string {
	return strings.Join(strings.Fields(strings.TrimSpace(value)), " ")
}
func IsSupportedLocation(value string) bool {
	v := NormalizeText(value)
	return len(v) >= 2 && len(v) <= 120
}
