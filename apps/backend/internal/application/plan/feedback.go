package planapp

import (
	"context"

	domainplan "github.com/visual-coordinator/backend/internal/domain/plan"
)

func (s *Service) CreateFeedbackBatch(ctx context.Context, planID string, drafts []FeedbackDraft, actor string) (FeedbackBatch, error) {
	if planID == "" {
		return FeedbackBatch{}, validationf("plan id is required")
	}
	if len(drafts) < 1 || len(drafts) > 50 {
		return FeedbackBatch{}, validationf("feedback batch must contain between 1 and 50 items")
	}
	for _, draft := range drafts {
		feedback := domainplan.Feedback{
			SectionID: draft.SectionID,
			Excerpt:   draft.Excerpt,
			Comment:   draft.Comment,
			Status:    domainplan.FeedbackOpen,
		}
		if err := feedback.Validate(); err != nil {
			return FeedbackBatch{}, wrapValidation(err)
		}
	}
	document, err := s.GetDocument(ctx, planID)
	if err != nil {
		return FeedbackBatch{}, err
	}
	if document.ReviewState == domainplan.ReviewApproved {
		return FeedbackBatch{}, Conflictf("feedback is not accepted for approved document")
	}
	for _, draft := range drafts {
		if draft.SectionID == "" {
			continue
		}
		if _, ok := findDocumentSection(document.Sections, draft.SectionID); !ok {
			return FeedbackBatch{}, validationf("section %q not found in plan document", draft.SectionID)
		}
	}
	batch, err := s.repository.CreateFeedbackBatch(ctx, planID, drafts, actor)
	if err != nil {
		return FeedbackBatch{}, err
	}
	if batch.Items == nil {
		batch.Items = []FeedbackView{}
	}
	if batch.Revision == 0 {
		batch.Revision = document.Revision
	}
	return batch, nil
}

func (s *Service) ListFeedback(ctx context.Context, planID string, openOnly bool) ([]FeedbackView, error) {
	if planID == "" {
		return nil, validationf("plan id is required")
	}
	items, err := s.repository.ListPlanFeedback(ctx, planID, openOnly)
	if err != nil {
		return nil, err
	}
	if items == nil {
		items = []FeedbackView{}
	}
	return items, nil
}

func (s *Service) ResolveFeedback(ctx context.Context, feedbackID, note, actor string) (FeedbackView, error) {
	if feedbackID == "" {
		return FeedbackView{}, validationf("feedback id is required")
	}
	return s.repository.ResolvePlanFeedback(ctx, feedbackID, note, actor)
}
