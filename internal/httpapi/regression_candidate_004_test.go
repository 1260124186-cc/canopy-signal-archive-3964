package httpapi

import (
 "net/http"; "net/http/httptest"; "strings"; "testing"
)
func TestCandidate004ReviewedSummaryKeepsSamples(t *testing.T) {
 r:=testRouter()
 create:=httptest.NewRecorder(); r.ServeHTTP(create,httptest.NewRequest(http.MethodPost,"/v1/surveys",strings.NewReader(`{"name":"Summary ridge","location":"north","started_at":"2026-01-10T06:00:00Z"}`)))
 add:=httptest.NewRecorder(); r.ServeHTTP(add,httptest.NewRequest(http.MethodPost,"/v1/surveys/survey-0001/samples",strings.NewReader(`{"sensor":"mic-7","duration_ms":900,"peak_hz":440}`)))
 review:=httptest.NewRecorder(); r.ServeHTTP(review,httptest.NewRequest(http.MethodPost,"/v1/surveys/survey-0001/review",strings.NewReader(`{"reviewer":"lead","note":"routine"}`)))
 if create.Code!=http.StatusCreated || add.Code!=http.StatusCreated || review.Code!=http.StatusOK { t.Fatalf("workflow: %d %d %d",create.Code,add.Code,review.Code) }
 summary:=httptest.NewRecorder(); r.ServeHTTP(summary,httptest.NewRequest(http.MethodGet,"/v1/surveys/survey-0001/summary",nil))
 if summary.Code!=http.StatusOK || !strings.Contains(summary.Body.String(),`"sample_count":1`) { t.Fatalf("reviewed summary = %d %s",summary.Code,summary.Body.String()) }
}
