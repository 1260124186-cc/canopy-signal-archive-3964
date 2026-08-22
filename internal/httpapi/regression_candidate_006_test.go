package httpapi

import (
 "net/http"; "net/http/httptest"; "strings"; "testing"
)
func TestCandidate006ReviewedSurveyRejectsSamples(t *testing.T) {
 r:=testRouter()
 create:=httptest.NewRecorder(); r.ServeHTTP(create,httptest.NewRequest(http.MethodPost,"/v1/surveys",strings.NewReader(`{"name":"Closed ridge","location":"north","started_at":"2026-01-10T06:00:00Z"}`)))
 add:=httptest.NewRecorder(); r.ServeHTTP(add,httptest.NewRequest(http.MethodPost,"/v1/surveys/survey-0001/samples",strings.NewReader(`{"sensor":"mic-7","duration_ms":900,"peak_hz":440}`)))
 review:=httptest.NewRecorder(); r.ServeHTTP(review,httptest.NewRequest(http.MethodPost,"/v1/surveys/survey-0001/review",strings.NewReader(`{"reviewer":"lead","note":"routine"}`)))
 late:=httptest.NewRecorder(); r.ServeHTTP(late,httptest.NewRequest(http.MethodPost,"/v1/surveys/survey-0001/samples",strings.NewReader(`{"sensor":"mic-8","duration_ms":900,"peak_hz":440}`)))
 if create.Code!=http.StatusCreated || add.Code!=http.StatusCreated || review.Code!=http.StatusOK { t.Fatalf("setup: %d %d %d",create.Code,add.Code,review.Code) }
 if late.Code==http.StatusCreated { t.Fatalf("reviewed survey accepted a later sample: %s",late.Body.String()) }
}
