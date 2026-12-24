package sqlite

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	planapp "github.com/visual-coordinator/backend/internal/application/plan"
	domainplan "github.com/visual-coordinator/backend/internal/domain/plan"
)

func TestCreateFeedbackBatchAndListPlanFeedback(t *testing.T) {
	ctx := context.Background()
	store, repository := newTestRepository(t)
	planItem, err := repository.CreatePlan(ctx, "MVP", "", "actor")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repository.ReplacePlanDocument(ctx, planItem.ID, 0, parseDocumentSections(t, "# Title\n\nBody\n\n## Details\n\nMore\n"), "agent"); err != nil {
		t.Fatal(err)
	}
	document, err := repository.GetPlanDocument(ctx, planItem.ID)
	if err != nil {
		t.Fatal(err)
	}
	firstSectionID := document.Sections[0].ID
	secondSectionID := document.Sections[1].ID

	batch, err := repository.CreateFeedbackBatch(ctx, planItem.ID, []planapp.FeedbackDraft{
		{SectionID: firstSectionID, Excerpt: "Body", Comment: "fix body"},
		{Comment: "general note"},
	}, "human")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(batch.BatchID, "batch_") || batch.Revision != 1 || len(batch.Items) != 2 {
		t.Fatalf("unexpected batch: %+v", batch)
	}
	anchored := batch.Items[0]
	if !strings.HasPrefix(anchored.ID, "fb_") || anchored.SectionID == nil || *anchored.SectionID != firstSectionID ||
		anchored.SectionHeading != "Title" || anchored.Excerpt != "Body" || anchored.Comment != "fix body" ||
		anchored.Status != domainplan.FeedbackOpen || anchored.BatchID != batch.BatchID ||
		anchored.PlanID != planItem.ID || anchored.Revision != 1 || anchored.CreatedAt.IsZero() ||
		anchored.AddressedAt != nil {
		t.Fatalf("unexpected anchored feedback: %+v", anchored)
	}
	general := batch.Items[1]
	if general.SectionID != nil || general.SectionHeading != "" || general.Comment != "general note" {
		t.Fatalf("unexpected general feedback: %+v", general)
	}

	var feedbackEvents int
	if err := store.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM events WHERE plan_id = ? AND type = 'plan.feedback_submitted'", planItem.ID).Scan(&feedbackEvents); err != nil {
		t.Fatal(err)
	}
	if feedbackEvents != 1 {
		t.Fatalf("expected one feedback event, got %d", feedbackEvents)
	}
	var payloadText, taskID string
	if err := store.db.QueryRowContext(ctx, "SELECT payload, COALESCE(task_id, '') FROM events WHERE plan_id = ? AND type = 'plan.feedback_submitted'", planItem.ID).Scan(&payloadText, &taskID); err != nil {
		t.Fatal(err)
	}
	var payload map[string]any
	if err := json.Unmarshal([]byte(payloadText), &payload); err != nil {
		t.Fatal(err)
	}
	if payload["batch_id"] != batch.BatchID || payload["count"] != float64(2) || payload["revision"] != float64(1) || taskID != "" {
		t.Fatalf("unexpected feedback event payload=%s task=%q", payloadText, taskID)
	}
	if strings.Contains(payloadText, "fix body") || strings.Contains(payloadText, "Body") {
		t.Fatalf("feedback event must not contain feedback/markdown content: %s", payloadText)
	}

	all, err := repository.ListPlanFeedback(ctx, planItem.ID, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 2 {
		t.Fatalf("expected two feedback items: %+v", all)
	}
	open, err := repository.ListPlanFeedback(ctx, planItem.ID, true)
	if err != nil || len(open) != 2 {
		t.Fatalf("expected two open feedback items: %+v %v", open, err)
	}

	newHeading := "Title changed"
	if _, err := repository.UpdatePlanSection(ctx, planItem.ID, firstSectionID, 1, planapp.SectionPatch{Heading: &newHeading}, "agent"); err != nil {
		t.Fatal(err)
	}
	items, err := repository.ListPlanFeedback(ctx, planItem.ID, false)
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range items {
		if item.SectionID != nil && *item.SectionID == firstSectionID && item.SectionHeading != "Title" {
			t.Fatalf("feedback heading snapshot must not change: %+v", item)
		}
	}
	updatedDocument, err := repository.GetPlanDocument(ctx, planItem.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updatedDocument.Sections[0].ID != firstSectionID || updatedDocument.Sections[1].ID != secondSectionID {
		t.Fatalf("section IDs must remain stable")
	}

	if _, err := repository.RemovePlanSection(ctx, planItem.ID, firstSectionID, 2, "agent"); err != nil {
		t.Fatal(err)
	}
	items, err = repository.ListPlanFeedback(ctx, planItem.ID, false)
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range items {
		if item.ID == anchored.ID {
			if item.SectionID != nil || item.SectionHeading != "Title" {
				t.Fatalf("removed section must detach feedback but preserve heading snapshot: %+v", item)
			}
		}
	}

	if _, err := repository.ListPlanFeedback(ctx, "missing", false); !errors.Is(err, planapp.ErrNotFound) {
		t.Fatalf("expected missing plan not found, got %v", err)
	}
}

func TestCreateFeedbackBatchValidationAndAtomicity(t *testing.T) {
	ctx := context.Background()
	store, repository := newTestRepository(t)
	planItem, err := repository.CreatePlan(ctx, "MVP", "", "actor")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repository.ReplacePlanDocument(ctx, planItem.ID, 0, parseDocumentSections(t, "# Title\n\nBody\n"), "agent"); err != nil {
		t.Fatal(err)
	}
	document, err := repository.GetPlanDocument(ctx, planItem.ID)
	if err != nil {
		t.Fatal(err)
	}
	otherPlan, err := repository.CreatePlan(ctx, "Other", "", "actor")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repository.ReplacePlanDocument(ctx, otherPlan.ID, 0, parseDocumentSections(t, "# Other\n\nBody\n"), "agent"); err != nil {
		t.Fatal(err)
	}
	otherDocument, err := repository.GetPlanDocument(ctx, otherPlan.ID)
	if err != nil {
		t.Fatal(err)
	}

	tooMany := make([]planapp.FeedbackDraft, 51)
	for index := range tooMany {
		tooMany[index] = planapp.FeedbackDraft{Comment: "ok"}
	}
	cases := []struct {
		name       string
		planID     string
		drafts     []planapp.FeedbackDraft
		wantErr    error
		wantDomain error
	}{
		{name: "missing plan", planID: "missing", drafts: []planapp.FeedbackDraft{{Comment: "ok"}}, wantErr: planapp.ErrNotFound},
		{name: "empty batch", planID: planItem.ID, drafts: nil, wantErr: planapp.ErrValidation},
		{name: "too many", planID: planItem.ID, drafts: tooMany, wantErr: planapp.ErrValidation},
		{name: "empty comment", planID: planItem.ID, drafts: []planapp.FeedbackDraft{{Comment: ""}}, wantErr: planapp.ErrValidation, wantDomain: domainplan.ErrEmptyFeedbackComment},
		{name: "blank comment", planID: planItem.ID, drafts: []planapp.FeedbackDraft{{Comment: " \n\t"}}, wantErr: planapp.ErrValidation, wantDomain: domainplan.ErrEmptyFeedbackComment},
		{name: "unknown section", planID: planItem.ID, drafts: []planapp.FeedbackDraft{{Comment: "ok"}, {SectionID: "sec_missing", Comment: "bad"}}, wantErr: planapp.ErrValidation},
		{name: "foreign section", planID: planItem.ID, drafts: []planapp.FeedbackDraft{{SectionID: document.Sections[0].ID, Comment: "ok"}, {SectionID: otherDocument.Sections[0].ID, Comment: "bad"}}, wantErr: planapp.ErrValidation},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := repository.CreateFeedbackBatch(ctx, tc.planID, tc.drafts, "human")
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("expected %v, got %v", tc.wantErr, err)
			}
			if tc.wantDomain != nil && !errors.Is(err, tc.wantDomain) {
				t.Fatalf("expected wrapped %v, got %v", tc.wantDomain, err)
			}
		})
	}
	var feedbackCount, eventCount int
	if err := store.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM plan_feedback").Scan(&feedbackCount); err != nil {
		t.Fatal(err)
	}
	if err := store.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM events WHERE type = 'plan.feedback_submitted'").Scan(&eventCount); err != nil {
		t.Fatal(err)
	}
	if feedbackCount != 0 || eventCount != 0 {
		t.Fatalf("invalid batches must be atomic and persist nothing: feedback=%d events=%d", feedbackCount, eventCount)
	}
}

func TestCreateFeedbackBatchTransitionsAndGates(t *testing.T) {
	ctx := context.Background()
	t.Run("in review returns to planning", func(t *testing.T) {
		store, repository := newTestRepository(t)
		planItem, err := repository.CreatePlan(ctx, "MVP", "", "actor")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := repository.ReplacePlanDocument(ctx, planItem.ID, 0, parseDocumentSections(t, "# Title\n\nBody\n"), "agent"); err != nil {
			t.Fatal(err)
		}
		if _, err := repository.SubmitPlanDocument(ctx, planItem.ID, 1, "agent"); err != nil {
			t.Fatal(err)
		}
		document, err := repository.GetPlanDocument(ctx, planItem.ID)
		if err != nil {
			t.Fatal(err)
		}
		if document.ReviewState != domainplan.ReviewInReview {
			t.Fatalf("expected in_review before feedback: %+v", document)
		}
		batch, err := repository.CreateFeedbackBatch(ctx, planItem.ID, []planapp.FeedbackDraft{{Comment: "needs work"}}, "human")
		if err != nil {
			t.Fatal(err)
		}
		if batch.Revision != 1 || len(batch.Items) != 1 {
			t.Fatalf("unexpected batch: %+v", batch)
		}
		document, err = repository.GetPlanDocument(ctx, planItem.ID)
		if err != nil {
			t.Fatal(err)
		}
		if document.ReviewState != domainplan.ReviewPlanning || document.SubmittedRevision != nil {
			t.Fatalf("feedback must return document to planning: %+v", document)
		}
		var submittedAt *string
		if err := store.db.QueryRowContext(ctx, "SELECT submitted_at FROM plan_documents WHERE plan_id = ?", planItem.ID).Scan(&submittedAt); err != nil {
			t.Fatal(err)
		}
		if submittedAt != nil {
			t.Fatalf("submitted_at must be cleared, got %q", *submittedAt)
		}
	})

	t.Run("rejects non-draft plans", func(t *testing.T) {
		store, repository := newTestRepository(t)
		activePlan := createApprovedPlan(t, repository, "Active", "", "actor")
		if _, err := repository.CreateFeedbackBatch(ctx, activePlan.ID, []planapp.FeedbackDraft{{Comment: "late"}}, "human"); !errors.Is(err, planapp.ErrConflict) {
			t.Fatalf("expected active plan conflict, got %v", err)
		}
		for _, status := range []domainplan.Status{domainplan.Completed, domainplan.Cancelled} {
			planItem, err := repository.CreatePlan(ctx, string(status), "", "actor")
			if err != nil {
				t.Fatal(err)
			}
			if _, err := repository.ReplacePlanDocument(ctx, planItem.ID, 0, parseDocumentSections(t, "# Title\n\nBody\n"), "agent"); err != nil {
				t.Fatal(err)
			}
			execSQL(t, store, "UPDATE plans SET status = ? WHERE id = ?", status, planItem.ID)
			if _, err := repository.CreateFeedbackBatch(ctx, planItem.ID, []planapp.FeedbackDraft{{Comment: "late"}}, "human"); !errors.Is(err, planapp.ErrConflict) {
				t.Fatalf("expected %s plan conflict, got %v", status, err)
			}
		}
	})

	t.Run("event failure rolls back batch and submission state", func(t *testing.T) {
		store, repository := newTestRepository(t)
		planItem, err := repository.CreatePlan(ctx, "MVP", "", "actor")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := repository.ReplacePlanDocument(ctx, planItem.ID, 0, parseDocumentSections(t, "# Title\n\nBody\n"), "agent"); err != nil {
			t.Fatal(err)
		}
		if _, err := repository.SubmitPlanDocument(ctx, planItem.ID, 1, "agent"); err != nil {
			t.Fatal(err)
		}
		execSQL(t, store, "DROP TABLE events")
		if _, err := repository.CreateFeedbackBatch(ctx, planItem.ID, []planapp.FeedbackDraft{{Comment: "needs work"}}, "human"); err == nil {
			t.Fatal("expected feedback event failure")
		}
		var feedbackCount int
		if err := store.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM plan_feedback").Scan(&feedbackCount); err != nil {
			t.Fatal(err)
		}
		if feedbackCount != 0 {
			t.Fatalf("feedback must roll back, got %d rows", feedbackCount)
		}
		document, err := repository.GetPlanDocument(ctx, planItem.ID)
		if err != nil {
			t.Fatal(err)
		}
		if document.ReviewState != domainplan.ReviewInReview || document.SubmittedRevision == nil || *document.SubmittedRevision != 1 {
			t.Fatalf("submission must remain intact after rollback: %+v", document)
		}
	})
}

func TestResolvePlanFeedback(t *testing.T) {
	ctx := context.Background()
	store, repository := newTestRepository(t)
	planItem, err := repository.CreatePlan(ctx, "MVP", "", "actor")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repository.ReplacePlanDocument(ctx, planItem.ID, 0, parseDocumentSections(t, "# Title\n\nBody\n"), "agent"); err != nil {
		t.Fatal(err)
	}
	document, err := repository.GetPlanDocument(ctx, planItem.ID)
	if err != nil {
		t.Fatal(err)
	}
	batch, err := repository.CreateFeedbackBatch(ctx, planItem.ID, []planapp.FeedbackDraft{
		{SectionID: document.Sections[0].ID, Excerpt: "Body", Comment: "first"},
		{Comment: "second"},
	}, "human")
	if err != nil {
		t.Fatal(err)
	}
	target := batch.Items[0]

	resolved, err := repository.ResolvePlanFeedback(ctx, target.ID, "done", "agent-1")
	if err != nil {
		t.Fatal(err)
	}
	if resolved.Status != domainplan.FeedbackAddressed || resolved.ResolutionNote != "done" ||
		resolved.AddressedBy != "agent-1" || resolved.AddressedAt == nil ||
		resolved.SectionID == nil || *resolved.SectionID != document.Sections[0].ID ||
		resolved.SectionHeading != "Title" {
		t.Fatalf("unexpected resolved feedback: %+v", resolved)
	}
	var eventCount int
	if err := store.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM events WHERE plan_id = ? AND type = 'plan.feedback_addressed'", planItem.ID).Scan(&eventCount); err != nil {
		t.Fatal(err)
	}
	if eventCount != 1 {
		t.Fatalf("expected one addressed event, got %d", eventCount)
	}
	var payloadText, taskID string
	if err := store.db.QueryRowContext(ctx, "SELECT payload, COALESCE(task_id, '') FROM events WHERE plan_id = ? AND type = 'plan.feedback_addressed'", planItem.ID).Scan(&payloadText, &taskID); err != nil {
		t.Fatal(err)
	}
	var payload map[string]any
	if err := json.Unmarshal([]byte(payloadText), &payload); err != nil {
		t.Fatal(err)
	}
	if payload["feedback_id"] != target.ID || taskID != "" {
		t.Fatalf("unexpected resolved event payload=%s task=%q", payloadText, taskID)
	}

	open, err := repository.ListPlanFeedback(ctx, planItem.ID, true)
	if err != nil || len(open) != 1 || open[0].ID != batch.Items[1].ID {
		t.Fatalf("expected only second item open: %+v %v", open, err)
	}
	all, err := repository.ListPlanFeedback(ctx, planItem.ID, false)
	if err != nil || len(all) != 2 {
		t.Fatalf("expected two items overall: %+v %v", all, err)
	}
	var addressed *planapp.FeedbackView
	for index := range all {
		if all[index].ID == target.ID {
			addressed = &all[index]
		}
	}
	if addressed == nil || addressed.Status != domainplan.FeedbackAddressed || addressed.ResolutionNote != "done" ||
		addressed.AddressedBy != "agent-1" || addressed.AddressedAt == nil {
		t.Fatalf("unexpected persisted addressed feedback: %+v", addressed)
	}

	if _, err := repository.ResolvePlanFeedback(ctx, target.ID, "again", "agent-2"); !errors.Is(err, planapp.ErrConflict) {
		t.Fatalf("expected conflict resolving twice, got %v", err)
	}
	var persistedNote, persistedActor string
	if err := store.db.QueryRowContext(ctx, "SELECT resolution_note, addressed_by FROM plan_feedback WHERE id = ?", target.ID).Scan(&persistedNote, &persistedActor); err != nil {
		t.Fatal(err)
	}
	if persistedNote != "done" || persistedActor != "agent-1" {
		t.Fatalf("second resolve must not change feedback: %q %q", persistedNote, persistedActor)
	}
	if err := store.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM events WHERE plan_id = ? AND type = 'plan.feedback_addressed'", planItem.ID).Scan(&eventCount); err != nil {
		t.Fatal(err)
	}
	if eventCount != 1 {
		t.Fatalf("second resolve must not create event, got %d", eventCount)
	}
	if _, err := repository.ResolvePlanFeedback(ctx, "missing", "", "agent"); !errors.Is(err, planapp.ErrNotFound) {
		t.Fatalf("expected missing feedback not found, got %v", err)
	}
}

func TestResolvePlanFeedbackRollsBackOnEventFailure(t *testing.T) {
	ctx := context.Background()
	store, repository := newTestRepository(t)
	planItem, err := repository.CreatePlan(ctx, "MVP", "", "actor")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repository.ReplacePlanDocument(ctx, planItem.ID, 0, parseDocumentSections(t, "# Title\n\nBody\n"), "agent"); err != nil {
		t.Fatal(err)
	}
	batch, err := repository.CreateFeedbackBatch(ctx, planItem.ID, []planapp.FeedbackDraft{{Comment: "first"}}, "human")
	if err != nil {
		t.Fatal(err)
	}
	target := batch.Items[0]
	execSQL(t, store, "DROP TABLE events")
	if _, err := repository.ResolvePlanFeedback(ctx, target.ID, "done", "agent"); err == nil {
		t.Fatal("expected resolution event failure")
	}
	items, err := repository.ListPlanFeedback(ctx, planItem.ID, false)
	if err != nil || len(items) != 1 {
		t.Fatalf("expected persisted feedback: %+v %v", items, err)
	}
	item := items[0]
	if item.Status != domainplan.FeedbackOpen || item.ResolutionNote != "" || item.AddressedBy != "" || item.AddressedAt != nil {
		t.Fatalf("resolution must roll back: %+v", item)
	}
}
