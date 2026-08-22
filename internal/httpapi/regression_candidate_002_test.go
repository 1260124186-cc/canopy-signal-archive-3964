package httpapi

import (
    "fmt"
    "net/http"
    "net/http/httptest"
    "strings"
    "sync"
    "testing"
)

func TestCandidate002ConcurrentRequests(t *testing.T) {
    router := testRouter()
    create := httptest.NewRecorder()
    router.ServeHTTP(create, httptest.NewRequest(http.MethodPost, "/v1/surveys", strings.NewReader(`{"name":"Concurrent ridge","location":"north","started_at":"2026-01-10T06:00:00Z"}`)))
    if create.Code != http.StatusCreated { t.Fatalf("create = %d: %s", create.Code, create.Body.String()) }
    const workers = 12
    var wg sync.WaitGroup
    errs := make(chan string, workers*3)
    for i := 0; i < workers; i++ {
        wg.Add(3)
        go func(i int) {
            defer wg.Done()
            r := httptest.NewRecorder()
            body := fmt.Sprintf(`{"sensor":"mic-%d","duration_ms":900,"peak_hz":440}`, i)
            router.ServeHTTP(r, httptest.NewRequest(http.MethodPost, "/v1/surveys/survey-0001/samples", strings.NewReader(body)))
            if r.Code != http.StatusCreated { errs <- fmt.Sprintf("add %d = %d", i, r.Code) }
        }(i)
        go func() { defer wg.Done(); r:=httptest.NewRecorder(); router.ServeHTTP(r, httptest.NewRequest(http.MethodGet,"/v1/surveys/survey-0001/summary",nil)); if r.Code != http.StatusOK { errs <- fmt.Sprintf("summary = %d",r.Code) } }()
        go func() { defer wg.Done(); r:=httptest.NewRecorder(); router.ServeHTTP(r, httptest.NewRequest(http.MethodGet,"/metrics",nil)); if r.Code != http.StatusOK { errs <- fmt.Sprintf("metrics = %d",r.Code) } }()
    }
    wg.Wait(); close(errs)
    for err := range errs { t.Error(err) }
    final := httptest.NewRecorder()
    router.ServeHTTP(final, httptest.NewRequest(http.MethodGet,"/v1/surveys/survey-0001/summary",nil))
    if final.Code != http.StatusOK || !strings.Contains(final.Body.String(), `"sample_count":12`) { t.Fatalf("final summary = %d: %s",final.Code,final.Body.String()) }
}
