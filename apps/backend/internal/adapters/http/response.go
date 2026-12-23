package httpadapter

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	planapp "github.com/visual-coordinator/backend/internal/application/plan"
)

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeErrorStatus(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, map[string]any{"error": map[string]string{"code": code, "message": message}})
}

func writeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, planapp.ErrNotFound):
		writeErrorStatus(w, http.StatusNotFound, "not_found", err.Error())
	case errors.Is(err, planapp.ErrForbidden):
		writeErrorStatus(w, http.StatusForbidden, "forbidden", err.Error())
	case errors.Is(err, planapp.ErrConflict):
		writeErrorStatus(w, http.StatusConflict, "conflict", err.Error())
	case errors.Is(err, planapp.ErrValidation):
		writeErrorStatus(w, http.StatusUnprocessableEntity, "invalid_request", err.Error())
	default:
		log.Printf("http internal error: %v", err)
		writeErrorStatus(w, http.StatusInternalServerError, "internal_error", "internal server error")
	}
}
