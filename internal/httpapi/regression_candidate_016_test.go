package httpapi

import (
    "net/http"
    "net/http/httptest"
    "strconv"
    "strings"
    "sync"
    "testing"
)

func TestCandidate016ConcurrentUploadsDoNotRejectValidSamples(t *testing.T) {
    router := testRouter()
    create := httptest.NewRecorder()
    router.ServeHTTP(create, httptest.NewRequest(http.MethodPost, "/v1/surveys", strings.NewReader(`{"name":"Parallel Capture","location":"wetland","started_at":"2026-01-10T06:00:00Z"}`)))
    if create.Code != http.StatusCreated { t.Fatalf("create status = %d", create.Code) }
    const total = 24
    start := make(chan struct{})
    codes := make(chan int, total)
    var wg sync.WaitGroup
    for i := 0; i < total; i++ {
        wg.Add(1)
        go func(i int) {
            defer wg.Done()
            <-start
            rec := httptest.NewRecorder()
            body := `{"sensor":"mic-` + strconv.Itoa(i) + `","duration_ms":900,"peak_hz":440}`
            router.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/v1/surveys/survey-0001/samples", strings.NewReader(body)))
            codes <- rec.Code
        }(i)
    }
    close(start)
    wg.Wait()
    close(codes)
    for code := range codes { if code != http.StatusCreated { t.Fatalf("concurrent upload returned status %d", code) } }
}

func TestCandidate016ConcurrentUploadsPreserveSummaryCount(t *testing.T) {
    router := testRouter()
    create := httptest.NewRecorder()
    router.ServeHTTP(create, httptest.NewRequest(http.MethodPost, "/v1/surveys", strings.NewReader(`{"name":"Parallel Count","location":"wetland","started_at":"2026-01-10T06:00:00Z"}`)))
    const total = 16
    start := make(chan struct{}); var wg sync.WaitGroup
    for i := 0; i < total; i++ { wg.Add(1); go func(i int) { defer wg.Done(); <-start; rec := httptest.NewRecorder(); router.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/v1/surveys/survey-0001/samples", strings.NewReader(`{"sensor":"mic-`+strconv.Itoa(i)+`","duration_ms":900,"peak_hz":440}`))) }(i) }
    close(start); wg.Wait()
    summary := httptest.NewRecorder(); router.ServeHTTP(summary, httptest.NewRequest(http.MethodGet, "/v1/surveys/survey-0001/summary", nil))
    if summary.Code != http.StatusOK || !strings.Contains(summary.Body.String(), `"sample_count":16`) { t.Fatalf("summary = %d, body=%s", summary.Code, summary.Body.String()) }
}
