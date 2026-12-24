package httpadapter

import (
	"net/http"
	"strconv"
	"time"

	planapp "github.com/visual-coordinator/backend/internal/application/plan"
)

type feedbackViewDTO struct {
	ID             string     `json:"id"`
	PlanID         string     `json:"plan_id"`
	BatchID        string     `json:"batch_id"`
	Revision       int        `json:"revision"`
	SectionID      *string    `json:"section_id"`
	SectionHeading string     `json:"section_heading"`
	Excerpt        string     `json:"excerpt"`
	Comment        string     `json:"comment"`
	Status         string     `json:"status"`
	ResolutionNote string     `json:"resolution_note"`
	AddressedBy    string     `json:"addressed_by"`
	CreatedAt      time.Time  `json:"created_at"`
	AddressedAt    *time.Time `json:"addressed_at"`
}

type feedbackListDTO struct {
	Items []feedbackViewDTO `json:"items"`
}

type feedbackBatchDTO struct {
	BatchID  string            `json:"batch_id"`
	Revision int               `json:"revision"`
	Items    []feedbackViewDTO `json:"items"`
}

func toFeedbackViewDTO(item planapp.FeedbackView) feedbackViewDTO {
	return feedbackViewDTO{
		ID:             item.ID,
		PlanID:         item.PlanID,
		BatchID:        item.BatchID,
		Revision:       item.Revision,
		SectionID:      item.SectionID,
		SectionHeading: item.SectionHeading,
		Excerpt:        item.Excerpt,
		Comment:        item.Comment,
		Status:         string(item.Status),
		ResolutionNote: item.ResolutionNote,
		AddressedBy:    item.AddressedBy,
		CreatedAt:      item.CreatedAt,
		AddressedAt:    item.AddressedAt,
	}
}

func toFeedbackViewDTOs(items []planapp.FeedbackView) []feedbackViewDTO {
	result := make([]feedbackViewDTO, 0, len(items))
	for _, item := range items {
		result = append(result, toFeedbackViewDTO(item))
	}
	return result
}

func (s *Server) handlePlanFeedback(w http.ResponseWriter, r *http.Request, planID string) {
	if !requireMethod(w, r, http.MethodGet, http.MethodPost) {
		return
	}
	if r.Method == http.MethodPost {
		s.handleCreateFeedback(w, r, planID)
		return
	}
	openOnly := false
	if raw := r.URL.Query().Get("open"); raw != "" {
		parsed, err := strconv.ParseBool(raw)
		if err != nil {
			writeValidationError(w, "open must be a boolean")
			return
		}
		openOnly = parsed
	}
	items, err := s.service.ListFeedback(r.Context(), planID, openOnly)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, feedbackListDTO{Items: toFeedbackViewDTOs(items)})
}

func (s *Server) handleCreateFeedback(w http.ResponseWriter, r *http.Request, planID string) {
	var input struct {
		Items []struct {
			SectionID string `json:"section_id"`
			Excerpt   string `json:"excerpt"`
			Comment   string `json:"comment"`
		} `json:"items"`
	}
	if !decodeJSON(w, r, &input) {
		return
	}
	if len(input.Items) == 0 {
		writeValidationError(w, "items must not be empty")
		return
	}
	drafts := make([]planapp.FeedbackDraft, 0, len(input.Items))
	for _, item := range input.Items {
		drafts = append(drafts, planapp.FeedbackDraft{
			SectionID: item.SectionID,
			Excerpt:   item.Excerpt,
			Comment:   item.Comment,
		})
	}
	batch, err := s.service.CreateFeedbackBatch(r.Context(), planID, drafts, actorFromRequest(r))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, feedbackBatchDTO{
		BatchID:  batch.BatchID,
		Revision: batch.Revision,
		Items:    toFeedbackViewDTOs(batch.Items),
	})
}

func (s *Server) handleCLIFeedbackRoute(w http.ResponseWriter, r *http.Request) {
	parts := pathSegments(r.URL.Path, "/api/cli/feedback/")
	if len(parts) != 2 || parts[1] != "resolve" {
		writeErrorStatus(w, http.StatusNotFound, "not_found", "command not found")
		return
	}
	if !requireMethod(w, r, http.MethodPost) {
		return
	}
	feedbackID := parts[0]
	var input struct {
		Note string `json:"note"`
	}
	if !decodeJSON(w, r, &input) {
		return
	}
	item, err := s.service.ResolveFeedback(r.Context(), feedbackID, input.Note, actorFromRequest(r))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toFeedbackViewDTO(item))
}
