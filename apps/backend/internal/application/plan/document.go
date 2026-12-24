package planapp

import (
	"context"
	"fmt"
	"strings"

	domainplan "github.com/visual-coordinator/backend/internal/domain/plan"
)

func (s *Service) GetDocument(ctx context.Context, planID string) (PlanDocument, error) {
	if planID == "" {
		return PlanDocument{}, validationf("plan id is required")
	}
	document, err := s.repository.GetPlanDocument(ctx, planID)
	if err != nil {
		return PlanDocument{}, err
	}
	return normalizePlanDocument(document), nil
}

func (s *Service) ReplaceDocument(ctx context.Context, planID string, expectedRevision int, markdown, actor string) (DocumentReceipt, error) {
	if planID == "" {
		return DocumentReceipt{}, validationf("plan id is required")
	}
	if expectedRevision < 0 {
		return DocumentReceipt{}, validationf("expected revision must not be negative")
	}
	sections, err := domainplan.ParseMarkdown(markdown)
	if err != nil {
		return DocumentReceipt{}, wrapValidation(err)
	}
	if _, err := s.ensureEditableDocument(ctx, planID, expectedRevision); err != nil {
		return DocumentReceipt{}, err
	}
	receipt, err := s.repository.ReplacePlanDocument(ctx, planID, expectedRevision, sections, actor)
	if err != nil {
		return DocumentReceipt{}, err
	}
	if receipt.Revision == 0 {
		receipt.Revision = expectedRevision + 1
	}
	s.broadcast(planID, receipt.Revision)
	return receipt, nil
}

func (s *Service) AddSection(ctx context.Context, planID string, expectedRevision int, input NewSection, actor string) (DocumentReceipt, error) {
	if planID == "" {
		return DocumentReceipt{}, validationf("plan id is required")
	}
	if expectedRevision < 0 {
		return DocumentReceipt{}, validationf("expected revision must not be negative")
	}
	if err := domainplan.ValidateSection(domainplan.Section{
		Level:        input.Level,
		Heading:      input.Heading,
		BodyMarkdown: input.BodyMarkdown,
	}); err != nil {
		return DocumentReceipt{}, wrapValidation(err)
	}
	document, err := s.ensureEditableDocument(ctx, planID, expectedRevision)
	if err != nil {
		return DocumentReceipt{}, err
	}
	if input.AfterSectionID != "" {
		if _, ok := findDocumentSection(document.Sections, input.AfterSectionID); !ok {
			return DocumentReceipt{}, validationf("after section %q not found in plan document", input.AfterSectionID)
		}
	}
	receipt, err := s.repository.AddPlanSection(ctx, planID, expectedRevision, input, actor)
	if err != nil {
		return DocumentReceipt{}, err
	}
	if receipt.Revision == 0 {
		receipt.Revision = expectedRevision + 1
	}
	s.broadcast(planID, receipt.Revision)
	return receipt, nil
}

func (s *Service) UpdateSection(ctx context.Context, planID, sectionID string, expectedRevision int, patch SectionPatch, actor string) (DocumentReceipt, error) {
	if planID == "" || sectionID == "" {
		return DocumentReceipt{}, validationf("plan id and section id are required")
	}
	if expectedRevision < 0 {
		return DocumentReceipt{}, validationf("expected revision must not be negative")
	}
	if err := validateSectionPatchShape(patch); err != nil {
		return DocumentReceipt{}, err
	}
	document, err := s.ensureEditableDocument(ctx, planID, expectedRevision)
	if err != nil {
		return DocumentReceipt{}, err
	}
	existing, ok := findDocumentSection(document.Sections, sectionID)
	if !ok {
		return DocumentReceipt{}, fmt.Errorf("%w: section %q not found in plan document", ErrNotFound, sectionID)
	}
	if _, err := applySectionPatch(existing, patch); err != nil {
		return DocumentReceipt{}, err
	}
	receipt, err := s.repository.UpdatePlanSection(ctx, planID, sectionID, expectedRevision, patch, actor)
	if err != nil {
		return DocumentReceipt{}, err
	}
	if receipt.Revision == 0 {
		receipt.Revision = expectedRevision + 1
	}
	if receipt.SectionID == "" {
		receipt.SectionID = sectionID
	}
	s.broadcast(planID, receipt.Revision)
	return receipt, nil
}

func (s *Service) RemoveSection(ctx context.Context, planID, sectionID string, expectedRevision int, actor string) (DocumentReceipt, error) {
	if planID == "" || sectionID == "" {
		return DocumentReceipt{}, validationf("plan id and section id are required")
	}
	if expectedRevision < 0 {
		return DocumentReceipt{}, validationf("expected revision must not be negative")
	}
	document, err := s.ensureEditableDocument(ctx, planID, expectedRevision)
	if err != nil {
		return DocumentReceipt{}, err
	}
	if _, ok := findDocumentSection(document.Sections, sectionID); !ok {
		return DocumentReceipt{}, fmt.Errorf("%w: section %q not found in plan document", ErrNotFound, sectionID)
	}
	receipt, err := s.repository.RemovePlanSection(ctx, planID, sectionID, expectedRevision, actor)
	if err != nil {
		return DocumentReceipt{}, err
	}
	if receipt.Revision == 0 {
		receipt.Revision = expectedRevision + 1
	}
	if receipt.SectionID == "" {
		receipt.SectionID = sectionID
	}
	s.broadcast(planID, receipt.Revision)
	return receipt, nil
}

func (s *Service) SubmitPlan(ctx context.Context, planID string, expectedRevision int, actor string) (DocumentReceipt, error) {
	if planID == "" {
		return DocumentReceipt{}, validationf("plan id is required")
	}
	if expectedRevision < 0 {
		return DocumentReceipt{}, validationf("expected revision must not be negative")
	}
	document, err := s.ensureEditableDocument(ctx, planID, expectedRevision)
	if err != nil {
		return DocumentReceipt{}, err
	}
	if document.Revision < 1 || !documentHasContent(document) {
		return DocumentReceipt{}, Conflictf("document is empty")
	}
	if document.ApprovedRevision != nil {
		return DocumentReceipt{}, Conflictf("document is already approved")
	}
	openFeedback, err := s.repository.ListPlanFeedback(ctx, planID, true)
	if err != nil {
		return DocumentReceipt{}, err
	}
	if len(openFeedback) > 0 {
		return DocumentReceipt{}, Conflictf("document has open feedback")
	}
	receipt, err := s.repository.SubmitPlanDocument(ctx, planID, expectedRevision, actor)
	if err != nil {
		return DocumentReceipt{}, err
	}
	if receipt.Revision == 0 {
		receipt.Revision = document.Revision
	}
	s.broadcast(planID, receipt.Revision)
	return receipt, nil
}

func (s *Service) ApproveDocument(ctx context.Context, planID string, revision int, actor string) (DocumentReceipt, error) {
	if planID == "" {
		return DocumentReceipt{}, validationf("plan id is required")
	}
	if revision < 1 {
		return DocumentReceipt{}, validationf("revision must be at least 1")
	}
	receipt, err := s.repository.ApprovePlanDocument(ctx, planID, revision, actor)
	if err != nil {
		return DocumentReceipt{}, err
	}
	if receipt.Revision == 0 {
		receipt.Revision = revision
	}
	s.broadcast(planID, receipt.Revision)
	return receipt, nil
}

// ensureEditableDocument loads the current document snapshot and checks the
// optimistic revision and planning review state before a document mutation.
// Persistence still revalidates these gates transactionally.
func (s *Service) ensureEditableDocument(ctx context.Context, planID string, expectedRevision int) (PlanDocument, error) {
	document, err := s.GetDocument(ctx, planID)
	if err != nil {
		return PlanDocument{}, err
	}
	if document.ReviewState != domainplan.ReviewPlanning {
		return PlanDocument{}, Conflictf("document is not editable in review state %q", document.ReviewState)
	}
	if document.Revision != expectedRevision {
		return PlanDocument{}, Conflictf("revision conflict: current revision is %d", document.Revision)
	}
	return document, nil
}

func (s *Service) broadcast(planID string, revision int) {
	if s.broadcaster != nil {
		s.broadcaster.Publish(planID, revision)
	}
}

func normalizePlanDocument(document PlanDocument) PlanDocument {
	if document.Revision <= 0 {
		document.Revision = 0
		document.ReviewState = domainplan.ReviewPlanning
		document.SubmittedRevision = nil
		document.ApprovedRevision = nil
		document.Markdown = ""
		document.Sections = []DocumentSection{}
		return document
	}
	if document.Sections == nil {
		document.Sections = []DocumentSection{}
	}
	if !document.ReviewState.Valid() {
		document.ReviewState = domainplan.ReviewPlanning
	}
	return document
}

func documentHasContent(document PlanDocument) bool {
	for _, section := range document.Sections {
		if strings.TrimSpace(section.Heading) != "" || strings.TrimSpace(section.BodyMarkdown) != "" {
			return true
		}
	}
	return false
}

func findDocumentSection(sections []DocumentSection, sectionID string) (DocumentSection, bool) {
	for _, section := range sections {
		if section.ID == sectionID {
			return section, true
		}
	}
	return DocumentSection{}, false
}

func validateSectionPatchShape(patch SectionPatch) error {
	if patch.BodyMarkdown != nil && patch.AppendMarkdown != nil {
		return validationf("body_markdown and append_markdown are mutually exclusive")
	}
	if patch.Heading == nil && patch.Level == nil && patch.BodyMarkdown == nil && patch.AppendMarkdown == nil {
		return validationf("section patch must include at least one field")
	}
	return nil
}

func applySectionPatch(existing DocumentSection, patch SectionPatch) (domainplan.Section, error) {
	level := existing.Level
	heading := existing.Heading
	body := existing.BodyMarkdown
	if patch.Level != nil {
		level = *patch.Level
	}
	if patch.Heading != nil {
		heading = *patch.Heading
	}
	if patch.BodyMarkdown != nil {
		body = *patch.BodyMarkdown
	} else if patch.AppendMarkdown != nil {
		body = appendSectionBody(body, *patch.AppendMarkdown)
	}
	section := domainplan.Section{Level: level, Heading: heading, BodyMarkdown: body}
	if err := domainplan.ValidateSection(section); err != nil {
		return domainplan.Section{}, wrapValidation(err)
	}
	return section, nil
}

func appendSectionBody(body, addition string) string {
	if addition == "" {
		return body
	}
	if body == "" {
		return addition
	}
	if strings.HasSuffix(body, "\n") {
		return body + addition
	}
	return body + "\n" + addition
}
