package store

import (
	"context"
	"testing"
	"time"

	"example.com/canopy-signal-archive/internal/domain"
)

func TestMemorySnapshotCopiesSamples(t *testing.T) {
	repo := NewMemoryRepository()
	survey := domain.Survey{ID: "survey-1", Name: "test", Location: "ridge", StartedAt: time.Now(), Status: domain.StatusCollecting}
	if err := repo.CreateSurvey(context.Background(), survey); err != nil {
		t.Fatal(err)
	}
	sample := domain.Sample{ID: "sample-1", SurveyID: survey.ID, Sensor: "mic", DurationMS: 500, PeakHz: 440, Quality: 0.8, CapturedAt: time.Now()}
	if err := repo.AddSample(context.Background(), sample); err != nil {
		t.Fatal(err)
	}
	items, err := repo.ListSamples(context.Background(), survey.ID)
	if err != nil {
		t.Fatal(err)
	}
	items[0].Sensor = "changed"
	again, err := repo.ListSamples(context.Background(), survey.ID)
	if err != nil {
		t.Fatal(err)
	}
	if again[0].Sensor != "mic" {
		t.Fatalf("repository leaked mutable sample: %#v", again[0])
	}
}
