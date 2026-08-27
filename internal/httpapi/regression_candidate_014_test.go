package httpapi

import (
    "net/http"
    "net/http/httptest"
    "strings"
    "testing"
)

func TestCandidate014SummaryResourceSurvivesRepeatedReads(t *testing.T) {
    router := testRouter()
    create := httptest.NewRecorder()
    router.ServeHTTP(create, httptest.NewRequest(http.MethodPost, "/v1/surveys", strings.NewReader(`{"name":"Repeated Summary","location":"north","started_at":"2026-01-10T06:00:00Z"}`)))
    if create.Code != http.StatusCreated { t.Fatalf("create status = %d", create.Code) }
    add := httptest.NewRecorder()
    router.ServeHTTP(add, httptest.NewRequest(http.MethodPost, "/v1/surveys/survey-0001/samples", strings.NewReader(`{"sensor":"mic-7","duration_ms":900,"peak_hz":440}`)))
    if add.Code != http.StatusCreated { t.Fatalf("add status = %d", add.Code) }
    for i := 0; i < 3; i++ {
        summary := httptest.NewRecorder()
        router.ServeHTTP(summary, httptest.NewRequest(http.MethodGet, "/v1/surveys/survey-0001/summary", nil))
        if summary.Code != http.StatusOK || !strings.Contains(summary.Body.String(), `"sample_count":1`) {
            t.Fatalf("summary read %d = %d, body=%s", i+1, summary.Code, summary.Body.String())
        }
    }
}

func TestCandidate014SummaryIsStableAfterAnotherSample(t *testing.T) {
    router := testRouter()
    create := httptest.NewRecorder()
    router.ServeHTTP(create, httptest.NewRequest(http.MethodPost, "/v1/surveys", strings.NewReader(`{"name":"Summary Stability","location":"east","started_at":"2026-01-10T06:00:00Z"}`)))
    for _, body := range []string{`{"sensor":"mic-1","duration_ms":900,"peak_hz":440}`, `{"sensor":"mic-2","duration_ms":1000,"peak_hz":520}`} {
        rec := httptest.NewRecorder()
        router.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/v1/surveys/survey-0001/samples", strings.NewReader(body)))
        if rec.Code != http.StatusCreated { t.Fatalf("add status = %d, body=%s", rec.Code, rec.Body.String()) }
    }
    summary := httptest.NewRecorder()
    router.ServeHTTP(summary, httptest.NewRequest(http.MethodGet, "/v1/surveys/survey-0001/summary", nil))
    if summary.Code != http.StatusOK || !strings.Contains(summary.Body.String(), `"sample_count":2`) { t.Fatalf("summary = %d, body=%s", summary.Code, summary.Body.String()) }
}
