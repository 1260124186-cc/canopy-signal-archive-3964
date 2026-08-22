package domain

import (
	"fmt"
	"strings"
	"time"
)

type SampleClass string

const (
	ClassQuiet   SampleClass = "quiet"
	ClassRoutine SampleClass = "routine"
	ClassAlert   SampleClass = "alert"
)

type Sample struct {
	ID         string      `json:"id"`
	SurveyID   string      `json:"survey_id"`
	Sensor     string      `json:"sensor"`
	DurationMS int         `json:"duration_ms"`
	PeakHz     int         `json:"peak_hz"`
	Quality    float64     `json:"quality"`
	Class      SampleClass `json:"class"`
	CapturedAt time.Time   `json:"captured_at"`
}

func (s Sample) Validate() error {
	if strings.TrimSpace(s.ID) == "" {
		return fmt.Errorf("sample id is required")
	}
	if strings.TrimSpace(s.SurveyID) == "" {
		return fmt.Errorf("survey id is required")
	}
	if strings.TrimSpace(s.Sensor) == "" {
		return fmt.Errorf("sensor is required")
	}
	if s.DurationMS < 100 || s.DurationMS > 3600000 {
		return fmt.Errorf("duration must be between 100 and 3600000 ms")
	}
	if s.PeakHz < 20 || s.PeakHz > 22000 {
		return fmt.Errorf("peak frequency must be between 20 and 22000 hz")
	}
	if s.CapturedAt.IsZero() {
		return fmt.Errorf("capture time is required")
	}
	return nil
}

func (s Sample) IsHighRisk() bool         { return s.Class == ClassAlert || s.Quality < 0.35 }
func (s Sample) SensorLabel() string      { return strings.ToUpper(s.Sensor) }
func (s Sample) DurationSeconds() float64 { return float64(s.DurationMS) / 1000.0 }
func (s Sample) WriteKey() string         { return s.SurveyID + ":" + s.Sensor }
