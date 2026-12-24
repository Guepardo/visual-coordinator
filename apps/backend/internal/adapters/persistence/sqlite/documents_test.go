package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	planapp "github.com/visual-coordinator/backend/internal/application/plan"
	domainplan "github.com/visual-coordinator/backend/internal/domain/plan"
)

func stringPtr(value string) *string { return &value }

func parseDocumentSections(t *testing.T, markdown string) []domainplan.Section {
	t.Helper()
	sections, err := domainplan.ParseMarkdown(markdown)
	if err != nil {
		t.Fatal(err)
	}
	return sections
}

func documentEventCount(t *testing.T, store *Store, planID string) int {
	t.Helper()
	var count int
	if err := store.db.QueryRowContext(context.Background(), "SELECT COUNT(*) FROM events WHERE plan_id = ? AND type = 'plan.document_updated'", planID).Scan(&count); err != nil {
		t.Fatal(err)
	}
	return count
}

func TestGetPlanDocumentMissingPlanAndEmptyDocument(t *testing.T) {
	ctx := context.Background()
	_, repository := newTestRepository(t)

	if _, err := repository.GetPlanDocument(ctx, "missing"); !errors.Is(err, planapp.ErrNotFound) {
		t.Fatalf("expected missing plan not found, got %v", err)
	}
	created, err := repository.CreatePlan(ctx, "MVP", "", "actor")
	if err != nil {
		t.Fatal(err)
	}
	document, err := repository.GetPlanDocument(ctx, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if document.PlanID != created.ID || document.Revision != 0 || document.ReviewState != domainplan.ReviewPlanning {
		t.Fatalf("unexpected empty document: %+v", document)
	}
	if document.Sections == nil || len(document.Sections) != 0 || document.Markdown != "" {
		t.Fatalf("expected empty initialized document: %+v", document)
	}
	if document.SubmittedRevision != nil || document.ApprovedRevision != nil || document.UpdatedBy != "" {
		t.Fatalf("unexpected revisions on empty document: %+v", document)
	}
}

func TestReplacePlanDocumentLifecycleAndRevisionConflicts(t *testing.T) {
	ctx := context.Background()
	store, repository := newTestRepository(t)
	planItem, err := repository.CreatePlan(ctx, "MVP", "", "actor")
	if err != nil {
		t.Fatal(err)
	}

	if _, err := repository.ReplacePlanDocument(ctx, "missing", 0, parseDocumentSections(t, "# Plan\n"), "actor"); !errors.Is(err, planapp.ErrNotFound) {
		t.Fatalf("expected missing plan not found, got %v", err)
	}
	if _, err := repository.ReplacePlanDocument(ctx, planItem.ID, 0, []domainplan.Section{{Level: 9}}, "actor"); !errors.Is(err, planapp.ErrValidation) {
		t.Fatalf("expected validation error, got %v", err)
	}

	receipt, err := repository.ReplacePlanDocument(ctx, planItem.ID, 0, parseDocumentSections(t, "# Title\n\nBody\n\n## Sub\n\nMore\n"), "agent-1")
	if err != nil {
		t.Fatal(err)
	}
	if receipt.Revision != 1 {
		t.Fatalf("unexpected first receipt: %+v", receipt)
	}
	document, err := repository.GetPlanDocument(ctx, planItem.ID)
	if err != nil {
		t.Fatal(err)
	}
	if document.Revision != 1 || document.UpdatedBy != "agent-1" || document.UpdatedAt.IsZero() {
		t.Fatalf("unexpected document metadata: %+v", document)
	}
	if len(document.Sections) != 2 || !strings.HasPrefix(document.Sections[0].ID, "sec_") {
		t.Fatalf("unexpected sections: %+v", document.Sections)
	}
	if document.Sections[0].Position != 0 || document.Sections[1].Position != 1 ||
		document.Sections[0].Heading != "Title" || document.Sections[0].BodyMarkdown != "Body" ||
		document.Sections[1].Heading != "Sub" || document.Sections[1].BodyMarkdown != "More" {
		t.Fatalf("unexpected section contents: %+v", document.Sections)
	}
	if document.Markdown != "# Title\n\nBody\n\n## Sub\n\nMore\n" {
		t.Fatalf("unexpected markdown: %q", document.Markdown)
	}
	oldID := document.Sections[0].ID

	stale, err := repository.ReplacePlanDocument(ctx, planItem.ID, 0, parseDocumentSections(t, "# Other\n"), "actor")
	if !errors.Is(err, planapp.ErrConflict) {
		t.Fatalf("expected revision conflict, got %+v %v", stale, err)
	}
	var conflict *RevisionConflictError
	if !errors.As(err, &conflict) || conflict.CurrentRevision != 1 || conflict.ExpectedRevision != 0 {
		t.Fatalf("expected typed revision conflict, got %#v", err)
	}

	receipt, err = repository.ReplacePlanDocument(ctx, planItem.ID, 1, parseDocumentSections(t, "# Updated\n\nNew body\n"), "agent-2")
	if err != nil {
		t.Fatal(err)
	}
	if receipt.Revision != 2 {
		t.Fatalf("unexpected second receipt: %+v", receipt)
	}
	document, err = repository.GetPlanDocument(ctx, planItem.ID)
	if err != nil {
		t.Fatal(err)
	}
	if document.Revision != 2 || len(document.Sections) != 1 || document.Sections[0].ID == oldID ||
		document.Sections[0].Heading != "Updated" || document.Markdown != "# Updated\n\nNew body\n" {
		t.Fatalf("unexpected replaced document: %+v", document)
	}
	if got := documentEventCount(t, store, planItem.ID); got != 2 {
		t.Fatalf("expected one update event per replace, got %d", got)
	}
	var payloadText string
	if err := store.db.QueryRowContext(ctx, "SELECT payload FROM events WHERE plan_id = ? AND type = 'plan.document_updated' ORDER BY created_at DESC, id DESC LIMIT 1", planItem.ID).Scan(&payloadText); err != nil {
		t.Fatal(err)
	}
	var payload map[string]any
	if err := json.Unmarshal([]byte(payloadText), &payload); err != nil {
		t.Fatal(err)
	}
	if payload["op"] != "replace" || payload["revision"] != float64(2) {
		t.Fatalf("unexpected event payload: %+v", payload)
	}
	if strings.Contains(payloadText, "Updated") || strings.Contains(payloadText, "New body") {
		t.Fatalf("event payload must not contain markdown: %s", payloadText)
	}
	if _, ok := payload["section_id"]; ok {
		t.Fatalf("replace event must not include section_id: %+v", payload)
	}
}

func TestPlanSectionOperationsAndPositions(t *testing.T) {
	ctx := context.Background()
	store, repository := newTestRepository(t)
	planItem, err := repository.CreatePlan(ctx, "MVP", "", "actor")
	if err != nil {
		t.Fatal(err)
	}

	first, err := repository.AddPlanSection(ctx, planItem.ID, 0, planapp.NewSection{Heading: "One", Level: 1, BodyMarkdown: "B1"}, "actor")
	if err != nil {
		t.Fatal(err)
	}
	if first.Revision != 1 || !strings.HasPrefix(first.SectionID, "sec_") {
		t.Fatalf("unexpected first add receipt: %+v", first)
	}
	third, err := repository.AddPlanSection(ctx, planItem.ID, 1, planapp.NewSection{Heading: "Three", Level: 2, BodyMarkdown: "B3"}, "actor")
	if err != nil {
		t.Fatal(err)
	}
	second, err := repository.AddPlanSection(ctx, planItem.ID, 2, planapp.NewSection{Heading: "Two", Level: 2, BodyMarkdown: "B2", AfterSectionID: first.SectionID}, "actor")
	if err != nil {
		t.Fatal(err)
	}
	if second.Revision != 3 {
		t.Fatalf("unexpected third add receipt: %+v", second)
	}
	document, err := repository.GetPlanDocument(ctx, planItem.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(document.Sections) != 3 {
		t.Fatalf("expected three sections: %+v", document.Sections)
	}
	wantOrder := []struct {
		id       string
		position int
		heading  string
	}{
		{first.SectionID, 0, "One"},
		{second.SectionID, 1, "Two"},
		{third.SectionID, 2, "Three"},
	}
	for index, want := range wantOrder {
		got := document.Sections[index]
		if got.ID != want.id || got.Position != want.position || got.Heading != want.heading {
			t.Fatalf("unexpected section %d: got %+v want %+v", index, got, want)
		}
	}

	stale, err := repository.AddPlanSection(ctx, planItem.ID, 2, planapp.NewSection{Heading: "Stale", Level: 1}, "actor")
	if !errors.Is(err, planapp.ErrConflict) {
		t.Fatalf("expected revision conflict, got %+v %v", stale, err)
	}
	var conflict *RevisionConflictError
	if !errors.As(err, &conflict) || conflict.CurrentRevision != 3 {
		t.Fatalf("expected typed conflict with current revision 3, got %#v", err)
	}
	if _, err := repository.AddPlanSection(ctx, planItem.ID, 3, planapp.NewSection{Heading: "Bad", Level: 7}, "actor"); !errors.Is(err, planapp.ErrValidation) || !errors.Is(err, domainplan.ErrInvalidSectionLevel) {
		t.Fatalf("expected validation error for invalid level, got %v", err)
	}
	if _, err := repository.AddPlanSection(ctx, planItem.ID, 3, planapp.NewSection{Heading: "Missing after", Level: 1, AfterSectionID: "sec_missing"}, "actor"); !errors.Is(err, planapp.ErrNotFound) {
		t.Fatalf("expected missing after section not found, got %v", err)
	}

	newHeading := "Two updated"
	updated, err := repository.UpdatePlanSection(ctx, planItem.ID, second.SectionID, 3, planapp.SectionPatch{
		Heading:      &newHeading,
		BodyMarkdown: stringPtr("B2 changed"),
	}, "actor")
	if err != nil {
		t.Fatal(err)
	}
	if updated.Revision != 4 || updated.SectionID != second.SectionID {
		t.Fatalf("unexpected update receipt: %+v", updated)
	}
	document, err = repository.GetPlanDocument(ctx, planItem.ID)
	if err != nil {
		t.Fatal(err)
	}
	if document.Sections[1].ID != second.SectionID || document.Sections[1].Heading != newHeading ||
		document.Sections[1].BodyMarkdown != "B2 changed" || document.Sections[1].Position != 1 {
		t.Fatalf("unexpected updated section: %+v", document.Sections[1])
	}
	if document.Sections[0].ID != first.SectionID || document.Sections[2].ID != third.SectionID {
		t.Fatalf("section IDs must stay stable: %+v", document.Sections)
	}

	appended, err := repository.UpdatePlanSection(ctx, planItem.ID, first.SectionID, 4, planapp.SectionPatch{
		AppendMarkdown: stringPtr("extra"),
	}, "actor")
	if err != nil {
		t.Fatal(err)
	}
	if appended.Revision != 5 || appended.SectionID != first.SectionID {
		t.Fatalf("unexpected append receipt: %+v", appended)
	}
	document, err = repository.GetPlanDocument(ctx, planItem.ID)
	if err != nil {
		t.Fatal(err)
	}
	if document.Sections[0].BodyMarkdown != "B1\nextra" {
		t.Fatalf("unexpected appended body: %q", document.Sections[0].BodyMarkdown)
	}
	var opSummary []string
	rows, err := store.db.QueryContext(ctx, "SELECT payload FROM events WHERE plan_id = ? AND type = 'plan.document_updated' ORDER BY created_at, id", planItem.ID)
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var raw string
		if err := rows.Scan(&raw); err != nil {
			t.Fatal(err)
		}
		var payload struct {
			Op        string `json:"op"`
			SectionID string `json:"section_id"`
		}
		if err := json.Unmarshal([]byte(raw), &payload); err != nil {
			t.Fatal(err)
		}
		opSummary = append(opSummary, payload.Op+":"+payload.SectionID)
	}
	rows.Close()
	wantOps := []string{
		"add:" + first.SectionID,
		"add:" + third.SectionID,
		"add:" + second.SectionID,
		"set:" + second.SectionID,
		"append:" + first.SectionID,
	}
	if strings.Join(opSummary, ",") != strings.Join(wantOps, ",") {
		t.Fatalf("unexpected event ops: got %v want %v", opSummary, wantOps)
	}

	if _, err := repository.UpdatePlanSection(ctx, planItem.ID, second.SectionID, 5, planapp.SectionPatch{}, "actor"); !errors.Is(err, planapp.ErrValidation) {
		t.Fatalf("expected empty patch validation, got %v", err)
	}
	if _, err := repository.UpdatePlanSection(ctx, planItem.ID, second.SectionID, 5, planapp.SectionPatch{
		BodyMarkdown: stringPtr("a"), AppendMarkdown: stringPtr("b"),
	}, "actor"); !errors.Is(err, planapp.ErrValidation) {
		t.Fatalf("expected mutually exclusive patch validation, got %v", err)
	}
	badLevel := 9
	if _, err := repository.UpdatePlanSection(ctx, planItem.ID, second.SectionID, 5, planapp.SectionPatch{Level: &badLevel}, "actor"); !errors.Is(err, planapp.ErrValidation) {
		t.Fatalf("expected invalid level validation, got %v", err)
	}
	preambleWithHeading := 0
	if _, err := repository.UpdatePlanSection(ctx, planItem.ID, second.SectionID, 5, planapp.SectionPatch{Level: &preambleWithHeading}, "actor"); !errors.Is(err, planapp.ErrValidation) || !errors.Is(err, domainplan.ErrInvalidHeading) {
		t.Fatalf("expected invalid heading validation, got %v", err)
	}
	if _, err := repository.UpdatePlanSection(ctx, planItem.ID, "missing", 5, planapp.SectionPatch{Heading: &newHeading}, "actor"); !errors.Is(err, planapp.ErrNotFound) {
		t.Fatalf("expected missing section not found, got %v", err)
	}
	if _, err := repository.UpdatePlanSection(ctx, planItem.ID, second.SectionID, 4, planapp.SectionPatch{Heading: &newHeading}, "actor"); !errors.Is(err, planapp.ErrConflict) {
		t.Fatalf("expected revision conflict, got %v", err)
	}
	if got := documentEventCount(t, store, planItem.ID); got != 5 {
		t.Fatalf("stale/failed updates must not add events, got %d", got)
	}

	removed, err := repository.RemovePlanSection(ctx, planItem.ID, second.SectionID, 5, "actor")
	if err != nil {
		t.Fatal(err)
	}
	if removed.Revision != 6 || removed.SectionID != second.SectionID {
		t.Fatalf("unexpected remove receipt: %+v", removed)
	}
	document, err = repository.GetPlanDocument(ctx, planItem.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(document.Sections) != 2 {
		t.Fatalf("expected two sections after removal: %+v", document.Sections)
	}
	if document.Sections[0].ID != first.SectionID || document.Sections[0].Position != 0 ||
		document.Sections[1].ID != third.SectionID || document.Sections[1].Position != 1 {
		t.Fatalf("expected reindexed stable IDs: %+v", document.Sections)
	}
	if _, err := repository.RemovePlanSection(ctx, planItem.ID, second.SectionID, 6, "actor"); !errors.Is(err, planapp.ErrNotFound) {
		t.Fatalf("expected removed section not found, got %v", err)
	}
	staleRemove, err := repository.RemovePlanSection(ctx, planItem.ID, first.SectionID, 5, "actor")
	if !errors.Is(err, planapp.ErrConflict) {
		t.Fatalf("expected remove revision conflict, got %+v %v", staleRemove, err)
	}
	if got := documentEventCount(t, store, planItem.ID); got != 6 {
		t.Fatalf("expected six document events, got %d", got)
	}
}

func TestDocumentWritesRequirePlanningStateAndRollbackOnEventFailure(t *testing.T) {
	ctx := context.Background()
	t.Run("state gates", func(t *testing.T) {
		store, repository := newTestRepository(t)
		planItem, err := repository.CreatePlan(ctx, "MVP", "", "actor")
		if err != nil {
			t.Fatal(err)
		}
		first, err := repository.ReplacePlanDocument(ctx, planItem.ID, 0, parseDocumentSections(t, "# A\n"), "actor")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := repository.SubmitPlanDocument(ctx, planItem.ID, first.Revision, "actor"); err != nil {
			t.Fatal(err)
		}
		if _, err := repository.ReplacePlanDocument(ctx, planItem.ID, first.Revision, parseDocumentSections(t, "# B\n"), "actor"); !errors.Is(err, planapp.ErrConflict) {
			t.Fatalf("expected in_review mutation conflict, got %v", err)
		}
		if _, err := repository.ApprovePlanDocument(ctx, planItem.ID, first.Revision, "human"); err != nil {
			t.Fatal(err)
		}
		if _, err := repository.ReplacePlanDocument(ctx, planItem.ID, first.Revision, parseDocumentSections(t, "# C\n"), "actor"); !errors.Is(err, planapp.ErrConflict) {
			t.Fatalf("expected approved mutation conflict, got %v", err)
		}
		var status string
		if err := store.db.QueryRowContext(ctx, "SELECT status FROM plans WHERE id = ?", planItem.ID).Scan(&status); err != nil {
			t.Fatal(err)
		}
		if status != string(domainplan.Active) {
			t.Fatalf("expected active plan after approval, got %q", status)
		}
	})

	t.Run("replace rollback", func(t *testing.T) {
		store, repository := newTestRepository(t)
		planItem, err := repository.CreatePlan(ctx, "MVP", "", "actor")
		if err != nil {
			t.Fatal(err)
		}
		execSQL(t, store, "DROP TABLE events")
		if _, err := repository.ReplacePlanDocument(ctx, planItem.ID, 0, parseDocumentSections(t, "# A\n"), "actor"); err == nil {
			t.Fatal("expected event failure")
		}
		var docs, sections int
		if err := store.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM plan_documents").Scan(&docs); err != nil {
			t.Fatal(err)
		}
		if err := store.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM plan_sections").Scan(&sections); err != nil {
			t.Fatal(err)
		}
		if docs != 0 || sections != 0 {
			t.Fatalf("replace must roll back document and sections: docs=%d sections=%d", docs, sections)
		}
	})

	t.Run("section mutations rollback", func(t *testing.T) {
		store, repository := newTestRepository(t)
		planItem, err := repository.CreatePlan(ctx, "MVP", "", "actor")
		if err != nil {
			t.Fatal(err)
		}
		first, err := repository.ReplacePlanDocument(ctx, planItem.ID, 0, parseDocumentSections(t, "# A\n\nBody\n"), "actor")
		if err != nil {
			t.Fatal(err)
		}
		document, err := repository.GetPlanDocument(ctx, planItem.ID)
		if err != nil {
			t.Fatal(err)
		}
		sectionID := document.Sections[0].ID
		execSQL(t, store, "DROP TABLE events")
		if _, err := repository.AddPlanSection(ctx, planItem.ID, first.Revision, planapp.NewSection{Heading: "B", Level: 1}, "actor"); err == nil {
			t.Fatal("expected add event failure")
		}
		if _, err := repository.UpdatePlanSection(ctx, planItem.ID, sectionID, first.Revision, planapp.SectionPatch{Heading: stringPtr("Changed")}, "actor"); err == nil {
			t.Fatal("expected update event failure")
		}
		if _, err := repository.RemovePlanSection(ctx, planItem.ID, sectionID, first.Revision, "actor"); err == nil {
			t.Fatal("expected remove event failure")
		}
		document, err = repository.GetPlanDocument(ctx, planItem.ID)
		if err != nil {
			t.Fatal(err)
		}
		if document.Revision != 1 || len(document.Sections) != 1 || document.Sections[0].Heading != "A" {
			t.Fatalf("failed section mutations must roll back: %+v", document)
		}
	})
}

func TestAddSectionEnforcesDocumentLimits(t *testing.T) {
	ctx := context.Background()
	_, repository := newTestRepository(t)
	planItem, err := repository.CreatePlan(ctx, "MVP", "", "actor")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repository.AddPlanSection(ctx, planItem.ID, 0, planapp.NewSection{Heading: "After missing", Level: 1, AfterSectionID: "sec_missing"}, "actor"); !errors.Is(err, planapp.ErrNotFound) {
		t.Fatalf("expected missing after section not found, got %v", err)
	}
	for index := 0; index < domainplan.MaxSections; index++ {
		revision := index
		if _, err := repository.AddPlanSection(ctx, planItem.ID, revision, planapp.NewSection{Heading: "H", Level: 1}, "actor"); err != nil {
			t.Fatalf("add section %d: %v", index, err)
		}
	}
	if _, err := repository.AddPlanSection(ctx, planItem.ID, domainplan.MaxSections, planapp.NewSection{Heading: "Extra", Level: 1}, "actor"); !errors.Is(err, planapp.ErrValidation) || !errors.Is(err, domainplan.ErrTooManySections) {
		t.Fatalf("expected too many sections validation, got %v", err)
	}
	if _, err := repository.AddPlanSection(ctx, planItem.ID, domainplan.MaxSections, planapp.NewSection{Heading: "Big", Level: 1, BodyMarkdown: strings.Repeat("a", domainplan.MaxSectionBytes)}, "actor"); !errors.Is(err, planapp.ErrValidation) || !errors.Is(err, domainplan.ErrSectionTooLarge) {
		t.Fatalf("expected section too large validation, got %v", err)
	}
}

func TestSubmitPlanDocument(t *testing.T) {
	ctx := context.Background()
	t.Run("validation conflicts", func(t *testing.T) {
		store, repository := newTestRepository(t)
		missingPlan, err := repository.CreatePlan(ctx, "MVP", "", "actor")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := repository.SubmitPlanDocument(ctx, "missing", 0, "actor"); !errors.Is(err, planapp.ErrNotFound) {
			t.Fatalf("expected missing plan not found, got %v", err)
		}
		if _, err := repository.SubmitPlanDocument(ctx, missingPlan.ID, 0, "actor"); !errors.Is(err, planapp.ErrConflict) {
			t.Fatalf("expected empty document conflict, got %v", err)
		}
		conflictErr := error(nil)
		if _, err := repository.SubmitPlanDocument(ctx, missingPlan.ID, 1, "actor"); !errors.Is(err, planapp.ErrConflict) {
			t.Fatalf("expected revision conflict, got %v", err)
		} else {
			conflictErr = err
		}
		var conflict *RevisionConflictError
		if !errors.As(conflictErr, &conflict) || conflict.CurrentRevision != 0 {
			t.Fatalf("expected typed conflict current revision 0, got %#v", conflictErr)
		}

		receipt, err := repository.ReplacePlanDocument(ctx, missingPlan.ID, 0, parseDocumentSections(t, "# Title\n\nBody\n"), "agent")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := repository.SubmitPlanDocument(ctx, missingPlan.ID, 0, "agent"); !errors.Is(err, planapp.ErrConflict) {
			t.Fatalf("expected revision conflict before submit, got %v", err)
		}
		if _, err := repository.SubmitPlanDocument(ctx, missingPlan.ID, receipt.Revision, "agent"); err != nil {
			t.Fatal(err)
		}
		if _, err := repository.SubmitPlanDocument(ctx, missingPlan.ID, receipt.Revision, "agent"); !errors.Is(err, planapp.ErrConflict) {
			t.Fatalf("expected already in review conflict, got %v", err)
		}
		var submittedAt sql.NullString
		if err := store.db.QueryRowContext(ctx, "SELECT CAST(submitted_at AS TEXT) FROM plan_documents WHERE plan_id = ?", missingPlan.ID).Scan(&submittedAt); err != nil {
			t.Fatal(err)
		}
		if !submittedAt.Valid || submittedAt.String == "" {
			t.Fatal("expected submitted_at to be set")
		}
		document, err := repository.GetPlanDocument(ctx, missingPlan.ID)
		if err != nil {
			t.Fatal(err)
		}
		if document.ReviewState != domainplan.ReviewInReview || document.SubmittedRevision == nil || *document.SubmittedRevision != 1 {
			t.Fatalf("unexpected in-review document: %+v", document)
		}
		var eventPayload, eventTask string
		var eventCount int
		if err := store.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM events WHERE plan_id = ? AND type = 'plan.submitted'", missingPlan.ID).Scan(&eventCount); err != nil {
			t.Fatal(err)
		}
		if eventCount != 1 {
			t.Fatalf("expected one submit event, got %d", eventCount)
		}
		if err := store.db.QueryRowContext(ctx, "SELECT payload, COALESCE(task_id, '') FROM events WHERE plan_id = ? AND type = 'plan.submitted' ORDER BY created_at DESC, id DESC LIMIT 1", missingPlan.ID).Scan(&eventPayload, &eventTask); err != nil {
			t.Fatal(err)
		}
		if eventTask != "" || strings.Contains(eventPayload, "Title") || strings.Contains(eventPayload, "Body") {
			t.Fatalf("unexpected submit event payload=%q task=%q", eventPayload, eventTask)
		}
	})

	t.Run("open feedback blocks submit", func(t *testing.T) {
		_, repository := newTestRepository(t)
		planItem, err := repository.CreatePlan(ctx, "MVP", "", "actor")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := repository.ReplacePlanDocument(ctx, planItem.ID, 0, parseDocumentSections(t, "# Title\n\nBody\n"), "agent"); err != nil {
			t.Fatal(err)
		}
		if _, err := repository.CreateFeedbackBatch(ctx, planItem.ID, []planapp.FeedbackDraft{{Comment: "fix it"}}, "human"); err != nil {
			t.Fatal(err)
		}
		if _, err := repository.SubmitPlanDocument(ctx, planItem.ID, 1, "agent"); !errors.Is(err, planapp.ErrConflict) {
			t.Fatalf("expected open feedback conflict, got %v", err)
		}
	})

	t.Run("event failure rolls back submission", func(t *testing.T) {
		store, repository := newTestRepository(t)
		planItem, err := repository.CreatePlan(ctx, "MVP", "", "actor")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := repository.ReplacePlanDocument(ctx, planItem.ID, 0, parseDocumentSections(t, "# Title\n\nBody\n"), "agent"); err != nil {
			t.Fatal(err)
		}
		execSQL(t, store, "DROP TABLE events")
		if _, err := repository.SubmitPlanDocument(ctx, planItem.ID, 1, "agent"); err == nil {
			t.Fatal("expected submit event failure")
		}
		var submittedRevision *int
		if err := store.db.QueryRowContext(ctx, "SELECT submitted_revision FROM plan_documents WHERE plan_id = ?", planItem.ID).Scan(&submittedRevision); err != nil {
			t.Fatal(err)
		}
		if submittedRevision != nil {
			t.Fatalf("submission must roll back, got %v", *submittedRevision)
		}
	})
}

func TestApprovePlanDocument(t *testing.T) {
	ctx := context.Background()
	t.Run("conflicts", func(t *testing.T) {
		store, repository := newTestRepository(t)
		planItem, err := repository.CreatePlan(ctx, "MVP", "", "actor")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := repository.ApprovePlanDocument(ctx, "missing", 1, "human"); !errors.Is(err, planapp.ErrNotFound) {
			t.Fatalf("expected missing plan not found, got %v", err)
		}
		if _, err := repository.ApprovePlanDocument(ctx, planItem.ID, 1, "human"); !errors.Is(err, planapp.ErrConflict) {
			t.Fatalf("expected missing document conflict, got %v", err)
		}
		if _, err := repository.ReplacePlanDocument(ctx, planItem.ID, 0, parseDocumentSections(t, "# Title\n\nBody\n"), "agent"); err != nil {
			t.Fatal(err)
		}
		if _, err := repository.ApprovePlanDocument(ctx, planItem.ID, 1, "human"); !errors.Is(err, planapp.ErrConflict) {
			t.Fatalf("expected non-submitted conflict, got %v", err)
		}
		if _, err := repository.SubmitPlanDocument(ctx, planItem.ID, 1, "agent"); err != nil {
			t.Fatal(err)
		}
		if _, err := repository.ApprovePlanDocument(ctx, planItem.ID, 2, "human"); !errors.Is(err, planapp.ErrConflict) {
			t.Fatalf("expected divergent revision conflict, got %v", err)
		} else {
			var conflict *RevisionConflictError
			if !errors.As(err, &conflict) || conflict.CurrentRevision != 1 {
				t.Fatalf("expected typed conflict current revision 1, got %#v", err)
			}
		}
		if _, err := store.db.ExecContext(ctx, `
			INSERT INTO plan_feedback (id, plan_id, batch_id, revision, comment, status, created_at)
			VALUES ('fb_direct', ?, 'batch_direct', 1, 'open', 'open', CURRENT_TIMESTAMP)`, planItem.ID); err != nil {
			t.Fatal(err)
		}
		if _, err := repository.ApprovePlanDocument(ctx, planItem.ID, 1, "human"); !errors.Is(err, planapp.ErrConflict) {
			t.Fatalf("expected open feedback conflict, got %v", err)
		}
		var status string
		if err := store.db.QueryRowContext(ctx, "SELECT status FROM plans WHERE id = ?", planItem.ID).Scan(&status); err != nil {
			t.Fatal(err)
		}
		if status != string(domainplan.Draft) {
			t.Fatalf("failed approval must keep draft status, got %q", status)
		}
	})

	t.Run("success and frozen document", func(t *testing.T) {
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
		receipt, err := repository.ApprovePlanDocument(ctx, planItem.ID, 1, "human")
		if err != nil {
			t.Fatal(err)
		}
		if receipt.Revision != 1 {
			t.Fatalf("unexpected approve receipt: %+v", receipt)
		}
		document, err := repository.GetPlanDocument(ctx, planItem.ID)
		if err != nil {
			t.Fatal(err)
		}
		if document.ReviewState != domainplan.ReviewApproved || document.ApprovedRevision == nil || *document.ApprovedRevision != 1 {
			t.Fatalf("unexpected approved document: %+v", document)
		}
		var status string
		if err := store.db.QueryRowContext(ctx, "SELECT status FROM plans WHERE id = ?", planItem.ID).Scan(&status); err != nil {
			t.Fatal(err)
		}
		if status != string(domainplan.Active) {
			t.Fatalf("expected active plan, got %q", status)
		}
		var approvedAtString, submittedAtString string
		if err := store.db.QueryRowContext(ctx, "SELECT COALESCE(CAST(approved_at AS TEXT), ''), COALESCE(CAST(submitted_at AS TEXT), '') FROM plan_documents WHERE plan_id = ?", planItem.ID).Scan(&approvedAtString, &submittedAtString); err != nil {
			t.Fatal(err)
		}
		if approvedAtString == "" || submittedAtString == "" {
			t.Fatalf("expected approval and submission timestamps, got %q %q", approvedAtString, submittedAtString)
		}
		var approvedEvents int
		if err := store.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM events WHERE plan_id = ? AND type = 'plan.approved'", planItem.ID).Scan(&approvedEvents); err != nil {
			t.Fatal(err)
		}
		if approvedEvents != 1 {
			t.Fatalf("expected one approval event, got %d", approvedEvents)
		}
		var payloadText, taskID string
		if err := store.db.QueryRowContext(ctx, "SELECT payload, COALESCE(task_id, '') FROM events WHERE plan_id = ? AND type = 'plan.approved'", planItem.ID).Scan(&payloadText, &taskID); err != nil {
			t.Fatal(err)
		}
		var payload map[string]any
		if err := json.Unmarshal([]byte(payloadText), &payload); err != nil {
			t.Fatal(err)
		}
		if payload["revision"] != float64(1) || taskID != "" || strings.Contains(payloadText, "Body") {
			t.Fatalf("unexpected approval event payload=%s task=%q", payloadText, taskID)
		}
		if _, err := repository.ApprovePlanDocument(ctx, planItem.ID, 1, "human"); !errors.Is(err, planapp.ErrConflict) {
			t.Fatalf("expected non-draft approval conflict, got %v", err)
		}
		if _, err := repository.SubmitPlanDocument(ctx, planItem.ID, 1, "agent"); !errors.Is(err, planapp.ErrConflict) {
			t.Fatalf("expected frozen document submit conflict, got %v", err)
		}
	})

	t.Run("event failure rolls back approval and activation", func(t *testing.T) {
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
		if _, err := repository.ApprovePlanDocument(ctx, planItem.ID, 1, "human"); err == nil {
			t.Fatal("expected approval event failure")
		}
		var status string
		if err := store.db.QueryRowContext(ctx, "SELECT status FROM plans WHERE id = ?", planItem.ID).Scan(&status); err != nil {
			t.Fatal(err)
		}
		if status != string(domainplan.Draft) {
			t.Fatalf("plan activation must roll back, got %q", status)
		}
		var approvedRevision *int
		if err := store.db.QueryRowContext(ctx, "SELECT approved_revision FROM plan_documents WHERE plan_id = ?", planItem.ID).Scan(&approvedRevision); err != nil {
			t.Fatal(err)
		}
		if approvedRevision != nil {
			t.Fatalf("approval must roll back, got %v", *approvedRevision)
		}
	})
}

func TestCreateTaskRequiresApprovedDocument(t *testing.T) {
	ctx := context.Background()
	store, repository := newTestRepository(t)

	draftPlan, err := repository.CreatePlan(ctx, "Draft", "", "actor")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repository.CreateTask(ctx, draftPlan.ID, "Task", "", 0, "actor"); !errors.Is(err, planapp.ErrConflict) {
		t.Fatalf("expected draft plan conflict, got %v", err)
	}
	if _, err := repository.ReplacePlanDocument(ctx, draftPlan.ID, 0, parseDocumentSections(t, "# Title\n\nBody\n"), "agent"); err != nil {
		t.Fatal(err)
	}
	if _, err := repository.CreateTask(ctx, draftPlan.ID, "Task", "", 0, "actor"); !errors.Is(err, planapp.ErrConflict) {
		t.Fatalf("expected draft plan with document conflict, got %v", err)
	}

	activeNoDoc, err := repository.CreatePlan(ctx, "Active no doc", "", "actor")
	if err != nil {
		t.Fatal(err)
	}
	execSQL(t, store, "UPDATE plans SET status = 'active' WHERE id = ?", activeNoDoc.ID)
	if _, err := repository.CreateTask(ctx, activeNoDoc.ID, "Task", "", 0, "actor"); !errors.Is(err, planapp.ErrConflict) {
		t.Fatalf("expected active plan without document conflict, got %v", err)
	}

	activeUnapproved, err := repository.CreatePlan(ctx, "Active unapproved", "", "actor")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repository.ReplacePlanDocument(ctx, activeUnapproved.ID, 0, parseDocumentSections(t, "# Title\n\nBody\n"), "agent"); err != nil {
		t.Fatal(err)
	}
	execSQL(t, store, "UPDATE plans SET status = 'active' WHERE id = ?", activeUnapproved.ID)
	if _, err := repository.CreateTask(ctx, activeUnapproved.ID, "Task", "", 0, "actor"); !errors.Is(err, planapp.ErrConflict) {
		t.Fatalf("expected active plan with unapproved document conflict, got %v", err)
	}

	approvedPlan, err := repository.CreatePlan(ctx, "Approved", "", "actor")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repository.ReplacePlanDocument(ctx, approvedPlan.ID, 0, parseDocumentSections(t, "# Title\n\nBody\n"), "agent"); err != nil {
		t.Fatal(err)
	}
	if _, err := repository.SubmitPlanDocument(ctx, approvedPlan.ID, 1, "agent"); err != nil {
		t.Fatal(err)
	}
	if _, err := repository.ApprovePlanDocument(ctx, approvedPlan.ID, 1, "human"); err != nil {
		t.Fatal(err)
	}
	if _, err := repository.CreateTask(ctx, approvedPlan.ID, "Task", "", 0, "actor"); err != nil {
		t.Fatalf("expected task creation after approval, got %v", err)
	}

	divergentPlan, err := repository.CreatePlan(ctx, "Divergent", "", "actor")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repository.ReplacePlanDocument(ctx, divergentPlan.ID, 0, parseDocumentSections(t, "# Title\n\nBody\n"), "agent"); err != nil {
		t.Fatal(err)
	}
	if _, err := repository.SubmitPlanDocument(ctx, divergentPlan.ID, 1, "agent"); err != nil {
		t.Fatal(err)
	}
	if _, err := repository.ApprovePlanDocument(ctx, divergentPlan.ID, 1, "human"); err != nil {
		t.Fatal(err)
	}
	execSQL(t, store, "UPDATE plan_documents SET approved_revision = 0 WHERE plan_id = ?", divergentPlan.ID)
	if _, err := repository.CreateTask(ctx, divergentPlan.ID, "Task", "", 0, "actor"); !errors.Is(err, planapp.ErrConflict) {
		t.Fatalf("expected divergent approved revision conflict, got %v", err)
	}
}
