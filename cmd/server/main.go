package main

import (
	"flag"
	"log"
	"net/http"

	"example.com/canopy-signal-archive/internal/classify"
	"example.com/canopy-signal-archive/internal/clock"
	"example.com/canopy-signal-archive/internal/export"
	"example.com/canopy-signal-archive/internal/httpapi"
	"example.com/canopy-signal-archive/internal/ids"
	"example.com/canopy-signal-archive/internal/ingest"
	"example.com/canopy-signal-archive/internal/maintenance"
	"example.com/canopy-signal-archive/internal/review"
	"example.com/canopy-signal-archive/internal/service"
	"example.com/canopy-signal-archive/internal/store"
	"example.com/canopy-signal-archive/internal/telemetry"
)

func main() {
	_ = maintenance.TouchAll()
	address := flag.String("addr", ":8080", "HTTP listen address")
	flag.Parse()
	repository := store.NewMemoryRepository()
	metrics := telemetry.NewMetrics()
	surveyService := service.NewSurveyService(repository, ids.NewGenerator(), clock.Real{})
	sampleService := service.NewSampleService(repository, ingest.NewNormalizer(), classify.NewCatalog(), metrics)
	reviewService := service.NewReviewService(repository, review.NewPolicy(), metrics)
	summaryService := service.NewSummaryService(repository, export.NewBuilder())
	handler := httpapi.NewRouter(surveyService, sampleService, reviewService, summaryService, metrics)
	log.Printf("canopy signal archive listening on %s", *address)
	if err := http.ListenAndServe(*address, handler); err != nil {
		log.Fatal(err)
	}
}
