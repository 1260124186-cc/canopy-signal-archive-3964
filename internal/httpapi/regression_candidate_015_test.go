package httpapi

import (
    "net/http"
    "net/http/httptest"
    "strings"
    "testing"
)

func TestCandidate015AlertDoesNotPoisonLaterIngestion(t *testing.T) {
    router := testRouter()
    create := httptest.NewRecorder()
    router.ServeHTTP(create, httptest.NewRequest(http.MethodPost, "/v1/surveys", strings.NewReader(`{"name":"Alert Followup","location":"ridge","started_at":"2026-01-10T06:00:00Z"}`)))
    if create.Code != http.StatusCreated { t.Fatalf("create status = %d", create.Code) }
    alert := httptest.NewRecorder()
    router.ServeHTTP(alert, httptest.NewRequest(http.MethodPost, "/v1/surveys/survey-0001/samples", strings.NewReader(`{"sensor":"mic-alert","duration_ms":900,"peak_hz":12000}`)))
    if alert.Code != http.StatusCreated { t.Fatalf("alert status = %d, body=%s", alert.Code, alert.Body.String()) }
    ordinary := httptest.NewRecorder()
    router.ServeHTTP(ordinary, httptest.NewRequest(http.MethodPost, "/v1/surveys/survey-0001/samples", strings.NewReader(`{"sensor":"mic-routine","duration_ms":900,"peak_hz":440}`)))
    if ordinary.Code != http.StatusCreated || !strings.Contains(ordinary.Body.String(), "routine") { t.Fatalf("ordinary status = %d, body=%s", ordinary.Code, ordinary.Body.String()) }
}

func TestCandidate015OneSurveyAlertDoesNotBlockAnotherSurvey(t *testing.T) {
    router := testRouter()
    for _, name := range []string{"First", "Second"} {
        rec := httptest.NewRecorder()
        router.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/v1/surveys", strings.NewReader(`{"name":"`+name+`","location":"ridge","started_at":"2026-01-10T06:00:00Z"}`)))
        if rec.Code != http.StatusCreated { t.Fatalf("create status = %d", rec.Code) }
    }
    alert := httptest.NewRecorder()
    router.ServeHTTP(alert, httptest.NewRequest(http.MethodPost, "/v1/surveys/survey-0001/samples", strings.NewReader(`{"sensor":"mic-alert","duration_ms":900,"peak_hz":12000}`)))
    ordinary := httptest.NewRecorder()
    router.ServeHTTP(ordinary, httptest.NewRequest(http.MethodPost, "/v1/surveys/survey-0002/samples", strings.NewReader(`{"sensor":"mic-routine","duration_ms":900,"peak_hz":440}`)))
    if ordinary.Code != http.StatusCreated { t.Fatalf("second survey status = %d, body=%s", ordinary.Code, ordinary.Body.String()) }
}
