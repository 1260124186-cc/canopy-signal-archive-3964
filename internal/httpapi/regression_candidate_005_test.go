package httpapi

import (
 "net/http"; "net/http/httptest"; "strings"; "testing"
)
func TestCandidate005SummaryDoesNotContaminateReview(t *testing.T) {
 r:=testRouter()
 create:=httptest.NewRecorder(); r.ServeHTTP(create,httptest.NewRequest(http.MethodPost,"/v1/surveys",strings.NewReader(`{"name":"Readonly ridge","location":"north","started_at":"2026-01-10T06:00:00Z"}`)))
 add:=httptest.NewRecorder(); r.ServeHTTP(add,httptest.NewRequest(http.MethodPost,"/v1/surveys/survey-0001/samples",strings.NewReader(`{"sensor":"mic-7","duration_ms":900,"peak_hz":440}`)))
 before:=httptest.NewRecorder(); r.ServeHTTP(before,httptest.NewRequest(http.MethodGet,"/v1/surveys/survey-0001/summary",nil))
 review:=httptest.NewRecorder(); r.ServeHTTP(review,httptest.NewRequest(http.MethodPost,"/v1/surveys/survey-0001/review",strings.NewReader(`{"reviewer":"lead","note":"routine"}`)))
 if create.Code!=http.StatusCreated || add.Code!=http.StatusCreated || before.Code!=http.StatusOK { t.Fatalf("setup: %d %d %d",create.Code,add.Code,before.Code) }
 if review.Code!=http.StatusOK || !strings.Contains(review.Body.String(),`"status":"reviewed"`) { t.Fatalf("summary contaminated review: %d %s",review.Code,review.Body.String()) }
}
