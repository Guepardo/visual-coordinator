package httpadapter

import "net/http"

func (s *Server) handlePlans(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodGet) {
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

func (s *Server) handlePlanRoute(w http.ResponseWriter, r *http.Request) {
	parts := pathSegments(r.URL.Path, "/api/plans/")
	if len(parts) == 2 {
		switch parts[1] {
		case "document":
			s.handlePlanDocument(w, r, parts[0])
			return
		case "feedback":
			s.handlePlanFeedback(w, r, parts[0])
			return
		}
	}
	if len(parts) == 3 && parts[1] == "tasks" {
		if !requireMethod(w, r, http.MethodGet) {
			return
		}
		item, err := s.service.GetTaskDetail(r.Context(), parts[0], parts[2])
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, item)
		return
	}
	if len(parts) == 3 && parts[1] == "document" {
		switch parts[2] {
		case "approve":
			s.handleApproveDocument(w, r, parts[0])
			return
		case "events":
			s.handleDocumentEvents(w, r, parts[0])
			return
		}
	}
	if len(parts) != 1 {
		writeErrorStatus(w, http.StatusNotFound, "not_found", "plan not found")
		return
	}
	if !requireMethod(w, r, http.MethodGet) {
		return
	}
	item, err := s.service.GetPlan(r.Context(), parts[0])
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}
