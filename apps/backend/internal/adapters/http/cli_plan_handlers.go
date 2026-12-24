package httpadapter

import (
	"net/http"

	domainplan "github.com/visual-coordinator/backend/internal/domain/plan"
)

func (s *Server) handleCLIPlans(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodPost) {
		return
	}
	var input struct {
		Title       string `json:"title"`
		Description string `json:"description"`
	}
	if !decodeJSON(w, r, &input) {
		return
	}
	item, err := s.service.CreatePlan(r.Context(), input.Title, input.Description, r.Header.Get("X-Agent-Id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (s *Server) handleCLIPlanRoute(w http.ResponseWriter, r *http.Request) {
	parts := pathSegments(r.URL.Path, "/api/cli/plans/")
	if len(parts) == 4 && parts[1] == "document" && parts[2] == "sections" {
		switch r.Method {
		case http.MethodPatch:
			s.handleCLIUpdateSection(w, r, parts[0], parts[3])
		case http.MethodDelete:
			s.handleCLIRemoveSection(w, r, parts[0], parts[3])
		default:
			requireMethod(w, r, http.MethodPatch, http.MethodDelete)
		}
		return
	}
	if len(parts) == 3 && parts[1] == "document" && parts[2] == "sections" {
		s.handleCLIAddSection(w, r, parts[0])
		return
	}
	if len(parts) == 2 && parts[1] == "document" {
		s.handleCLIReplaceDocument(w, r, parts[0])
		return
	}
	if len(parts) == 2 && parts[1] == "submit" {
		s.handleCLISubmitPlan(w, r, parts[0])
		return
	}
	if len(parts) != 2 {
		writeErrorStatus(w, http.StatusNotFound, "not_found", "command not found")
		return
	}
	planID, command := parts[0], parts[1]
	switch command {
	case "tasks":
		if !requireMethod(w, r, http.MethodPost) {
			return
		}
		var input struct {
			Title    string `json:"title"`
			Spec     string `json:"spec"`
			Position int    `json:"position"`
		}
		if !decodeJSON(w, r, &input) {
			return
		}
		item, err := s.service.CreateTask(r.Context(), planID, input.Title, input.Spec, input.Position, r.Header.Get("X-Agent-Id"))
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, item)
	case "transition":
		if !requireMethod(w, r, http.MethodPost) {
			return
		}
		var input struct {
			To string `json:"to"`
		}
		if !decodeJSON(w, r, &input) {
			return
		}
		if err := s.service.TransitionPlan(r.Context(), planID, domainplan.Status(input.To), r.Header.Get("X-Agent-Id")); err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": input.To})
	default:
		writeErrorStatus(w, http.StatusNotFound, "not_found", "command not found")
	}
}
