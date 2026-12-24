package planapp

import (
	"context"
	"errors"
	"strings"
	"testing"

	domainplan "github.com/visual-coordinator/backend/internal/domain/plan"
)

type broadcastCall struct {
	planID   string
	revision int
}

type fakeBroadcaster struct {
	calls []broadcastCall
}

func (f *fakeBroadcaster) Publish(planID string, revision int) {
	f.calls = append(f.calls, broadcastCall{planID: planID, revision: revision})
}

func stringPtr(value string) *string { return &value }

func intPtr(value int) *int { return &value }

func editableDocument(revision int, sections ...DocumentSection) PlanDocument {
	return PlanDocument{
		PlanID:      "plan-1",
		Revision:    revision,
		ReviewState: domainplan.ReviewPlanning,
		Sections:    sections,
	}
}

func TestGetDocument(t *testing.T) {
	ctx := context.Background()

	t.Run("requires plan id", func(t *testing.T) {
		repo := &fakeRepository{}
		service := NewService(repo, nil)
		if _, err := service.GetDocument(ctx, ""); !errors.Is(err, ErrValidation) {
			t.Fatalf("expected validation error, got %v", err)
		}
		if len(repo.calls) != 0 {
			t.Fatalf("validation must not call repository: %v", repo.calls)
		}
	})

	t.Run("propagates not found", func(t *testing.T) {
		repo := &fakeRepository{methodErrors: map[string]error{"GetPlanDocument": ErrNotFound}}
		service := NewService(repo, nil)
		if _, err := service.GetDocument(ctx, "missing"); !errors.Is(err, ErrNotFound) {
			t.Fatalf("expected ErrNotFound, got %v", err)
		}
	})

	t.Run("normalizes missing document", func(t *testing.T) {
		repo := &fakeRepository{planDocument: PlanDocument{PlanID: "plan-1"}}
		service := NewService(repo, nil)
		document, err := service.GetDocument(ctx, "plan-1")
		if err != nil {
			t.Fatalf("GetDocument: %v", err)
		}
		if document.Revision != 0 || document.ReviewState != domainplan.ReviewPlanning {
			t.Fatalf("unexpected state: %+v", document)
		}
		if document.Sections == nil || len(document.Sections) != 0 || document.Markdown != "" {
			t.Fatalf("expected empty sections and markdown: %+v", document)
		}
		if document.SubmittedRevision != nil || document.ApprovedRevision != nil {
			t.Fatalf("expected nil revisions: %+v", document)
		}
		if repo.lastPlanID != "plan-1" {
			t.Fatalf("unexpected plan id: %q", repo.lastPlanID)
		}
	})

	t.Run("preserves populated document", func(t *testing.T) {
		submitted := 2
		doc := PlanDocument{
			PlanID:            "plan-1",
			Revision:          2,
			ReviewState:       domainplan.ReviewInReview,
			SubmittedRevision: &submitted,
			UpdatedBy:         "agent-1",
			Markdown:          "# Title\n\nBody\n",
			Sections: []DocumentSection{{
				ID:           "sec_1",
				Position:     0,
				Level:        1,
				Heading:      "Title",
				BodyMarkdown: "Body",
			}},
		}
		repo := &fakeRepository{planDocument: doc}
		service := NewService(repo, nil)
		got, err := service.GetDocument(ctx, "plan-1")
		if err != nil {
			t.Fatalf("GetDocument: %v", err)
		}
		if got.Revision != 2 || got.ReviewState != domainplan.ReviewInReview ||
			got.SubmittedRevision == nil || *got.SubmittedRevision != 2 ||
			got.Markdown != doc.Markdown || len(got.Sections) != 1 ||
			got.Sections[0].ID != "sec_1" {
			t.Fatalf("unexpected document: %+v", got)
		}
	})

	t.Run("normalizes nil sections and invalid review state", func(t *testing.T) {
		repo := &fakeRepository{planDocument: PlanDocument{PlanID: "plan-1", Revision: 1}}
		service := NewService(repo, nil)
		got, err := service.GetDocument(ctx, "plan-1")
		if err != nil {
			t.Fatalf("GetDocument: %v", err)
		}
		if got.Sections == nil || got.ReviewState != domainplan.ReviewPlanning {
			t.Fatalf("unexpected normalized document: %+v", got)
		}
	})
}

func TestReplaceDocument(t *testing.T) {
	ctx := context.Background()

	t.Run("success parses markdown and broadcasts", func(t *testing.T) {
		repo := &fakeRepository{receipt: DocumentReceipt{Revision: 1}}
		broadcaster := &fakeBroadcaster{}
		service := NewService(repo, broadcaster)
		receipt, err := service.ReplaceDocument(ctx, "plan-1", 0, "# Title\n\nBody\n", "agent-1")
		if err != nil {
			t.Fatalf("ReplaceDocument: %v", err)
		}
		if receipt.Revision != 1 {
			t.Fatalf("unexpected receipt: %+v", receipt)
		}
		if repo.lastPlanID != "plan-1" || repo.lastExpectedRevision != 0 || repo.lastActor != "agent-1" {
			t.Fatalf("unexpected args: %+v", repo)
		}
		if len(repo.lastSections) != 1 || repo.lastSections[0].Level != 1 ||
			repo.lastSections[0].Heading != "Title" || repo.lastSections[0].BodyMarkdown != "Body" {
			t.Fatalf("unexpected parsed sections: %+v", repo.lastSections)
		}
		if len(broadcaster.calls) != 1 || broadcaster.calls[0] != (broadcastCall{planID: "plan-1", revision: 1}) {
			t.Fatalf("unexpected broadcasts: %+v", broadcaster.calls)
		}
		if got := strings.Join(repo.calls, ","); got != "GetPlanDocument,ReplacePlanDocument" {
			t.Fatalf("unexpected calls: %s", got)
		}
	})

	t.Run("falls back to expected revision plus one on zero receipt", func(t *testing.T) {
		repo := &fakeRepository{
			planDocument: editableDocument(2, DocumentSection{ID: "sec_1"}),
			receipt:      DocumentReceipt{},
		}
		broadcaster := &fakeBroadcaster{}
		service := NewService(repo, broadcaster)
		receipt, err := service.ReplaceDocument(ctx, "plan-1", 2, "Body", "actor")
		if err != nil {
			t.Fatalf("ReplaceDocument: %v", err)
		}
		if receipt.Revision != 3 || len(broadcaster.calls) != 1 || broadcaster.calls[0].revision != 3 {
			t.Fatalf("unexpected receipt/broadcast: %+v %+v", receipt, broadcaster.calls)
		}
	})

	t.Run("input validation", func(t *testing.T) {
		cases := []struct {
			name             string
			planID           string
			expectedRevision int
			markdown         string
			wantDomain       error
		}{
			{name: "empty plan id", planID: "", expectedRevision: 0, markdown: "body"},
			{name: "negative revision", planID: "plan-1", expectedRevision: -1, markdown: "body"},
			{name: "invalid utf8", planID: "plan-1", expectedRevision: 0, markdown: string([]byte{0xff}), wantDomain: domainplan.ErrInvalidUTF8},
			{name: "nul byte", planID: "plan-1", expectedRevision: 0, markdown: "a\x00b", wantDomain: domainplan.ErrNullByte},
			{name: "too many sections", planID: "plan-1", expectedRevision: 0, markdown: strings.Repeat("# H\n", domainplan.MaxSections+1), wantDomain: domainplan.ErrTooManySections},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				repo := &fakeRepository{}
				service := NewService(repo, nil)
				_, err := service.ReplaceDocument(ctx, tc.planID, tc.expectedRevision, tc.markdown, "actor")
				if !errors.Is(err, ErrValidation) {
					t.Fatalf("expected validation error, got %v", err)
				}
				if tc.wantDomain != nil && !errors.Is(err, tc.wantDomain) {
					t.Fatalf("expected wrapped domain error %v, got %v", tc.wantDomain, err)
				}
				if len(repo.calls) != 0 {
					t.Fatalf("validation must not call repository: %v", repo.calls)
				}
			})
		}
	})

	t.Run("preflight conflicts", func(t *testing.T) {
		repo := &fakeRepository{
			planDocument: PlanDocument{
				PlanID:      "plan-1",
				Revision:    2,
				ReviewState: domainplan.ReviewInReview,
			},
		}
		broadcaster := &fakeBroadcaster{}
		service := NewService(repo, broadcaster)
		if _, err := service.ReplaceDocument(ctx, "plan-1", 2, "body", "actor"); !errors.Is(err, ErrConflict) {
			t.Fatalf("expected conflict for in_review document, got %v", err)
		}
		if len(broadcaster.calls) != 0 || strings.Contains(strings.Join(repo.calls, ","), "ReplacePlanDocument") {
			t.Fatalf("conflict must not persist or broadcast: %v %+v", repo.calls, broadcaster.calls)
		}

		repo = &fakeRepository{planDocument: editableDocument(3, DocumentSection{ID: "sec_1"})}
		broadcaster = &fakeBroadcaster{}
		service = NewService(repo, broadcaster)
		_, err := service.ReplaceDocument(ctx, "plan-1", 2, "body", "actor")
		if !errors.Is(err, ErrConflict) || !strings.Contains(err.Error(), "current revision is 3") {
			t.Fatalf("expected revision conflict with current revision, got %v", err)
		}
		if len(broadcaster.calls) != 0 {
			t.Fatalf("revision conflict must not broadcast: %+v", broadcaster.calls)
		}
	})

	t.Run("repository errors propagate without broadcast", func(t *testing.T) {
		repo := &fakeRepository{methodErrors: map[string]error{"GetPlanDocument": ErrNotFound}}
		broadcaster := &fakeBroadcaster{}
		service := NewService(repo, broadcaster)
		if _, err := service.ReplaceDocument(ctx, "plan-1", 0, "body", "actor"); !errors.Is(err, ErrNotFound) {
			t.Fatalf("expected not found on document load, got %v", err)
		}
		if len(broadcaster.calls) != 0 || strings.Contains(strings.Join(repo.calls, ","), "ReplacePlanDocument") {
			t.Fatalf("load error must not persist or broadcast: %v %+v", repo.calls, broadcaster.calls)
		}

		repo = &fakeRepository{methodErrors: map[string]error{"ReplacePlanDocument": ErrConflict}}
		broadcaster = &fakeBroadcaster{}
		service = NewService(repo, broadcaster)
		if _, err := service.ReplaceDocument(ctx, "plan-1", 0, "body", "actor"); !errors.Is(err, ErrConflict) {
			t.Fatalf("expected conflict, got %v", err)
		}
		if len(broadcaster.calls) != 0 {
			t.Fatalf("errors must not broadcast: %+v", broadcaster.calls)
		}
	})

	t.Run("accepts nil broadcaster", func(t *testing.T) {
		repo := &fakeRepository{receipt: DocumentReceipt{Revision: 1}}
		service := NewService(repo, nil)
		if _, err := service.ReplaceDocument(ctx, "plan-1", 0, "body", "actor"); err != nil {
			t.Fatalf("ReplaceDocument with nil broadcaster: %v", err)
		}
	})
}

func TestAddSection(t *testing.T) {
	ctx := context.Background()

	t.Run("success validates and forwards input", func(t *testing.T) {
		doc := editableDocument(2, DocumentSection{ID: "sec_1", Position: 0, Level: 1, Heading: "H"})
		repo := &fakeRepository{
			planDocument: doc,
			receipt:      DocumentReceipt{Revision: 3, SectionID: "sec_2"},
		}
		broadcaster := &fakeBroadcaster{}
		service := NewService(repo, broadcaster)
		input := NewSection{Heading: "Nova", Level: 2, BodyMarkdown: "Corpo", AfterSectionID: "sec_1"}
		receipt, err := service.AddSection(ctx, "plan-1", 2, input, "actor")
		if err != nil {
			t.Fatalf("AddSection: %v", err)
		}
		if receipt.Revision != 3 || receipt.SectionID != "sec_2" {
			t.Fatalf("unexpected receipt: %+v", receipt)
		}
		if repo.lastSection != input || repo.lastExpectedRevision != 2 || repo.lastActor != "actor" {
			t.Fatalf("unexpected forwarded args: %+v", repo)
		}
		if len(broadcaster.calls) != 1 || broadcaster.calls[0] != (broadcastCall{planID: "plan-1", revision: 3}) {
			t.Fatalf("unexpected broadcasts: %+v", broadcaster.calls)
		}
	})

	t.Run("allows add without after section on missing document", func(t *testing.T) {
		repo := &fakeRepository{receipt: DocumentReceipt{}}
		broadcaster := &fakeBroadcaster{}
		service := NewService(repo, broadcaster)
		receipt, err := service.AddSection(ctx, "plan-1", 0, NewSection{Heading: "H", Level: 1}, "actor")
		if err != nil {
			t.Fatalf("AddSection: %v", err)
		}
		if receipt.Revision != 1 || len(broadcaster.calls) != 1 || broadcaster.calls[0].revision != 1 {
			t.Fatalf("unexpected fallback receipt/broadcast: %+v %+v", receipt, broadcaster.calls)
		}
	})

	t.Run("validation errors", func(t *testing.T) {
		cases := []struct {
			name   string
			planID string
			rev    int
			input  NewSection
			want   error
		}{
			{name: "empty plan id", planID: "", rev: 0, input: NewSection{Heading: "H", Level: 1}},
			{name: "negative revision", planID: "plan-1", rev: -1, input: NewSection{Heading: "H", Level: 1}},
			{name: "level out of range", planID: "plan-1", rev: 0, input: NewSection{Heading: "H", Level: 7}, want: domainplan.ErrInvalidSectionLevel},
			{name: "preamble heading", planID: "plan-1", rev: 0, input: NewSection{Heading: "H", Level: 0}, want: domainplan.ErrInvalidHeading},
			{name: "heading newline", planID: "plan-1", rev: 0, input: NewSection{Heading: "a\nb", Level: 1}, want: domainplan.ErrInvalidHeading},
			{name: "body too large", planID: "plan-1", rev: 0, input: NewSection{Heading: "H", Level: 1, BodyMarkdown: strings.Repeat("a", domainplan.MaxSectionBytes)}, want: domainplan.ErrSectionTooLarge},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				repo := &fakeRepository{}
				service := NewService(repo, nil)
				_, err := service.AddSection(ctx, tc.planID, tc.rev, tc.input, "actor")
				if !errors.Is(err, ErrValidation) {
					t.Fatalf("expected validation error, got %v", err)
				}
				if tc.want != nil && !errors.Is(err, tc.want) {
					t.Fatalf("expected wrapped %v, got %v", tc.want, err)
				}
				if len(repo.calls) != 0 {
					t.Fatalf("validation must not call repository: %v", repo.calls)
				}
			})
		}
	})

	t.Run("after section must exist", func(t *testing.T) {
		repo := &fakeRepository{planDocument: editableDocument(1, DocumentSection{ID: "sec_1"})}
		broadcaster := &fakeBroadcaster{}
		service := NewService(repo, broadcaster)
		_, err := service.AddSection(ctx, "plan-1", 1, NewSection{
			Heading: "H", Level: 1, AfterSectionID: "missing",
		}, "actor")
		if !errors.Is(err, ErrValidation) {
			t.Fatalf("expected validation error, got %v", err)
		}
		if strings.Contains(strings.Join(repo.calls, ","), "AddPlanSection") || len(broadcaster.calls) != 0 {
			t.Fatalf("invalid after section must not persist: %v %+v", repo.calls, broadcaster.calls)
		}
	})

	t.Run("state gate and repository error", func(t *testing.T) {
		repo := &fakeRepository{planDocument: PlanDocument{Revision: 1, ReviewState: domainplan.ReviewApproved}}
		broadcaster := &fakeBroadcaster{}
		service := NewService(repo, broadcaster)
		if _, err := service.AddSection(ctx, "plan-1", 1, NewSection{Heading: "H", Level: 1}, "actor"); !errors.Is(err, ErrConflict) {
			t.Fatalf("expected conflict, got %v", err)
		}
		if len(broadcaster.calls) != 0 {
			t.Fatalf("gate conflict must not broadcast")
		}

		repo = &fakeRepository{
			planDocument: editableDocument(1, DocumentSection{ID: "sec_1"}),
			methodErrors: map[string]error{"AddPlanSection": ErrNotFound},
		}
		broadcaster = &fakeBroadcaster{}
		service = NewService(repo, broadcaster)
		if _, err := service.AddSection(ctx, "plan-1", 1, NewSection{Heading: "H", Level: 1}, "actor"); !errors.Is(err, ErrNotFound) {
			t.Fatalf("expected not found, got %v", err)
		}
		if len(broadcaster.calls) != 0 {
			t.Fatalf("repository error must not broadcast")
		}
	})
}

func TestUpdateSection(t *testing.T) {
	ctx := context.Background()
	doc := editableDocument(1, DocumentSection{
		ID: "sec_1", Position: 0, Level: 1, Heading: "Antigo", BodyMarkdown: "Corpo",
	})

	t.Run("success with zero receipt fallback", func(t *testing.T) {
		repo := &fakeRepository{planDocument: doc, receipt: DocumentReceipt{}}
		broadcaster := &fakeBroadcaster{}
		service := NewService(repo, broadcaster)
		patch := SectionPatch{BodyMarkdown: stringPtr("Novo corpo")}
		receipt, err := service.UpdateSection(ctx, "plan-1", "sec_1", 1, patch, "actor")
		if err != nil {
			t.Fatalf("UpdateSection: %v", err)
		}
		if receipt.Revision != 2 || receipt.SectionID != "sec_1" {
			t.Fatalf("unexpected fallback receipt: %+v", receipt)
		}
		if repo.lastPatch.BodyMarkdown == nil || *repo.lastPatch.BodyMarkdown != "Novo corpo" ||
			repo.lastSectionID != "sec_1" || repo.lastExpectedRevision != 1 {
			t.Fatalf("unexpected forwarded args: %+v", repo)
		}
		if len(broadcaster.calls) != 1 || broadcaster.calls[0] != (broadcastCall{planID: "plan-1", revision: 2}) {
			t.Fatalf("unexpected broadcasts: %+v", broadcaster.calls)
		}
	})

	t.Run("success append passes patch to repository", func(t *testing.T) {
		repo := &fakeRepository{
			planDocument: doc,
			receipt:      DocumentReceipt{Revision: 2, SectionID: "sec_1"},
		}
		broadcaster := &fakeBroadcaster{}
		service := NewService(repo, broadcaster)
		patch := SectionPatch{AppendMarkdown: stringPtr("Adicionado")}
		receipt, err := service.UpdateSection(ctx, "plan-1", "sec_1", 1, patch, "actor")
		if err != nil {
			t.Fatalf("UpdateSection: %v", err)
		}
		if receipt.Revision != 2 || repo.lastPatch.AppendMarkdown == nil || *repo.lastPatch.AppendMarkdown != "Adicionado" {
			t.Fatalf("unexpected receipt/args: %+v %+v", receipt, repo)
		}
	})

	t.Run("validation errors", func(t *testing.T) {
		cases := []struct {
			name      string
			planID    string
			sectionID string
			rev       int
			patch     SectionPatch
			setup     func(*fakeRepository)
			want      error
		}{
			{name: "empty plan id", planID: "", sectionID: "sec_1", rev: 0, patch: SectionPatch{Heading: stringPtr("H")}},
			{name: "empty section id", planID: "plan-1", sectionID: "", rev: 0, patch: SectionPatch{Heading: stringPtr("H")}},
			{name: "negative revision", planID: "plan-1", sectionID: "sec_1", rev: -1, patch: SectionPatch{Heading: stringPtr("H")}},
			{name: "empty patch", planID: "plan-1", sectionID: "sec_1", rev: 1, patch: SectionPatch{}, setup: func(r *fakeRepository) { r.planDocument = doc }},
			{name: "body and append", planID: "plan-1", sectionID: "sec_1", rev: 1, patch: SectionPatch{BodyMarkdown: stringPtr("a"), AppendMarkdown: stringPtr("b")}, setup: func(r *fakeRepository) { r.planDocument = doc }},
			{name: "invalid level", planID: "plan-1", sectionID: "sec_1", rev: 1, patch: SectionPatch{Level: intPtr(8)}, setup: func(r *fakeRepository) { r.planDocument = doc }, want: domainplan.ErrInvalidSectionLevel},
			{name: "invalid heading for level zero", planID: "plan-1", sectionID: "sec_1", rev: 1, patch: SectionPatch{Level: intPtr(0)}, setup: func(r *fakeRepository) { r.planDocument = doc }, want: domainplan.ErrInvalidHeading},
			{name: "heading newline", planID: "plan-1", sectionID: "sec_1", rev: 1, patch: SectionPatch{Heading: stringPtr("a\nb")}, setup: func(r *fakeRepository) { r.planDocument = doc }, want: domainplan.ErrInvalidHeading},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				repo := &fakeRepository{}
				if tc.setup != nil {
					tc.setup(repo)
				}
				service := NewService(repo, nil)
				_, err := service.UpdateSection(ctx, tc.planID, tc.sectionID, tc.rev, tc.patch, "actor")
				if !errors.Is(err, ErrValidation) {
					t.Fatalf("expected validation error, got %v", err)
				}
				if tc.want != nil && !errors.Is(err, tc.want) {
					t.Fatalf("expected wrapped %v, got %v", tc.want, err)
				}
				if strings.Contains(strings.Join(repo.calls, ","), "UpdatePlanSection") {
					t.Fatalf("validation must not update: %v", repo.calls)
				}
			})
		}
	})

	t.Run("missing section returns not found", func(t *testing.T) {
		repo := &fakeRepository{planDocument: doc}
		broadcaster := &fakeBroadcaster{}
		service := NewService(repo, broadcaster)
		_, err := service.UpdateSection(ctx, "plan-1", "missing", 1, SectionPatch{Heading: stringPtr("H")}, "actor")
		if !errors.Is(err, ErrNotFound) {
			t.Fatalf("expected not found, got %v", err)
		}
		if strings.Contains(strings.Join(repo.calls, ","), "UpdatePlanSection") || len(broadcaster.calls) != 0 {
			t.Fatalf("missing section must not persist/broadcast: %v %+v", repo.calls, broadcaster.calls)
		}
	})

	t.Run("state gate and repository error", func(t *testing.T) {
		repo := &fakeRepository{planDocument: PlanDocument{
			Revision: 1, ReviewState: domainplan.ReviewInReview,
			Sections: []DocumentSection{{ID: "sec_1", Level: 1}},
		}}
		broadcaster := &fakeBroadcaster{}
		service := NewService(repo, broadcaster)
		if _, err := service.UpdateSection(ctx, "plan-1", "sec_1", 1, SectionPatch{Heading: stringPtr("H")}, "actor"); !errors.Is(err, ErrConflict) {
			t.Fatalf("expected conflict, got %v", err)
		}
		if len(broadcaster.calls) != 0 {
			t.Fatalf("gate conflict must not broadcast")
		}

		repo = &fakeRepository{
			planDocument: doc,
			methodErrors: map[string]error{"UpdatePlanSection": ErrConflict},
		}
		broadcaster = &fakeBroadcaster{}
		service = NewService(repo, broadcaster)
		if _, err := service.UpdateSection(ctx, "plan-1", "sec_1", 1, SectionPatch{Heading: stringPtr("H")}, "actor"); !errors.Is(err, ErrConflict) {
			t.Fatalf("expected conflict, got %v", err)
		}
		if len(broadcaster.calls) != 0 {
			t.Fatalf("repository error must not broadcast")
		}
	})
}

func TestRemoveSection(t *testing.T) {
	ctx := context.Background()
	doc := editableDocument(2, DocumentSection{ID: "sec_1", Level: 1, Heading: "H"})

	t.Run("success", func(t *testing.T) {
		repo := &fakeRepository{planDocument: doc, receipt: DocumentReceipt{Revision: 3, SectionID: "sec_1"}}
		broadcaster := &fakeBroadcaster{}
		service := NewService(repo, broadcaster)
		receipt, err := service.RemoveSection(ctx, "plan-1", "sec_1", 2, "actor")
		if err != nil {
			t.Fatalf("RemoveSection: %v", err)
		}
		if receipt.Revision != 3 || receipt.SectionID != "sec_1" {
			t.Fatalf("unexpected receipt: %+v", receipt)
		}
		if repo.lastPlanID != "plan-1" || repo.lastSectionID != "sec_1" || repo.lastExpectedRevision != 2 || repo.lastActor != "actor" {
			t.Fatalf("unexpected args: %+v", repo)
		}
		if len(broadcaster.calls) != 1 || broadcaster.calls[0] != (broadcastCall{planID: "plan-1", revision: 3}) {
			t.Fatalf("unexpected broadcasts: %+v", broadcaster.calls)
		}
	})

	t.Run("falls back on zero receipt", func(t *testing.T) {
		repo := &fakeRepository{planDocument: doc, receipt: DocumentReceipt{}}
		broadcaster := &fakeBroadcaster{}
		service := NewService(repo, broadcaster)
		receipt, err := service.RemoveSection(ctx, "plan-1", "sec_1", 2, "actor")
		if err != nil {
			t.Fatalf("RemoveSection: %v", err)
		}
		if receipt.Revision != 3 || receipt.SectionID != "sec_1" || len(broadcaster.calls) != 1 || broadcaster.calls[0].revision != 3 {
			t.Fatalf("unexpected fallback: %+v %+v", receipt, broadcaster.calls)
		}
	})

	t.Run("validation and missing section", func(t *testing.T) {
		repo := &fakeRepository{planDocument: doc}
		service := NewService(repo, nil)
		if _, err := service.RemoveSection(ctx, "", "sec_1", 2, "actor"); !errors.Is(err, ErrValidation) {
			t.Fatalf("expected validation error, got %v", err)
		}
		if _, err := service.RemoveSection(ctx, "plan-1", "", 2, "actor"); !errors.Is(err, ErrValidation) {
			t.Fatalf("expected validation error, got %v", err)
		}
		if _, err := service.RemoveSection(ctx, "plan-1", "sec_1", -1, "actor"); !errors.Is(err, ErrValidation) {
			t.Fatalf("expected validation error, got %v", err)
		}
		if _, err := service.RemoveSection(ctx, "plan-1", "missing", 2, "actor"); !errors.Is(err, ErrNotFound) {
			t.Fatalf("expected not found, got %v", err)
		}
		if strings.Contains(strings.Join(repo.calls, ","), "RemovePlanSection") {
			t.Fatalf("failed validation must not remove: %v", repo.calls)
		}
	})

	t.Run("state gate and repository error", func(t *testing.T) {
		repo := &fakeRepository{planDocument: PlanDocument{
			Revision: 2, ReviewState: domainplan.ReviewApproved,
			Sections: []DocumentSection{{ID: "sec_1"}},
		}}
		broadcaster := &fakeBroadcaster{}
		service := NewService(repo, broadcaster)
		if _, err := service.RemoveSection(ctx, "plan-1", "sec_1", 2, "actor"); !errors.Is(err, ErrConflict) {
			t.Fatalf("expected conflict, got %v", err)
		}
		repo = &fakeRepository{
			planDocument: doc,
			methodErrors: map[string]error{"RemovePlanSection": ErrConflict},
		}
		broadcaster = &fakeBroadcaster{}
		service = NewService(repo, broadcaster)
		if _, err := service.RemoveSection(ctx, "plan-1", "sec_1", 2, "actor"); !errors.Is(err, ErrConflict) {
			t.Fatalf("expected conflict, got %v", err)
		}
		if len(broadcaster.calls) != 0 {
			t.Fatalf("errors must not broadcast")
		}
	})
}

func TestSubmitPlan(t *testing.T) {
	ctx := context.Background()
	document := editableDocument(2, DocumentSection{ID: "sec_1", Level: 1, Heading: "T", BodyMarkdown: "B"})

	t.Run("success", func(t *testing.T) {
		repo := &fakeRepository{planDocument: document, receipt: DocumentReceipt{Revision: 2}}
		broadcaster := &fakeBroadcaster{}
		service := NewService(repo, broadcaster)
		receipt, err := service.SubmitPlan(ctx, "plan-1", 2, "agent-1")
		if err != nil {
			t.Fatalf("SubmitPlan: %v", err)
		}
		if receipt.Revision != 2 {
			t.Fatalf("unexpected receipt: %+v", receipt)
		}
		if got := strings.Join(repo.calls, ","); got != "GetPlanDocument,ListPlanFeedback,SubmitPlanDocument" {
			t.Fatalf("unexpected calls: %s", got)
		}
		if !repo.lastOpenOnly || repo.lastExpectedRevision != 2 || repo.lastActor != "agent-1" {
			t.Fatalf("unexpected args: %+v", repo)
		}
		if len(broadcaster.calls) != 1 || broadcaster.calls[0] != (broadcastCall{planID: "plan-1", revision: 2}) {
			t.Fatalf("unexpected broadcasts: %+v", broadcaster.calls)
		}
	})

	t.Run("falls back to document revision on zero receipt", func(t *testing.T) {
		repo := &fakeRepository{planDocument: document, receipt: DocumentReceipt{}}
		broadcaster := &fakeBroadcaster{}
		service := NewService(repo, broadcaster)
		receipt, err := service.SubmitPlan(ctx, "plan-1", 2, "actor")
		if err != nil {
			t.Fatalf("SubmitPlan: %v", err)
		}
		if receipt.Revision != 2 || len(broadcaster.calls) != 1 || broadcaster.calls[0].revision != 2 {
			t.Fatalf("unexpected fallback: %+v %+v", receipt, broadcaster.calls)
		}
	})

	t.Run("validation errors", func(t *testing.T) {
		repo := &fakeRepository{}
		service := NewService(repo, nil)
		if _, err := service.SubmitPlan(ctx, "", 1, "actor"); !errors.Is(err, ErrValidation) {
			t.Fatalf("expected validation error, got %v", err)
		}
		if _, err := service.SubmitPlan(ctx, "plan-1", -1, "actor"); !errors.Is(err, ErrValidation) {
			t.Fatalf("expected validation error, got %v", err)
		}
		if len(repo.calls) != 0 {
			t.Fatalf("validation must not call repository: %v", repo.calls)
		}
	})

	t.Run("empty document conflict", func(t *testing.T) {
		cases := []PlanDocument{
			{PlanID: "plan-1", Revision: 0, ReviewState: domainplan.ReviewPlanning},
			editableDocument(1, DocumentSection{ID: "sec_1", Level: 1, Heading: " ", BodyMarkdown: "\n\t"}),
		}
		for _, doc := range cases {
			repo := &fakeRepository{planDocument: doc}
			broadcaster := &fakeBroadcaster{}
			service := NewService(repo, broadcaster)
			rev := doc.Revision
			if _, err := service.SubmitPlan(ctx, "plan-1", rev, "actor"); !errors.Is(err, ErrConflict) {
				t.Fatalf("expected conflict for empty document, got %v", err)
			}
			if len(broadcaster.calls) != 0 || strings.Contains(strings.Join(repo.calls, ","), "SubmitPlanDocument") {
				t.Fatalf("empty document must not submit: %v %+v", repo.calls, broadcaster.calls)
			}
		}
	})

	t.Run("review state and approved conflicts", func(t *testing.T) {
		repo := &fakeRepository{planDocument: PlanDocument{
			Revision: 1, ReviewState: domainplan.ReviewInReview,
			Sections: []DocumentSection{{ID: "sec_1", Heading: "T"}},
		}}
		service := NewService(repo, nil)
		if _, err := service.SubmitPlan(ctx, "plan-1", 1, "actor"); !errors.Is(err, ErrConflict) {
			t.Fatalf("expected conflict for in_review, got %v", err)
		}
		if strings.Contains(strings.Join(repo.calls, ","), "ListPlanFeedback") {
			t.Fatalf("in_review must fail before listing feedback: %v", repo.calls)
		}

		approvedDoc := editableDocument(1, DocumentSection{ID: "sec_1", Heading: "T"})
		approvedDoc.ApprovedRevision = intPtr(1)
		repo = &fakeRepository{planDocument: approvedDoc}
		service = NewService(repo, nil)
		if _, err := service.SubmitPlan(ctx, "plan-1", 1, "actor"); !errors.Is(err, ErrConflict) {
			t.Fatalf("expected conflict for approved document, got %v", err)
		}
	})

	t.Run("open feedback conflict", func(t *testing.T) {
		repo := &fakeRepository{
			planDocument:  document,
			feedbackItems: []FeedbackView{{ID: "fb_1", Status: domainplan.FeedbackOpen}},
		}
		broadcaster := &fakeBroadcaster{}
		service := NewService(repo, broadcaster)
		if _, err := service.SubmitPlan(ctx, "plan-1", 2, "actor"); !errors.Is(err, ErrConflict) {
			t.Fatalf("expected conflict for open feedback, got %v", err)
		}
		if strings.Contains(strings.Join(repo.calls, ","), "SubmitPlanDocument") || len(broadcaster.calls) != 0 {
			t.Fatalf("open feedback must not submit: %v %+v", repo.calls, broadcaster.calls)
		}
	})

	t.Run("repository errors propagate", func(t *testing.T) {
		repo := &fakeRepository{
			planDocument: document,
			methodErrors: map[string]error{"ListPlanFeedback": ErrNotFound},
		}
		broadcaster := &fakeBroadcaster{}
		service := NewService(repo, broadcaster)
		if _, err := service.SubmitPlan(ctx, "plan-1", 2, "actor"); !errors.Is(err, ErrNotFound) {
			t.Fatalf("expected not found, got %v", err)
		}
		if len(broadcaster.calls) != 0 {
			t.Fatalf("error must not broadcast")
		}

		repo = &fakeRepository{
			planDocument: document,
			methodErrors: map[string]error{"SubmitPlanDocument": ErrConflict},
		}
		broadcaster = &fakeBroadcaster{}
		service = NewService(repo, broadcaster)
		if _, err := service.SubmitPlan(ctx, "plan-1", 2, "actor"); !errors.Is(err, ErrConflict) {
			t.Fatalf("expected conflict, got %v", err)
		}
		if len(broadcaster.calls) != 0 {
			t.Fatalf("repository error must not broadcast")
		}
	})
}

func TestApproveDocument(t *testing.T) {
	ctx := context.Background()

	t.Run("success only calls approve and broadcasts", func(t *testing.T) {
		repo := &fakeRepository{receipt: DocumentReceipt{Revision: 2}}
		broadcaster := &fakeBroadcaster{}
		service := NewService(repo, broadcaster)
		receipt, err := service.ApproveDocument(ctx, "plan-1", 2, "human")
		if err != nil {
			t.Fatalf("ApproveDocument: %v", err)
		}
		if receipt.Revision != 2 || repo.lastExpectedRevision != 2 || repo.lastActor != "human" {
			t.Fatalf("unexpected receipt/args: %+v %+v", receipt, repo)
		}
		if got := strings.Join(repo.calls, ","); got != "ApprovePlanDocument" {
			t.Fatalf("approve must not call other repository methods: %s", got)
		}
		if len(broadcaster.calls) != 1 || broadcaster.calls[0] != (broadcastCall{planID: "plan-1", revision: 2}) {
			t.Fatalf("unexpected broadcasts: %+v", broadcaster.calls)
		}
	})

	t.Run("falls back to explicit revision on zero receipt", func(t *testing.T) {
		repo := &fakeRepository{receipt: DocumentReceipt{}}
		broadcaster := &fakeBroadcaster{}
		service := NewService(repo, broadcaster)
		receipt, err := service.ApproveDocument(ctx, "plan-1", 4, "human")
		if err != nil {
			t.Fatalf("ApproveDocument: %v", err)
		}
		if receipt.Revision != 4 || len(broadcaster.calls) != 1 || broadcaster.calls[0].revision != 4 {
			t.Fatalf("unexpected fallback: %+v %+v", receipt, broadcaster.calls)
		}
	})

	t.Run("validation errors", func(t *testing.T) {
		repo := &fakeRepository{}
		service := NewService(repo, nil)
		if _, err := service.ApproveDocument(ctx, "", 1, "human"); !errors.Is(err, ErrValidation) {
			t.Fatalf("expected validation error, got %v", err)
		}
		if _, err := service.ApproveDocument(ctx, "plan-1", 0, "human"); !errors.Is(err, ErrValidation) {
			t.Fatalf("expected validation error, got %v", err)
		}
		if _, err := service.ApproveDocument(ctx, "plan-1", -1, "human"); !errors.Is(err, ErrValidation) {
			t.Fatalf("expected validation error, got %v", err)
		}
		if len(repo.calls) != 0 {
			t.Fatalf("validation must not call repository: %v", repo.calls)
		}
	})

	t.Run("repository conflict propagates without broadcast", func(t *testing.T) {
		repo := &fakeRepository{methodErrors: map[string]error{"ApprovePlanDocument": ErrConflict}}
		broadcaster := &fakeBroadcaster{}
		service := NewService(repo, broadcaster)
		if _, err := service.ApproveDocument(ctx, "plan-1", 2, "human"); !errors.Is(err, ErrConflict) {
			t.Fatalf("expected conflict, got %v", err)
		}
		if len(broadcaster.calls) != 0 {
			t.Fatalf("conflict must not broadcast")
		}
	})
}

func TestDocumentHelpers(t *testing.T) {
	section := DocumentSection{ID: "sec_1", Level: 1, Heading: "H", BodyMarkdown: "Body"}

	found, ok := findDocumentSection([]DocumentSection{section}, "sec_1")
	if !ok || found != section {
		t.Fatalf("expected to find section: %+v %v", found, ok)
	}
	if _, ok := findDocumentSection([]DocumentSection{section}, "missing"); ok {
		t.Fatal("did not expect to find missing section")
	}

	if !documentHasContent(PlanDocument{Sections: []DocumentSection{{Heading: "H"}}}) {
		t.Fatal("heading-only document should have content")
	}
	if !documentHasContent(PlanDocument{Sections: []DocumentSection{{BodyMarkdown: "B"}}}) {
		t.Fatal("body-only document should have content")
	}
	if documentHasContent(PlanDocument{Sections: []DocumentSection{{Heading: " ", BodyMarkdown: "\n"}}}) {
		t.Fatal("whitespace-only document should be empty")
	}
	if documentHasContent(PlanDocument{}) {
		t.Fatal("document without sections should be empty")
	}

	if got := appendSectionBody("", "added"); got != "added" {
		t.Fatalf("append to empty body: %q", got)
	}
	if got := appendSectionBody("body", ""); got != "body" {
		t.Fatalf("append empty addition: %q", got)
	}
	if got := appendSectionBody("body\n", "added"); got != "body\nadded" {
		t.Fatalf("append after trailing newline: %q", got)
	}
	if got := appendSectionBody("body", "added"); got != "body\nadded" {
		t.Fatalf("append without trailing newline: %q", got)
	}

	existing := DocumentSection{Level: 1, Heading: "H", BodyMarkdown: "Body"}
	if _, err := applySectionPatch(existing, SectionPatch{Level: intPtr(2), Heading: stringPtr("Novo"), AppendMarkdown: stringPtr("Mais")}); err != nil {
		t.Fatalf("valid patch rejected: %v", err)
	}
	if _, err := applySectionPatch(existing, SectionPatch{Level: intPtr(9)}); !errors.Is(err, ErrValidation) || !errors.Is(err, domainplan.ErrInvalidSectionLevel) {
		t.Fatalf("expected wrapped level validation, got %v", err)
	}
}
