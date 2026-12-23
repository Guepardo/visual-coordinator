package sqlite

import (
	"context"
	"errors"
	"testing"

	planapp "github.com/visual-coordinator/backend/internal/application/plan"
)

func TestDependencyValidationRules(t *testing.T) {
	ctx := context.Background()
	store, repository := newTestRepository(t)
	firstPlan, err := repository.CreatePlan(ctx, "one", "", "actor")
	if err != nil {
		t.Fatal(err)
	}
	secondPlan, err := repository.CreatePlan(ctx, "two", "", "actor")
	if err != nil {
		t.Fatal(err)
	}
	a, err := repository.CreateTask(ctx, firstPlan.ID, "a", "", 0, "actor")
	if err != nil {
		t.Fatal(err)
	}
	b, err := repository.CreateTask(ctx, firstPlan.ID, "b", "", 1, "actor")
	if err != nil {
		t.Fatal(err)
	}
	c, err := repository.CreateTask(ctx, secondPlan.ID, "c", "", 0, "actor")
	if err != nil {
		t.Fatal(err)
	}

	if _, err := repository.AddDependency(ctx, "missing", a.ID, "actor"); !errors.Is(err, planapp.ErrNotFound) {
		t.Fatalf("expected missing task not found, got %v", err)
	}
	if _, err := repository.AddDependency(ctx, a.ID, "missing", "actor"); !errors.Is(err, planapp.ErrNotFound) {
		t.Fatalf("expected missing dependency not found, got %v", err)
	}
	if _, err := repository.AddDependency(ctx, a.ID, c.ID, "actor"); !errors.Is(err, planapp.ErrConflict) {
		t.Fatalf("expected cross-plan conflict, got %v", err)
	}
	if _, err := repository.AddDependency(ctx, a.ID, a.ID, "actor"); !errors.Is(err, planapp.ErrConflict) {
		t.Fatalf("expected self-dependency conflict, got %v", err)
	}
	added, err := repository.AddDependency(ctx, a.ID, b.ID, "actor")
	if err != nil {
		t.Fatal(err)
	}
	if added.TaskID != a.ID || added.DependsOnTaskID != b.ID || added.CreatedAt.IsZero() {
		t.Fatalf("unexpected dependency: %+v", added)
	}
	if _, err := repository.AddDependency(ctx, a.ID, b.ID, "actor"); !errors.Is(err, planapp.ErrConflict) {
		t.Fatalf("expected duplicate dependency conflict, got %v", err)
	}
	if _, err := repository.AddDependency(ctx, b.ID, a.ID, "actor"); !errors.Is(err, planapp.ErrConflict) {
		t.Fatalf("expected cycle conflict, got %v", err)
	}

	aggregate, err := repository.GetPlan(ctx, firstPlan.ID)
	if err != nil {
		t.Fatal(err)
	}
	var hasDependencyEvent bool
	for _, event := range aggregate.Events {
		if event.Type == "task.dependency_added" && event.TaskID == a.ID && event.Payload["actor"] == "actor" {
			hasDependencyEvent = true
		}
	}
	if !hasDependencyEvent {
		t.Fatalf("expected dependency event in aggregate: %+v", aggregate.Events)
	}

	if err := repository.RemoveDependency(ctx, a.ID, "missing", "actor"); !errors.Is(err, planapp.ErrNotFound) {
		t.Fatalf("expected remove missing dependency not found, got %v", err)
	}
	if err := repository.RemoveDependency(ctx, a.ID, b.ID, "actor"); err != nil {
		t.Fatal(err)
	}
	if err := repository.RemoveDependency(ctx, a.ID, b.ID, "actor"); !errors.Is(err, planapp.ErrNotFound) {
		t.Fatalf("expected second remove to be not found, got %v", err)
	}
	var removedEvents int
	if err := store.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM events WHERE plan_id = ? AND type = 'task.dependency_removed'", firstPlan.ID).Scan(&removedEvents); err != nil {
		t.Fatal(err)
	}
	if removedEvents != 1 {
		t.Fatalf("expected removal event, got %d", removedEvents)
	}
}
