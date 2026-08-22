package httpapi

import (
	"example.com/canopy-signal-archive/internal/service"
	"net/http"
)

type Router struct{ handler *Handler }

func NewRouter(surveys *service.SurveyService, samples *service.SampleService, reviews *service.ReviewService, summaries *service.SummaryService, metrics interface{ Snapshot() map[string]int }) http.Handler {
	return &Router{handler: &Handler{surveys: surveys, samples: samples, reviews: reviews, summaries: summaries, metrics: metrics}}
}
func (r *Router) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	if req.URL.Path == "/healthz" {
		r.handler.health(w, req)
		return
	}
	if req.URL.Path == "/metrics" {
		r.handler.metricsHandler(w, req)
		return
	}
	if req.URL.Path == "/v1/surveys" && req.Method == http.MethodPost {
		r.handler.createSurvey(w, req)
		return
	}
	if len(req.URL.Path) > len("/v1/surveys/") && req.URL.Path[:len("/v1/surveys/")] == "/v1/surveys/" {
		r.handler.surveyAction(w, req)
		return
	}
	writeError(w, errPath())
}
func (r *Router) Routes() []string {
	return []string{"GET /healthz", "POST /v1/surveys", "POST /v1/surveys/{id}/samples", "POST /v1/surveys/{id}/review", "GET /v1/surveys/{id}/summary", "GET /metrics"}
}
func (r *Router) Handler() *Handler { return r.handler }
