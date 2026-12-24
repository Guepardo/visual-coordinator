package sqlite

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	planapp "github.com/visual-coordinator/backend/internal/application/plan"
	domainplan "github.com/visual-coordinator/backend/internal/domain/plan"
)

func newTestRepository(t *testing.T) (*Store, *Repository) {
	t.Helper()
	store, err := Open(context.Background(), ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	return store, NewRepository(store)
}

func createApprovedPlan(t *testing.T, repository *Repository, title, description, actor string) planapp.Plan {
	t.Helper()
	ctx := context.Background()
	created, err := repository.CreatePlan(ctx, title, description, actor)
	if err != nil {
		t.Fatal(err)
	}
	sections, err := domainplan.ParseMarkdown("# Plan\n\nBody\n")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repository.ReplacePlanDocument(ctx, created.ID, 0, sections, actor); err != nil {
		t.Fatal(err)
	}
	if _, err := repository.SubmitPlanDocument(ctx, created.ID, 1, actor); err != nil {
		t.Fatal(err)
	}
	if _, err := repository.ApprovePlanDocument(ctx, created.ID, 1, "human"); err != nil {
		t.Fatal(err)
	}
	return created
}

func TestOpenAppliesMigrationsIdempotently(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "backend.db")
	store, err := Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	repository := NewRepository(store)
	created, err := repository.CreatePlan(ctx, "MVP", "persist", "orchestrator")
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}

	store, err = Open(ctx, path)
	if err != nil {
		t.Fatalf("expected reopen to reuse applied migrations: %v", err)
	}
	defer store.Close()
	var versions int
	if err := store.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM schema_migrations").Scan(&versions); err != nil {
		t.Fatal(err)
	}
	if versions != len(migrationList) {
		t.Fatalf("expected %d migrations, got %d", len(migrationList), versions)
	}
	if err := store.migrate(ctx); err != nil {
		t.Fatalf("migrate should be idempotent: %v", err)
	}
	plans, err := NewRepository(store).ListPlans(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(plans) != 1 || plans[0].ID != created.ID {
		t.Fatalf("expected persisted plan, got %+v", plans)
	}
}

func TestOpenRejectsInvalidDatabasePath(t *testing.T) {
	if store, err := Open(context.Background(), t.TempDir()); err == nil {
		_ = store.Close()
		t.Fatal("expected opening a directory as database to fail")
	}
}

func TestParseStoredTime(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	values := []string{
		now.Format(time.RFC3339Nano),
		now.Format("2006-01-02 15:04:05.999999999 -0700 MST"),
		now.Format("2006-01-02 15:04:05 -0700 MST"),
	}
	for _, value := range values {
		parsed, err := parseStoredTime(value)
		if err != nil {
			t.Fatalf("parse %q: %v", value, err)
		}
		if parsed.IsZero() {
			t.Fatalf("expected non-zero time for %q", value)
		}
	}
	if _, err := parseStoredTime("not-a-time"); err == nil {
		t.Fatal("expected unsupported timestamp error")
	}
}

func TestRepositoryListResponsesUseEmptySlicesWhenThereAreNoRows(t *testing.T) {
	ctx := context.Background()
	_, repository := newTestRepository(t)

	plans, err := repository.ListPlans(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if plans == nil {
		t.Fatal("expected an initialized empty plans slice")
	}
	runningTasks, err := repository.ListRunningTasks(ctx, 3)
	if err != nil {
		t.Fatal(err)
	}
	if runningTasks == nil {
		t.Fatal("expected an initialized empty running tasks slice")
	}
}

func TestGetPlanReturnsEmptyCollectionsAndNotFound(t *testing.T) {
	ctx := context.Background()
	_, repository := newTestRepository(t)

	if _, err := repository.GetPlan(ctx, "missing"); !errors.Is(err, planapp.ErrNotFound) {
		t.Fatalf("expected not found, got %v", err)
	}
	created, err := repository.CreatePlan(ctx, "MVP", "", "actor")
	if err != nil {
		t.Fatal(err)
	}
	aggregate, err := repository.GetPlan(ctx, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if aggregate.Tasks == nil || aggregate.Dependencies == nil || aggregate.Events == nil {
		t.Fatalf("expected initialized slices: %+v", aggregate)
	}
	if aggregate.Plan.ID != created.ID {
		t.Fatalf("unexpected plan: %+v", aggregate.Plan)
	}
}

func TestCreatePlanAndTransitionPlanRecordEvents(t *testing.T) {
	ctx := context.Background()
	store, repository := newTestRepository(t)
	created, err := repository.CreatePlan(ctx, "MVP", "desc", "orchestrator")
	if err != nil {
		t.Fatal(err)
	}
	if created.Status != domainplan.Draft || created.Title != "MVP" || created.Description != "desc" {
		t.Fatalf("unexpected plan: %+v", created)
	}
	if err := repository.TransitionPlan(ctx, created.ID, domainplan.Active, "orchestrator"); !errors.Is(err, planapp.ErrConflict) {
		t.Fatalf("expected activation gate conflict, got %v", err)
	}
	sections, err := domainplan.ParseMarkdown("# Plan\n\nBody\n")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repository.ReplacePlanDocument(ctx, created.ID, 0, sections, "actor"); err != nil {
		t.Fatal(err)
	}
	if _, err := repository.SubmitPlanDocument(ctx, created.ID, 1, "actor"); err != nil {
		t.Fatal(err)
	}
	if _, err := repository.ApprovePlanDocument(ctx, created.ID, 1, "human"); err != nil {
		t.Fatal(err)
	}
	if err := repository.TransitionPlan(ctx, created.ID, domainplan.Completed, "orchestrator"); err != nil {
		t.Fatal(err)
	}
	aggregate, err := repository.GetPlan(ctx, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if aggregate.Plan.Status != domainplan.Completed {
		t.Fatalf("unexpected status: %s", aggregate.Plan.Status)
	}
	eventTypes := make([]string, 0, len(aggregate.Events))
	for _, event := range aggregate.Events {
		eventTypes = append(eventTypes, event.Type)
		if event.Payload == nil {
			t.Fatalf("expected decoded payload for %s", event.Type)
		}
	}
	wantTypes := []string{"plan.created", "plan.document_updated", "plan.submitted", "plan.approved", "plan.status_changed"}
	if len(eventTypes) != len(wantTypes) {
		t.Fatalf("unexpected events: got %v want %v", eventTypes, wantTypes)
	}
	for i := range wantTypes {
		if eventTypes[i] != wantTypes[i] {
			t.Fatalf("unexpected events: got %v want %v", eventTypes, wantTypes)
		}
	}
	if aggregate.Events[4].Payload["actor"] != "orchestrator" {
		t.Fatalf("unexpected payload: %+v", aggregate.Events[4].Payload)
	}

	if err := repository.TransitionPlan(ctx, created.ID, domainplan.Draft, "actor"); !errors.Is(err, planapp.ErrConflict) {
		t.Fatalf("expected conflict on invalid transition, got %v", err)
	}
	if err := repository.TransitionPlan(ctx, "missing", domainplan.Active, "actor"); !errors.Is(err, planapp.ErrNotFound) {
		t.Fatalf("expected not found, got %v", err)
	}
	var status string
	if err := store.db.QueryRowContext(ctx, "SELECT status FROM plans WHERE id = ?", created.ID).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != string(domainplan.Completed) {
		t.Fatalf("invalid transition should not change status, got %q", status)
	}
	var events int
	if err := store.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM events WHERE plan_id = ?", created.ID).Scan(&events); err != nil {
		t.Fatal(err)
	}
	if events != len(wantTypes) {
		t.Fatalf("invalid transition should not create event, got %d events", events)
	}
}

func TestListPlansAndRunningTasks(t *testing.T) {
	ctx := context.Background()
	_, repository := newTestRepository(t)
	planItem := createApprovedPlan(t, repository, "MVP", "graph", "actor")
	first, err := repository.CreateTask(ctx, planItem.ID, "First", "spec", 0, "actor")
	if err != nil {
		t.Fatal(err)
	}
	second, err := repository.CreateTask(ctx, planItem.ID, "Second", "", 1, "actor")
	if err != nil {
		t.Fatal(err)
	}
	if err := repository.AssignTask(ctx, first.ID, "worker", "actor"); err != nil {
		t.Fatal(err)
	}
	if err := repository.TransitionTask(ctx, first.ID, "worker", "ready", "actor"); err != nil {
		t.Fatal(err)
	}
	if err := repository.TransitionTask(ctx, first.ID, "worker", "running", "actor"); err != nil {
		t.Fatal(err)
	}
	if err := repository.AssignTask(ctx, second.ID, "worker", "actor"); err != nil {
		t.Fatal(err)
	}
	if err := repository.TransitionTask(ctx, second.ID, "worker", "ready", "actor"); err != nil {
		t.Fatal(err)
	}
	if err := repository.TransitionTask(ctx, second.ID, "worker", "running", "actor"); err != nil {
		t.Fatal(err)
	}

	plans, err := repository.ListPlans(ctx)
	if err != nil || len(plans) != 1 || plans[0].ID != planItem.ID {
		t.Fatalf("unexpected plans: %+v, %v", plans, err)
	}
	running, err := repository.ListRunningTasks(ctx, 3)
	if err != nil {
		t.Fatal(err)
	}
	if len(running) != 2 || running[0].StartedAt == nil || running[0].PlanTitle != "MVP" {
		t.Fatalf("unexpected running tasks: %+v", running)
	}
	limited, err := repository.ListRunningTasks(ctx, 1)
	if err != nil || len(limited) != 1 {
		t.Fatalf("expected limit to apply, got %+v, %v", limited, err)
	}
	defaulted, err := repository.ListRunningTasks(ctx, 0)
	if err != nil || len(defaulted) != 2 {
		t.Fatalf("expected non-positive limit to default, got %+v, %v", defaulted, err)
	}
}

func TestGetTaskReturnsDetailAndNotFound(t *testing.T) {
	ctx := context.Background()
	_, repository := newTestRepository(t)
	workPlan := createApprovedPlan(t, repository, "MVP", "demo", "orchestrator")
	otherPlan, err := repository.CreatePlan(ctx, "Other", "", "orchestrator")
	if err != nil {
		t.Fatal(err)
	}
	item, err := repository.CreateTask(ctx, workPlan.ID, "Build API", "ship it", 0, "orchestrator")
	if err != nil {
		t.Fatal(err)
	}
	detail, err := repository.GetTask(ctx, item.ID)
	if err != nil {
		t.Fatal(err)
	}
	if detail.Task.ID != item.ID || detail.Task.Spec != "ship it" || detail.Plan.ID != workPlan.ID {
		t.Fatalf("unexpected detail: %+v", detail)
	}
	if detail.Dependencies == nil || detail.Dependents == nil || detail.Logs == nil || detail.Events == nil {
		t.Fatalf("expected initialized slices: %+v", detail)
	}
	detail, err = repository.GetTaskDetail(ctx, workPlan.ID, item.ID)
	if err != nil || detail.Task.ID != item.ID {
		t.Fatalf("unexpected task detail: %+v, %v", detail, err)
	}
	if _, err := repository.GetTask(ctx, "missing"); !errors.Is(err, planapp.ErrNotFound) {
		t.Fatalf("expected not found, got %v", err)
	}
	if _, err := repository.GetTaskDetail(ctx, otherPlan.ID, item.ID); !errors.Is(err, planapp.ErrNotFound) {
		t.Fatalf("expected plan/task mismatch to be not found, got %v", err)
	}
}

func TestGetTaskDetailIncludesRelationshipsLogsAndEvents(t *testing.T) {
	ctx := context.Background()
	_, repository := newTestRepository(t)
	planItem := createApprovedPlan(t, repository, "MVP", "", "actor")
	first, err := repository.CreateTask(ctx, planItem.ID, "First", "", 0, "actor")
	if err != nil {
		t.Fatal(err)
	}
	second, err := repository.CreateTask(ctx, planItem.ID, "Second", "", 1, "actor")
	if err != nil {
		t.Fatal(err)
	}
	third, err := repository.CreateTask(ctx, planItem.ID, "Third", "", 2, "actor")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repository.AddDependency(ctx, second.ID, first.ID, "actor"); err != nil {
		t.Fatal(err)
	}
	if _, err := repository.AddDependency(ctx, third.ID, second.ID, "actor"); err != nil {
		t.Fatal(err)
	}
	if err := repository.AssignTask(ctx, second.ID, "worker", "actor"); err != nil {
		t.Fatal(err)
	}
	if err := repository.AddTaskLog(ctx, second.ID, "info", "working", "worker", map[string]any{"step": 1}); err != nil {
		t.Fatal(err)
	}
	detail, err := repository.GetTask(ctx, second.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(detail.Dependencies) != 1 || detail.Dependencies[0].ID != first.ID {
		t.Fatalf("unexpected dependencies: %+v", detail.Dependencies)
	}
	if len(detail.Dependents) != 1 || detail.Dependents[0].ID != third.ID {
		t.Fatalf("unexpected dependents: %+v", detail.Dependents)
	}
	if len(detail.Logs) != 1 || detail.Logs[0].Message != "working" || detail.Logs[0].Metadata["step"] != float64(1) {
		t.Fatalf("unexpected logs: %+v", detail.Logs)
	}
	if len(detail.Events) != 2 {
		t.Fatalf("expected created and assigned task events, got %+v", detail.Events)
	}
}
