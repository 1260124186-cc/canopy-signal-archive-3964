package httpapi

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"example.com/canopy-signal-archive/internal/classify"
	"example.com/canopy-signal-archive/internal/clock"
	"example.com/canopy-signal-archive/internal/export"
	"example.com/canopy-signal-archive/internal/ids"
	"example.com/canopy-signal-archive/internal/ingest"
	"example.com/canopy-signal-archive/internal/review"
	"example.com/canopy-signal-archive/internal/service"
	"example.com/canopy-signal-archive/internal/store"
	"example.com/canopy-signal-archive/internal/telemetry"
)

func testRouter() http.Handler {
	repo := store.NewMemoryRepository()
	metrics := telemetry.NewMetrics()
	return NewRouter(
		service.NewSurveyService(repo, ids.NewGenerator(), clock.Real{}),
		service.NewSampleService(repo, ingest.NewNormalizer(), classify.NewCatalog(), metrics),
		service.NewReviewService(repo, review.NewPolicy(), metrics),
		service.NewSummaryService(repo, export.NewBuilder()),
		metrics,
	)
}

func TestSurveyWorkflow(t *testing.T) {
	router := testRouter()
	create := httptest.NewRecorder()
	router.ServeHTTP(create, httptest.NewRequest(http.MethodPost, "/v1/surveys", strings.NewReader(`{"name":"Ridge","location":"north","started_at":"2026-01-10T06:00:00Z"}`)))
	if create.Code != http.StatusCreated {
		t.Fatalf("create status = %d, body=%s", create.Code, create.Body.String())
	}
	add := httptest.NewRecorder()
	router.ServeHTTP(add, httptest.NewRequest(http.MethodPost, "/v1/surveys/survey-0001/samples", bytes.NewBufferString(`{"sensor":"mic-7","duration_ms":900,"peak_hz":440}`)))
	if add.Code != http.StatusCreated {
		t.Fatalf("add status = %d, body=%s", add.Code, add.Body.String())
	}
	review := httptest.NewRecorder()
	router.ServeHTTP(review, httptest.NewRequest(http.MethodPost, "/v1/surveys/survey-0001/review", strings.NewReader(`{"reviewer":"lead","note":"routine"}`)))
	if review.Code != http.StatusOK || !strings.Contains(review.Body.String(), "reviewed") {
		t.Fatalf("review response = %d, body=%s", review.Code, review.Body.String())
	}
	summary := httptest.NewRecorder()
	router.ServeHTTP(summary, httptest.NewRequest(http.MethodGet, "/v1/surveys/survey-0001/summary", nil))
	if summary.Code != http.StatusOK || !strings.Contains(summary.Body.String(), `"sample_count":1`) {
		t.Fatalf("summary response = %d, body=%s", summary.Code, summary.Body.String())
	}
}
