package httpadapter

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"regexp"
	"strconv"

	planapp "github.com/visual-coordinator/backend/internal/application/plan"
)

var currentRevisionPattern = regexp.MustCompile(`current revision is (-?\d+)`)

type errorResponse struct {
	Error errorDetail `json:"error"`
}

type errorDetail struct {
	Code            string `json:"code"`
	Message         string `json:"message"`
	CurrentRevision *int   `json:"current_revision,omitempty"`
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeErrorStatus(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, errorResponse{Error: errorDetail{Code: code, Message: message}})
}

func writeConflictError(w http.ResponseWriter, message string, currentRevision int) {
	writeJSON(w, http.StatusConflict, errorResponse{Error: errorDetail{
		Code:            "conflict",
		Message:         message,
		CurrentRevision: &currentRevision,
	}})
}

func writeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, planapp.ErrNotFound):
		writeErrorStatus(w, http.StatusNotFound, "not_found", err.Error())
	case errors.Is(err, planapp.ErrForbidden):
		writeErrorStatus(w, http.StatusForbidden, "forbidden", err.Error())
	case errors.Is(err, planapp.ErrConflict):
		if revision, ok := conflictCurrentRevision(err); ok {
			writeConflictError(w, err.Error(), revision)
			return
		}
		writeErrorStatus(w, http.StatusConflict, "conflict", err.Error())
	case errors.Is(err, planapp.ErrValidation):
		writeErrorStatus(w, http.StatusUnprocessableEntity, "invalid_request", err.Error())
	default:
		log.Printf("http internal error: %v", err)
		writeErrorStatus(w, http.StatusInternalServerError, "internal_error", "internal server error")
	}
}

// conflictCurrentRevision extracts the current document revision from the
// conflict message produced by the application and persistence layers. The
// conflict envelope keeps code/message compatible and adds current_revision
// only when the revision is available.
func conflictCurrentRevision(err error) (int, bool) {
	if err == nil {
		return 0, false
	}
	matches := currentRevisionPattern.FindStringSubmatch(err.Error())
	if len(matches) != 2 {
		return 0, false
	}
	revision, parseErr := strconv.Atoi(matches[1])
	if parseErr != nil || revision < 0 {
		return 0, false
	}
	return revision, true
}
