package httpadapter

import (
	"net/http"
	"strconv"
	"time"

	planapp "github.com/visual-coordinator/backend/internal/application/plan"
)

type documentSectionDTO struct {
	ID           string `json:"id"`
	Position     int    `json:"position"`
	Level        int    `json:"level"`
	Heading      string `json:"heading"`
	BodyMarkdown string `json:"body_markdown"`
}

type documentDTO struct {
	PlanID            string               `json:"plan_id"`
	Revision          int                  `json:"revision"`
	ReviewState       string               `json:"review_state"`
	SubmittedRevision *int                 `json:"submitted_revision"`
	ApprovedRevision  *int                 `json:"approved_revision"`
	UpdatedAt         time.Time            `json:"updated_at"`
	UpdatedBy         string               `json:"updated_by"`
	Markdown          string               `json:"markdown"`
	Sections          []documentSectionDTO `json:"sections"`
}

type documentReceiptDTO struct {
	Revision  int    `json:"revision"`
	SectionID string `json:"section_id,omitempty"`
}

func toDocumentDTO(document planapp.PlanDocument) documentDTO {
	sections := make([]documentSectionDTO, 0, len(document.Sections))
	for _, section := range document.Sections {
		sections = append(sections, documentSectionDTO{
			ID:           section.ID,
			Position:     section.Position,
			Level:        section.Level,
			Heading:      section.Heading,
			BodyMarkdown: section.BodyMarkdown,
		})
	}
	return documentDTO{
		PlanID:            document.PlanID,
		Revision:          document.Revision,
		ReviewState:       string(document.ReviewState),
		SubmittedRevision: document.SubmittedRevision,
		ApprovedRevision:  document.ApprovedRevision,
		UpdatedAt:         document.UpdatedAt,
		UpdatedBy:         document.UpdatedBy,
		Markdown:          document.Markdown,
		Sections:          sections,
	}
}

func toDocumentReceiptDTO(receipt planapp.DocumentReceipt) documentReceiptDTO {
	return documentReceiptDTO{Revision: receipt.Revision, SectionID: receipt.SectionID}
}

func writeValidationError(w http.ResponseWriter, message string) {
	writeErrorStatus(w, http.StatusUnprocessableEntity, "invalid_request", message)
}

func actorFromRequest(r *http.Request) string {
	return r.Header.Get("X-Agent-Id")
}

func requireRevisionField(w http.ResponseWriter, value *int, field string) (int, bool) {
	if value == nil {
		writeValidationError(w, field+" is required")
		return 0, false
	}
	return requireRevisionValue(w, *value, field)
}

func requireRevisionValue(w http.ResponseWriter, value int, field string) (int, bool) {
	if value < 0 {
		writeValidationError(w, field+" must not be negative")
		return 0, false
	}
	return value, true
}

func requirePositiveRevisionField(w http.ResponseWriter, value *int, field string) (int, bool) {
	revision, ok := requireRevisionField(w, value, field)
	if !ok {
		return 0, false
	}
	if revision < 1 {
		writeValidationError(w, field+" must be at least 1")
		return 0, false
	}
	return revision, true
}

func (s *Server) handlePlanDocument(w http.ResponseWriter, r *http.Request, planID string) {
	if !requireMethod(w, r, http.MethodGet) {
		return
	}
	document, err := s.service.GetDocument(r.Context(), planID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toDocumentDTO(document))
}

func (s *Server) handleApproveDocument(w http.ResponseWriter, r *http.Request, planID string) {
	if !requireMethod(w, r, http.MethodPost) {
		return
	}
	var input struct {
		Revision *int `json:"revision"`
	}
	if !decodeJSON(w, r, &input) {
		return
	}
	revision, ok := requirePositiveRevisionField(w, input.Revision, "revision")
	if !ok {
		return
	}
	receipt, err := s.service.ApproveDocument(r.Context(), planID, revision, actorFromRequest(r))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toDocumentReceiptDTO(receipt))
}

func (s *Server) handleCLIReplaceDocument(w http.ResponseWriter, r *http.Request, planID string) {
	if !requireMethod(w, r, http.MethodPut) {
		return
	}
	var input struct {
		IfRevision *int   `json:"if_revision"`
		Markdown   string `json:"markdown"`
	}
	if !decodeJSON(w, r, &input) {
		return
	}
	revision, ok := requireRevisionField(w, input.IfRevision, "if_revision")
	if !ok {
		return
	}
	receipt, err := s.service.ReplaceDocument(r.Context(), planID, revision, input.Markdown, actorFromRequest(r))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toDocumentReceiptDTO(receipt))
}

func (s *Server) handleCLIAddSection(w http.ResponseWriter, r *http.Request, planID string) {
	if !requireMethod(w, r, http.MethodPost) {
		return
	}
	var input struct {
		IfRevision     *int   `json:"if_revision"`
		Heading        string `json:"heading"`
		Level          int    `json:"level"`
		BodyMarkdown   string `json:"body_markdown"`
		AfterSectionID string `json:"after_section_id"`
	}
	if !decodeJSON(w, r, &input) {
		return
	}
	revision, ok := requireRevisionField(w, input.IfRevision, "if_revision")
	if !ok {
		return
	}
	receipt, err := s.service.AddSection(r.Context(), planID, revision, planapp.NewSection{
		Heading:        input.Heading,
		Level:          input.Level,
		BodyMarkdown:   input.BodyMarkdown,
		AfterSectionID: input.AfterSectionID,
	}, actorFromRequest(r))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toDocumentReceiptDTO(receipt))
}

func (s *Server) handleCLIUpdateSection(w http.ResponseWriter, r *http.Request, planID, sectionID string) {
	if !requireMethod(w, r, http.MethodPatch) {
		return
	}
	var input struct {
		IfRevision     *int    `json:"if_revision"`
		Heading        *string `json:"heading"`
		Level          *int    `json:"level"`
		BodyMarkdown   *string `json:"body_markdown"`
		AppendMarkdown *string `json:"append_markdown"`
	}
	if !decodeJSON(w, r, &input) {
		return
	}
	revision, ok := requireRevisionField(w, input.IfRevision, "if_revision")
	if !ok {
		return
	}
	if input.BodyMarkdown != nil && input.AppendMarkdown != nil {
		writeValidationError(w, "body_markdown and append_markdown are mutually exclusive")
		return
	}
	if input.Heading == nil && input.Level == nil && input.BodyMarkdown == nil && input.AppendMarkdown == nil {
		writeValidationError(w, "section patch must include at least one field")
		return
	}
	patch := planapp.SectionPatch{
		Heading:        input.Heading,
		Level:          input.Level,
		BodyMarkdown:   input.BodyMarkdown,
		AppendMarkdown: input.AppendMarkdown,
	}
	receipt, err := s.service.UpdateSection(r.Context(), planID, sectionID, revision, patch, actorFromRequest(r))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toDocumentReceiptDTO(receipt))
}

func (s *Server) handleCLIRemoveSection(w http.ResponseWriter, r *http.Request, planID, sectionID string) {
	if !requireMethod(w, r, http.MethodDelete) {
		return
	}
	rawRevision := r.URL.Query().Get("if_revision")
	if rawRevision == "" {
		writeValidationError(w, "if_revision is required")
		return
	}
	revision, err := strconv.Atoi(rawRevision)
	if err != nil {
		writeValidationError(w, "if_revision must be an integer")
		return
	}
	if _, ok := requireRevisionValue(w, revision, "if_revision"); !ok {
		return
	}
	receipt, err := s.service.RemoveSection(r.Context(), planID, sectionID, revision, actorFromRequest(r))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toDocumentReceiptDTO(receipt))
}

func (s *Server) handleCLISubmitPlan(w http.ResponseWriter, r *http.Request, planID string) {
	if !requireMethod(w, r, http.MethodPost) {
		return
	}
	var input struct {
		IfRevision *int `json:"if_revision"`
	}
	if !decodeJSON(w, r, &input) {
		return
	}
	revision, ok := requireRevisionField(w, input.IfRevision, "if_revision")
	if !ok {
		return
	}
	receipt, err := s.service.SubmitPlan(r.Context(), planID, revision, actorFromRequest(r))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toDocumentReceiptDTO(receipt))
}
