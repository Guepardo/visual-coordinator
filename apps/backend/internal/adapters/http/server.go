package httpadapter

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	planapp "github.com/visual-coordinator/backend/internal/application/plan"
	"github.com/visual-coordinator/backend/internal/domain/plan"
	"github.com/visual-coordinator/backend/internal/domain/task"
)

type Server struct{ service *planapp.Service }

func NewServer(service *planapp.Service) *Server { return &Server{service: service} }

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/plans", s.listPlans)
	mux.HandleFunc("/api/plans/", s.getPlan)
	mux.HandleFunc("/api/cli/plans", s.cliPlans)
	mux.HandleFunc("/api/cli/plans/", s.cliPlanCommands)
	mux.HandleFunc("/api/cli/tasks/", s.cliTaskCommands)
	return withJSONHeaders(mux)
}

func domainPlanStatus(value string) plan.Status { return plan.Status(value) }
func domainTaskStatus(value string) task.Status { return task.Status(value) }

func withJSONHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, X-Agent-Id")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) listPlans(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		methodNotAllowed(w, http.MethodGet)
		return
	}
	items, err := s.service.ListPlans(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	runningTasks, err := s.service.ListRunningTasks(r.Context(), 3)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"plans": items, "running_tasks": runningTasks})
}

func (s *Server) getPlan(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		methodNotAllowed(w, http.MethodGet)
		return
	}
	parts := strings.Split(strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/plans/"), "/"), "/")
	if len(parts) == 3 && parts[1] == "tasks" {
		item, err := s.service.GetTaskDetail(r.Context(), parts[0], parts[2])
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, item)
		return
	}
	if len(parts) != 1 || parts[0] == "" {
		writeErrorStatus(w, http.StatusNotFound, "not_found", "plan not found")
		return
	}
	item, err := s.service.GetPlan(r.Context(), parts[0])
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) cliPlans(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w, http.MethodPost)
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

func (s *Server) cliPlanCommands(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/cli/plans/"), "/"), "/")
	if len(parts) < 2 {
		writeErrorStatus(w, http.StatusNotFound, "not_found", "command not found")
		return
	}
	planID, command := parts[0], parts[1]
	switch command {
	case "tasks":
		if r.Method != http.MethodPost {
			methodNotAllowed(w, http.MethodPost)
			return
		}
		var input struct {
			Title, Spec string
			Position    int `json:"position"`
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
		if r.Method != http.MethodPost {
			methodNotAllowed(w, http.MethodPost)
			return
		}
		var input struct {
			To string `json:"to"`
		}
		if !decodeJSON(w, r, &input) {
			return
		}
		if err := s.service.TransitionPlan(r.Context(), planID, domainPlanStatus(input.To), r.Header.Get("X-Agent-Id")); err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": input.To})
	default:
		writeErrorStatus(w, http.StatusNotFound, "not_found", "command not found")
	}
}

func (s *Server) cliTaskCommands(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/cli/tasks/"), "/"), "/")
	if len(parts) < 1 || parts[0] == "" {
		writeErrorStatus(w, http.StatusNotFound, "not_found", "command not found")
		return
	}
	taskID := parts[0]
	if len(parts) == 1 {
		if r.Method != http.MethodGet {
			methodNotAllowed(w, http.MethodGet)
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
		if r.Method == http.MethodDelete && len(parts) == 3 {
			if err := s.service.RemoveDependency(r.Context(), taskID, parts[2], agent); err != nil {
				writeError(w, err)
				return
			}
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if r.Method != http.MethodPost {
			methodNotAllowed(w, http.MethodPost)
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
	case "assign":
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
		var input struct {
			To string `json:"to"`
		}
		if !decodeJSON(w, r, &input) {
			return
		}
		if err := s.service.TransitionTask(r.Context(), taskID, agent, domainTaskStatus(input.To), agent); err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": input.To})
	case "logs":
		var input struct {
			Level, Message string
			Metadata       map[string]any `json:"metadata"`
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

func decodeJSON(w http.ResponseWriter, r *http.Request, target any) bool {
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		writeErrorStatus(w, http.StatusBadRequest, "invalid_json", err.Error())
		return false
	}
	return true
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
func methodNotAllowed(w http.ResponseWriter, method string) {
	w.Header().Set("Allow", method)
	writeErrorStatus(w, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed")
}
func writeError(w http.ResponseWriter, err error) {
	if errors.Is(err, planapp.ErrNotFound) {
		writeErrorStatus(w, http.StatusNotFound, "not_found", err.Error())
		return
	}
	status := http.StatusUnprocessableEntity
	writeErrorStatus(w, status, "invalid_request", err.Error())
}
func writeErrorStatus(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, map[string]any{"error": map[string]string{"code": code, "message": message}})
}
