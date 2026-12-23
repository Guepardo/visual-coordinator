package httpadapter

import (
	"net/http"

	domaintask "github.com/visual-coordinator/backend/internal/domain/task"
)

func (s *Server) handleCLITaskRoute(w http.ResponseWriter, r *http.Request) {
	parts := pathSegments(r.URL.Path, "/api/cli/tasks/")
	if len(parts) == 0 {
		writeErrorStatus(w, http.StatusNotFound, "not_found", "command not found")
		return
	}
	taskID := parts[0]
	if len(parts) == 1 {
		if !requireMethod(w, r, http.MethodGet) {
			return
		}
		item, err := s.service.GetTask(r.Context(), taskID)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, item)
		return
	}
	command := parts[1]
	agent := r.Header.Get("X-Agent-Id")
	switch command {
	case "dependencies":
		s.handleTaskDependencies(w, r, taskID, parts, agent)
	case "assign":
		if len(parts) != 2 {
			writeErrorStatus(w, http.StatusNotFound, "not_found", "command not found")
			return
		}
		if !requireMethod(w, r, http.MethodPost) {
			return
		}
		var input struct {
			AgentID string `json:"agent_id"`
		}
		if !decodeJSON(w, r, &input) {
			return
		}
		if err := s.service.AssignTask(r.Context(), taskID, input.AgentID, agent); err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"assigned_to": input.AgentID})
	case "result":
		if len(parts) != 2 {
			writeErrorStatus(w, http.StatusNotFound, "not_found", "command not found")
			return
		}
		if !requireMethod(w, r, http.MethodPut, http.MethodPost) {
			return
		}
		var input struct {
			Result string `json:"result"`
		}
		if !decodeJSON(w, r, &input) {
			return
		}
		if err := s.service.SetTaskResult(r.Context(), taskID, input.Result, agent, agent); err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"result": input.Result})
	case "transition":
		if len(parts) != 2 {
			writeErrorStatus(w, http.StatusNotFound, "not_found", "command not found")
			return
		}
		if !requireMethod(w, r, http.MethodPost) {
			return
		}
		var input struct {
			To string `json:"to"`
		}
		if !decodeJSON(w, r, &input) {
			return
		}
		if err := s.service.TransitionTask(r.Context(), taskID, agent, domaintask.Status(input.To), agent); err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": input.To})
	case "logs":
		if len(parts) != 2 {
			writeErrorStatus(w, http.StatusNotFound, "not_found", "command not found")
			return
		}
		if !requireMethod(w, r, http.MethodPost) {
			return
		}
		var input struct {
			Level    string         `json:"level"`
			Message  string         `json:"message"`
			Metadata map[string]any `json:"metadata"`
		}
		if !decodeJSON(w, r, &input) {
			return
		}
		if err := s.service.AddTaskLog(r.Context(), taskID, input.Level, input.Message, agent, input.Metadata); err != nil {
			writeError(w, err)
			return
		}
		w.WriteHeader(http.StatusCreated)
	default:
		writeErrorStatus(w, http.StatusNotFound, "not_found", "command not found")
	}
}

func (s *Server) handleTaskDependencies(w http.ResponseWriter, r *http.Request, taskID string, parts []string, agent string) {
	if len(parts) == 3 {
		if !requireMethod(w, r, http.MethodDelete) {
			return
		}
		if err := s.service.RemoveDependency(r.Context(), taskID, parts[2], agent); err != nil {
			writeError(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if len(parts) != 2 {
		writeErrorStatus(w, http.StatusNotFound, "not_found", "command not found")
		return
	}
	if !requireMethod(w, r, http.MethodPost) {
		return
	}
	var input struct {
		DependsOnTaskID string `json:"depends_on_task_id"`
	}
	if !decodeJSON(w, r, &input) {
		return
	}
	item, err := s.service.AddDependency(r.Context(), taskID, input.DependsOnTaskID, agent)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, item)
}
