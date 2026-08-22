package httpapi

import (
	"encoding/json"
	"errors"
	apperrors "example.com/canopy-signal-archive/internal/errors"
	"net/http"
)

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("content-type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
func writeError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	message := err.Error()
	switch {
	case errors.Is(err, apperrors.ErrNotFound):
		status = http.StatusNotFound
	case errors.Is(err, apperrors.ErrInvalid):
		status = http.StatusBadRequest
	case errors.Is(err, apperrors.ErrClosed), errors.Is(err, apperrors.ErrConflict), errors.Is(err, apperrors.ErrAlertState):
		status = http.StatusConflict
	case errors.Is(err, contextCanceled()):
		status = http.StatusRequestTimeout
	}
	writeJSON(w, status, map[string]string{"error": message})
}
func contextCanceled() error                        { return errors.New("context canceled") }
func writeCreated(w http.ResponseWriter, value any) { writeJSON(w, http.StatusCreated, value) }
func writeOK(w http.ResponseWriter, value any)      { writeJSON(w, http.StatusOK, value) }
