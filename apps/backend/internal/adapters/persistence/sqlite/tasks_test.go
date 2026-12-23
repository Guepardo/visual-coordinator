package sqlite

import (
	"context"
	"errors"
	"testing"

	planapp "github.com/visual-coordinator/backend/internal/application/plan"
	domainplan "github.com/visual-coordinator/backend/internal/domain/plan"
	domaintask "github.com/visual-coordinator/backend/internal/domain/task"
)

func TestTaskLifecycleDependenciesEventsAndPlanCompletion(t *testing.T) {
	ctx := context.Background()
	store, repository := newTestRepository(t)

	workPlan, err := repository.CreatePlan(ctx, "MVP", "model", "actor")
	if err != nil {
		t.Fatal(err)
	}
	if err = repository.TransitionPlan(ctx, workPlan.ID, domainplan.Active, "actor"); err != nil {
		t.Fatal(err)
	}
	first, err := repository.CreateTask(ctx, workPlan.ID, "First", "", 0, "actor")
	if err != nil {
		t.Fatal(err)
	}
	second, err := repository.CreateTask(ctx, workPlan.ID, "Second", "", 1, "actor")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = repository.AddDependency(ctx, second.ID, first.ID, "actor"); err != nil {
		t.Fatal(err)
	}

	if err = repository.TransitionTask(ctx, second.ID, "", domaintask.Ready, "actor"); !errors.Is(err, planapp.ErrConflict) {
		t.Fatalf("expected incomplete dependency conflict, got %v", err)
	}
	if err = repository.TransitionTask(ctx, first.ID, "", domaintask.Ready, "actor"); err != nil {
		t.Fatal(err)
	}
	if err = repository.AssignTask(ctx, first.ID, "worker", "actor"); err != nil {
		t.Fatal(err)
	}
	if err = repository.TransitionTask(ctx, first.ID, "worker", domaintask.Running, "actor"); err != nil {
		t.Fatal(err)
	}
	if err = repository.TransitionTask(ctx, first.ID, "worker", domaintask.Completed, "actor"); err != nil {
		t.Fatal(err)
	}
	if err = repository.TransitionTask(ctx, second.ID, "", domaintask.Ready, "actor"); err != nil {
		t.Fatal(err)
	}
	if err = repository.AssignTask(ctx, second.ID, "worker", "actor"); err != nil {
		t.Fatal(err)
	}
	if err = repository.TransitionTask(ctx, second.ID, "other-worker", domaintask.Running, "actor"); !errors.Is(err, planapp.ErrForbidden) {
		t.Fatalf("expected assignment enforcement, got %v", err)
	}
	if err = repository.TransitionTask(ctx, second.ID, "worker", domaintask.Running, "actor"); err != nil {
		t.Fatal(err)
	}
	if err = repository.TransitionTask(ctx, second.ID, "worker", domaintask.Completed, "actor"); err != nil {
		t.Fatal(err)
	}

	var status string
	if err = store.db.QueryRowContext(ctx, "SELECT status FROM plans WHERE id = ?", workPlan.ID).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != string(domainplan.Completed) {
		t.Fatalf("expected completed plan, got %q", status)
	}
	var events int
	if err = store.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM task_events WHERE task_id = ?", first.ID).Scan(&events); err != nil {
		t.Fatal(err)
	}
	if events != 5 {
		t.Fatalf("expected create, ready, assign, started and completed events, got %d", events)
	}
	detail, err := repository.GetTask(ctx, second.ID)
	if err != nil {
		t.Fatal(err)
	}
	if detail.Task.CompletedAt == nil || detail.Task.Status != domaintask.Completed {
		t.Fatalf("expected completed task with timestamp: %+v", detail.Task)
	}
}

func TestTaskTransitionRulesAndEventTypes(t *testing.T) {
	ctx := context.Background()
	store, repository := newTestRepository(t)
	planItem, err := repository.CreatePlan(ctx, "MVP", "", "actor")
	if err != nil {
		t.Fatal(err)
	}
	item, err := repository.CreateTask(ctx, planItem.ID, "Task", "", 0, "actor")
	if err != nil {
		t.Fatal(err)
	}

	if err := repository.TransitionTask(ctx, "missing", "", domaintask.Ready, "actor"); !errors.Is(err, planapp.ErrNotFound) {
		t.Fatalf("expected not found, got %v", err)
	}
	if err := repository.TransitionTask(ctx, item.ID, "", "bogus", "actor"); !errors.Is(err, planapp.ErrConflict) {
		t.Fatalf("expected invalid status conflict, got %v", err)
	}
	if err := repository.TransitionTask(ctx, item.ID, "worker", domaintask.Ready, "actor"); !errors.Is(err, planapp.ErrForbidden) {
		t.Fatalf("expected unassigned worker to be forbidden, got %v", err)
	}
	if err := repository.AssignTask(ctx, item.ID, "worker", "actor"); err != nil {
		t.Fatal(err)
	}
	if err := repository.TransitionTask(ctx, item.ID, "other-worker", domaintask.Ready, "actor"); !errors.Is(err, planapp.ErrForbidden) {
		t.Fatalf("expected wrong worker forbidden, got %v", err)
	}
	if err := repository.TransitionTask(ctx, item.ID, "worker", domaintask.Ready, "actor"); err != nil {
		t.Fatal(err)
	}
	if err := repository.TransitionTask(ctx, item.ID, "worker", domaintask.Running, "actor"); err != nil {
		t.Fatal(err)
	}
	if err := repository.TransitionTask(ctx, item.ID, "worker", domaintask.NeedsAttention, "actor"); err != nil {
		t.Fatal(err)
	}
	if err := repository.TransitionTask(ctx, item.ID, "worker", domaintask.Pending, "actor"); err != nil {
		t.Fatal(err)
	}
	if err := repository.TransitionTask(ctx, item.ID, "worker", domaintask.Ready, "actor"); err != nil {
		t.Fatal(err)
	}
	if err := repository.TransitionTask(ctx, item.ID, "worker", domaintask.Running, "actor"); err != nil {
		t.Fatal(err)
	}
	if err := repository.TransitionTask(ctx, item.ID, "worker", domaintask.Completed, "actor"); err != nil {
		t.Fatal(err)
	}
	if err := repository.TransitionTask(ctx, item.ID, "worker", domaintask.Pending, "actor"); !errors.Is(err, planapp.ErrConflict) {
		t.Fatalf("expected completed task transition conflict, got %v", err)
	}

	detail, err := repository.GetTask(ctx, item.ID)
	if err != nil {
		t.Fatal(err)
	}
	gotTypes := make([]string, 0, len(detail.Events))
	for _, event := range detail.Events {
		gotTypes = append(gotTypes, event.Type)
	}
	wantTypes := []string{
		"task.created",
		"task.assigned",
		"task.status_changed",
		"task.started",
		"task.needs_attention",
		"task.retried",
		"task.status_changed",
		"task.started",
		"task.completed",
	}
	if len(gotTypes) != len(wantTypes) {
		t.Fatalf("unexpected event types: got %v want %v", gotTypes, wantTypes)
	}
	for i := range wantTypes {
		if gotTypes[i] != wantTypes[i] {
			t.Fatalf("unexpected event types: got %v want %v", gotTypes, wantTypes)
		}
	}
	var failedTransitions int
	if err := store.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM task_events WHERE task_id = ? AND payload LIKE '%bogus%'", item.ID).Scan(&failedTransitions); err != nil {
		t.Fatal(err)
	}
	if failedTransitions != 0 {
		t.Fatalf("failed transition must not record events, got %d", failedTransitions)
	}
}

func TestTaskCreationAssignmentAndResultErrors(t *testing.T) {
	ctx := context.Background()
	store, repository := newTestRepository(t)

	if _, err := repository.CreateTask(ctx, "missing-plan", "Task", "", 0, "actor"); !errors.Is(err, planapp.ErrNotFound) {
		t.Fatalf("expected missing plan not found, got %v", err)
	}
	if err := repository.AssignTask(ctx, "missing-task", "worker", "actor"); !errors.Is(err, planapp.ErrNotFound) {
		t.Fatalf("expected missing task not found, got %v", err)
	}
	if err := repository.SetTaskResult(ctx, "missing-task", "done", "worker", "actor"); !errors.Is(err, planapp.ErrNotFound) {
		t.Fatalf("expected missing task not found, got %v", err)
	}

	planItem, err := repository.CreatePlan(ctx, "MVP", "", "actor")
	if err != nil {
		t.Fatal(err)
	}
	item, err := repository.CreateTask(ctx, planItem.ID, "Task", "", 0, "actor")
	if err != nil {
		t.Fatal(err)
	}
	if err := repository.AssignTask(ctx, item.ID, "worker", "actor"); err != nil {
		t.Fatal(err)
	}
	if err := repository.SetTaskResult(ctx, item.ID, "done", "other-worker", "actor"); !errors.Is(err, planapp.ErrForbidden) {
		t.Fatalf("expected forbidden result update, got %v", err)
	}
	if err := repository.SetTaskResult(ctx, item.ID, "done", "worker", "actor"); err != nil {
		t.Fatal(err)
	}
	detail, err := repository.GetTask(ctx, item.ID)
	if err != nil {
		t.Fatal(err)
	}
	if detail.Task.Result != "done" {
		t.Fatalf("expected stored result, got %q", detail.Task.Result)
	}
	var events int
	if err := store.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM events WHERE plan_id = ? AND type = 'task.result_updated'", planItem.ID).Scan(&events); err != nil {
		t.Fatal(err)
	}
	if events != 1 {
		t.Fatalf("expected one result event, got %d", events)
	}
}

func TestCompletingAllTasksOnlyCompletesActivePlan(t *testing.T) {
	ctx := context.Background()
	_, repository := newTestRepository(t)
	planItem, err := repository.CreatePlan(ctx, "MVP", "", "actor")
	if err != nil {
		t.Fatal(err)
	}
	item, err := repository.CreateTask(ctx, planItem.ID, "Task", "", 0, "actor")
	if err != nil {
		t.Fatal(err)
	}
	if err := repository.AssignTask(ctx, item.ID, "worker", "actor"); err != nil {
		t.Fatal(err)
	}
	for _, status := range []domaintask.Status{domaintask.Ready, domaintask.Running, domaintask.Completed} {
		if err := repository.TransitionTask(ctx, item.ID, "worker", status, "actor"); err != nil {
			t.Fatal(err)
		}
	}
	aggregate, err := repository.GetPlan(ctx, planItem.ID)
	if err != nil {
		t.Fatal(err)
	}
	if aggregate.Plan.Status != domainplan.Draft {
		t.Fatalf("draft plan must not be auto-completed, got %s", aggregate.Plan.Status)
	}
}
