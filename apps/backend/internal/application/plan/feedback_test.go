package planapp

import (
	"context"
	"errors"
	"strings"
	"testing"

	domainplan "github.com/visual-coordinator/backend/internal/domain/plan"
)

func TestCreateFeedbackBatch(t *testing.T) {
	ctx := context.Background()
	doc := editableDocument(2, DocumentSection{
		ID: "sec_1", Position: 0, Level: 1, Heading: "Título", BodyMarkdown: "Corpo",
	})

	t.Run("success normalizes batch and accepts general and anchored drafts", func(t *testing.T) {
		repo := &fakeRepository{
			planDocument:  doc,
			feedbackBatch: FeedbackBatch{BatchID: "batch-1"},
		}
		service := NewService(repo, nil)
		drafts := []FeedbackDraft{
			{SectionID: "sec_1", Excerpt: "trecho", Comment: "ajustar"},
			{Comment: "comentário geral"},
		}
		batch, err := service.CreateFeedbackBatch(ctx, "plan-1", drafts, "human-1")
		if err != nil {
			t.Fatalf("CreateFeedbackBatch: %v", err)
		}
		if batch.BatchID != "batch-1" || batch.Revision != 2 || batch.Items == nil || len(batch.Items) != 0 {
			t.Fatalf("unexpected batch normalization: %+v", batch)
		}
		if repo.lastPlanID != "plan-1" || repo.lastActor != "human-1" || len(repo.lastDrafts) != 2 {
			t.Fatalf("unexpected forwarded args: %+v", repo)
		}
		if got := strings.Join(repo.calls, ","); got != "GetPlanDocument,CreateFeedbackBatch" {
			t.Fatalf("unexpected calls: %s", got)
		}
	})

	t.Run("accepts batch while in review and preserves returned items", func(t *testing.T) {
		inReview := doc
		inReview.ReviewState = domainplan.ReviewInReview
		items := []FeedbackView{{ID: "fb_1", Status: domainplan.FeedbackOpen}}
		repo := &fakeRepository{
			planDocument:  inReview,
			feedbackBatch: FeedbackBatch{BatchID: "batch-2", Revision: 2, Items: items},
		}
		service := NewService(repo, nil)
		batch, err := service.CreateFeedbackBatch(ctx, "plan-1", []FeedbackDraft{{Comment: "ok"}}, "human")
		if err != nil {
			t.Fatalf("CreateFeedbackBatch in review: %v", err)
		}
		if batch.BatchID != "batch-2" || len(batch.Items) != 1 || batch.Items[0].ID != "fb_1" {
			t.Fatalf("unexpected batch: %+v", batch)
		}
	})

	t.Run("accepts maximum batch size", func(t *testing.T) {
		drafts := make([]FeedbackDraft, 50)
		for index := range drafts {
			drafts[index] = FeedbackDraft{Comment: "ok"}
		}
		repo := &fakeRepository{
			planDocument:  doc,
			feedbackBatch: FeedbackBatch{BatchID: "batch-50", Revision: 2},
		}
		service := NewService(repo, nil)
		if _, err := service.CreateFeedbackBatch(ctx, "plan-1", drafts, "human"); err != nil {
			t.Fatalf("50-item batch rejected: %v", err)
		}
		if len(repo.lastDrafts) != 50 {
			t.Fatalf("expected 50 drafts forwarded, got %d", len(repo.lastDrafts))
		}
	})

	t.Run("rejects approved document", func(t *testing.T) {
		approved := doc
		approved.ReviewState = domainplan.ReviewApproved
		repo := &fakeRepository{planDocument: approved}
		service := NewService(repo, nil)
		_, err := service.CreateFeedbackBatch(ctx, "plan-1", []FeedbackDraft{{Comment: "ok"}}, "human")
		if !errors.Is(err, ErrConflict) {
			t.Fatalf("expected conflict, got %v", err)
		}
		if strings.Contains(strings.Join(repo.calls, ","), "CreateFeedbackBatch") {
			t.Fatalf("approved document must not persist feedback: %v", repo.calls)
		}
	})

	t.Run("validation errors", func(t *testing.T) {
		tooMany := make([]FeedbackDraft, 51)
		for index := range tooMany {
			tooMany[index] = FeedbackDraft{Comment: "ok"}
		}
		cases := []struct {
			name   string
			planID string
			drafts []FeedbackDraft
			setup  func(*fakeRepository)
			want   error
		}{
			{name: "empty plan id", planID: "", drafts: []FeedbackDraft{{Comment: "ok"}}},
			{name: "empty batch", planID: "plan-1", drafts: nil},
			{name: "too many items", planID: "plan-1", drafts: tooMany},
			{name: "empty comment", planID: "plan-1", drafts: []FeedbackDraft{{Comment: ""}}, want: domainplan.ErrEmptyFeedbackComment},
			{name: "blank comment", planID: "plan-1", drafts: []FeedbackDraft{{Comment: " \n\t"}}, want: domainplan.ErrEmptyFeedbackComment},
			{name: "unknown section", planID: "plan-1", drafts: []FeedbackDraft{{SectionID: "missing", Comment: "ok"}}, setup: func(r *fakeRepository) { r.planDocument = doc }},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				repo := &fakeRepository{}
				if tc.setup != nil {
					tc.setup(repo)
				}
				service := NewService(repo, nil)
				_, err := service.CreateFeedbackBatch(ctx, tc.planID, tc.drafts, "human")
				if !errors.Is(err, ErrValidation) {
					t.Fatalf("expected validation error, got %v", err)
				}
				if tc.want != nil && !errors.Is(err, tc.want) {
					t.Fatalf("expected wrapped %v, got %v", tc.want, err)
				}
				if strings.Contains(strings.Join(repo.calls, ","), "CreateFeedbackBatch") {
					t.Fatalf("validation must not persist batch: %v", repo.calls)
				}
			})
		}
	})

	t.Run("repository errors propagate", func(t *testing.T) {
		repo := &fakeRepository{
			methodErrors: map[string]error{"GetPlanDocument": ErrNotFound},
		}
		service := NewService(repo, nil)
		if _, err := service.CreateFeedbackBatch(ctx, "missing", []FeedbackDraft{{Comment: "ok"}}, "human"); !errors.Is(err, ErrNotFound) {
			t.Fatalf("expected not found from document load, got %v", err)
		}

		repo = &fakeRepository{
			planDocument: doc,
			methodErrors: map[string]error{"CreateFeedbackBatch": ErrConflict},
		}
		service = NewService(repo, nil)
		if _, err := service.CreateFeedbackBatch(ctx, "plan-1", []FeedbackDraft{{Comment: "ok"}}, "human"); !errors.Is(err, ErrConflict) {
			t.Fatalf("expected conflict from repository, got %v", err)
		}
	})
}

func TestListFeedback(t *testing.T) {
	ctx := context.Background()

	t.Run("forwards open filter and normalizes nil slice", func(t *testing.T) {
		repo := &fakeRepository{}
		service := NewService(repo, nil)
		items, err := service.ListFeedback(ctx, "plan-1", true)
		if err != nil {
			t.Fatalf("ListFeedback: %v", err)
		}
		if items == nil || len(items) != 0 {
			t.Fatalf("expected empty non-nil slice, got %#v", items)
		}
		if repo.lastPlanID != "plan-1" || !repo.lastOpenOnly {
			t.Fatalf("unexpected args: %+v", repo)
		}
	})

	t.Run("returns repository items", func(t *testing.T) {
		repo := &fakeRepository{feedbackItems: []FeedbackView{{ID: "fb_1"}}}
		service := NewService(repo, nil)
		items, err := service.ListFeedback(ctx, "plan-1", false)
		if err != nil || len(items) != 1 || items[0].ID != "fb_1" {
			t.Fatalf("unexpected items: %+v err=%v", items, err)
		}
		if repo.lastOpenOnly {
			t.Fatal("expected openOnly=false")
		}
	})

	t.Run("validation and repository errors", func(t *testing.T) {
		repo := &fakeRepository{}
		service := NewService(repo, nil)
		if _, err := service.ListFeedback(ctx, "", false); !errors.Is(err, ErrValidation) {
			t.Fatalf("expected validation error, got %v", err)
		}
		if len(repo.calls) != 0 {
			t.Fatalf("validation must not call repository: %v", repo.calls)
		}

		repo = &fakeRepository{methodErrors: map[string]error{"ListPlanFeedback": ErrNotFound}}
		service = NewService(repo, nil)
		if _, err := service.ListFeedback(ctx, "missing", false); !errors.Is(err, ErrNotFound) {
			t.Fatalf("expected not found, got %v", err)
		}
	})
}

func TestResolveFeedback(t *testing.T) {
	ctx := context.Background()

	t.Run("success forwards note and actor", func(t *testing.T) {
		repo := &fakeRepository{resolvedFeedback: FeedbackView{
			ID: "fb_1", Status: domainplan.FeedbackAddressed, ResolutionNote: "feito", AddressedBy: "agent-1",
		}}
		service := NewService(repo, nil)
		feedback, err := service.ResolveFeedback(ctx, "fb_1", "feito", "agent-1")
		if err != nil {
			t.Fatalf("ResolveFeedback: %v", err)
		}
		if feedback.ID != "fb_1" || feedback.Status != domainplan.FeedbackAddressed ||
			feedback.ResolutionNote != "feito" || feedback.AddressedBy != "agent-1" {
			t.Fatalf("unexpected feedback: %+v", feedback)
		}
		if repo.lastFeedbackID != "fb_1" || repo.lastNote != "feito" || repo.lastActor != "agent-1" {
			t.Fatalf("unexpected args: %+v", repo)
		}
	})

	t.Run("allows empty note", func(t *testing.T) {
		repo := &fakeRepository{resolvedFeedback: FeedbackView{ID: "fb_1", Status: domainplan.FeedbackAddressed}}
		service := NewService(repo, nil)
		if _, err := service.ResolveFeedback(ctx, "fb_1", "", "agent-1"); err != nil {
			t.Fatalf("ResolveFeedback with empty note: %v", err)
		}
		if repo.lastNote != "" {
			t.Fatalf("unexpected note: %q", repo.lastNote)
		}
	})

	t.Run("validation and repository conflict", func(t *testing.T) {
		repo := &fakeRepository{}
		service := NewService(repo, nil)
		if _, err := service.ResolveFeedback(ctx, "", "note", "agent"); !errors.Is(err, ErrValidation) {
			t.Fatalf("expected validation error, got %v", err)
		}
		if len(repo.calls) != 0 {
			t.Fatalf("validation must not call repository: %v", repo.calls)
		}

		repo = &fakeRepository{methodErrors: map[string]error{"ResolvePlanFeedback": ErrConflict}}
		service = NewService(repo, nil)
		if _, err := service.ResolveFeedback(ctx, "fb_1", "", "agent"); !errors.Is(err, ErrConflict) {
			t.Fatalf("expected conflict, got %v", err)
		}
	})
}
