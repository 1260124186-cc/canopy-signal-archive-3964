package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func candidate011Router(t *testing.T) http.Handler {
	t.Helper()
	r := testRouter()
	c := httptest.NewRecorder()
	r.ServeHTTP(c, httptest.NewRequest(http.MethodPost, "/v1/surveys", strings.NewReader(`{"name":"Review retry","location":"north","started_at":"2026-01-10T06:00:00Z"}`)))
	a := httptest.NewRecorder()
	r.ServeHTTP(a, httptest.NewRequest(http.MethodPost, "/v1/surveys/survey-0001/samples", strings.NewReader(`{"sensor":"mic","duration_ms":900,"peak_hz":440}`)))
	if c.Code != 201 || a.Code != 201 {
		t.Fatal(c.Code, a.Code)
	}
	return r
}
func TestCandidate011InvalidReviewDoesNotBlockRetry(t *testing.T) {
	r := candidate011Router(t)
	bad := httptest.NewRecorder()
	r.ServeHTTP(bad, httptest.NewRequest(http.MethodPost, "/v1/surveys/survey-0001/review", strings.NewReader(`{"reviewer":"","note":"routine"}`)))
	good := httptest.NewRecorder()
	r.ServeHTTP(good, httptest.NewRequest(http.MethodPost, "/v1/surveys/survey-0001/review", strings.NewReader(`{"reviewer":"lead","note":"routine"}`)))
	if bad.Code != 400 || good.Code != 200 {
		t.Fatalf("statuses=%d/%d %s", bad.Code, good.Code, good.Body.String())
	}
}
func TestCandidate011RetryKeepsSurveyReviewable(t *testing.T) {
	r := candidate011Router(t)
	bad := httptest.NewRecorder()
	r.ServeHTTP(bad, httptest.NewRequest(http.MethodPost, "/v1/surveys/survey-0001/review", strings.NewReader(`{"reviewer":"","note":"routine"}`)))
	good := httptest.NewRecorder()
	r.ServeHTTP(good, httptest.NewRequest(http.MethodPost, "/v1/surveys/survey-0001/review", strings.NewReader(`{"reviewer":"lead","note":"second attempt"}`)))
	sum := httptest.NewRecorder()
	r.ServeHTTP(sum, httptest.NewRequest(http.MethodGet, "/v1/surveys/survey-0001/summary", nil))
	if good.Code != 200 || !strings.Contains(sum.Body.String(), `"status":"reviewed"`) {
		t.Fatalf("good=%d summary=%s", good.Code, sum.Body.String())
	}
}
