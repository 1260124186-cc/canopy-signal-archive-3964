package httpapi

import (
	"encoding/json"
	"example.com/canopy-signal-archive/internal/service"
	"net/http"
	"strings"
	"time"
)

type createSurveyRequest struct {
	Name      string `json:"name"`
	Location  string `json:"location"`
	StartedAt string `json:"started_at"`
}
type addSampleRequest struct {
	Sensor     string `json:"sensor"`
	DurationMS int    `json:"duration_ms"`
	PeakHz     int    `json:"peak_hz"`
}
type reviewRequest struct {
	Reviewer string `json:"reviewer"`
	Note     string `json:"note"`
}

type Handler struct {
	surveys   *service.SurveyService
	samples   *service.SampleService
	reviews   *service.ReviewService
	summaries *service.SummaryService
	metrics   interface{ Snapshot() map[string]int }
}

func (h *Handler) health(w http.ResponseWriter, r *http.Request) {
	writeOK(w, map[string]string{"status": "ok", "service": "canopy-signal-archive"})
}
func (h *Handler) createSurvey(w http.ResponseWriter, r *http.Request) {
	var req createSurveyRequest
	if err := decodeBody(r, &req); err != nil {
		writeError(w, err)
		return
	}
	started, err := time.Parse(time.RFC3339, req.StartedAt)
	if err != nil {
		writeError(w, err)
		return
	}
	survey, err := h.surveys.Create(r.Context(), req.Name, req.Location, started)
	if err != nil {
		writeError(w, err)
		return
	}
	writeCreated(w, survey)
}
func (h *Handler) surveyAction(w http.ResponseWriter, r *http.Request) {
	parts := pathParts(r.URL.Path)
	if len(parts) < 4 {
		writeError(w, errPath())
		return
	}
	id := parts[2]
	action := parts[3]
	switch action {
	case "samples":
		h.addSample(w, r, id)
	case "review":
		h.review(w, r, id)
	case "summary":
		h.summary(w, r, id)
	default:
		writeError(w, errPath())
	}
}
func (h *Handler) addSample(w http.ResponseWriter, r *http.Request, id string) {
	var req addSampleRequest
	if err := decodeBody(r, &req); err != nil {
		writeError(w, err)
		return
	}
	sample, err := h.samples.Add(r.Context(), id, req.Sensor, req.DurationMS, req.PeakHz)
	if err != nil {
		writeError(w, err)
		return
	}
	writeCreated(w, sample)
}
func (h *Handler) review(w http.ResponseWriter, r *http.Request, id string) {
	var req reviewRequest
	if err := decodeBody(r, &req); err != nil {
		writeError(w, err)
		return
	}
	survey, summary, err := h.reviews.Review(r.Context(), id, req.Reviewer, req.Note)
	if err != nil {
		writeError(w, err)
		return
	}
	writeOK(w, map[string]any{"survey": survey, "summary": summary})
}
func (h *Handler) summary(w http.ResponseWriter, r *http.Request, id string) {
	// The summary builder is a long-lived, shared, reusable resource whose
	// lifecycle is owned by the process (see main.go). It must not be closed
	// per request, otherwise subsequent summary queries fail at the closed
	// guard until the service is restarted.
	summary, err := h.summaries.Get(r.Context(), id)
	if err != nil {
		writeError(w, err)
		return
	}
	writeOK(w, summary)
}
func (h *Handler) metricsHandler(w http.ResponseWriter, r *http.Request) {
	writeOK(w, h.metrics.Snapshot())
}
func errPath() error { return &pathError{message: "not found"} }

type pathError struct{ message string }

func (e *pathError) Error() string       { return strings.TrimSpace(e.message) }
func parseJSON(data []byte, v any) error { return json.Unmarshal(data, v) }

func ParseJSON(data []byte, value any) error { return parseJSON(data, value) }
