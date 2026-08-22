package httpapi

import (
    "context"
    "net/http"
    "net/http/httptest"
    "strings"
    "testing"
)

func TestCandidate003CanceledReviewDoesNotPersist(t *testing.T) {
    router := testRouter()
    create:=httptest.NewRecorder(); router.ServeHTTP(create,httptest.NewRequest(http.MethodPost,"/v1/surveys",strings.NewReader(`{"name":"Cancel ridge","location":"north","started_at":"2026-01-10T06:00:00Z"}`)))
    if create.Code != http.StatusCreated { t.Fatalf("create = %d",create.Code) }
    add:=httptest.NewRecorder(); router.ServeHTTP(add,httptest.NewRequest(http.MethodPost,"/v1/surveys/survey-0001/samples",strings.NewReader(`{"sensor":"mic-7","duration_ms":900,"peak_hz":440}`)))
    if add.Code != http.StatusCreated { t.Fatalf("add = %d",add.Code) }
    ctx,cancel:=context.WithCancel(context.Background()); cancel()
    review:=httptest.NewRecorder(); req:=httptest.NewRequest(http.MethodPost,"/v1/surveys/survey-0001/review",strings.NewReader(`{"reviewer":"lead","note":"cancelled"}`)).WithContext(ctx)
    router.ServeHTTP(review,req)
    if review.Code == http.StatusOK { t.Fatalf("cancelled review unexpectedly succeeded: %s",review.Body.String()) }
    summary:=httptest.NewRecorder(); router.ServeHTTP(summary,httptest.NewRequest(http.MethodGet,"/v1/surveys/survey-0001/summary",nil))
    if summary.Code != http.StatusOK || !strings.Contains(summary.Body.String(), `"status":"collecting"`) { t.Fatalf("cancelled review persisted: %d %s",summary.Code,summary.Body.String()) }
}
