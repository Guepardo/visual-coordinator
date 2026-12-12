package sqlite

import (
	"context"
	"testing"

	"github.com/visual-coordinator/backend/internal/domain/plan"
	"github.com/visual-coordinator/backend/internal/domain/task"
)

func TestTaskLifecycleDependenciesEventsAndPlanCompletion(t *testing.T) {
	ctx := context.Background()
	store, err := Open(ctx, ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	workPlan, err := store.CreatePlan(ctx, "MVP", "model")
	if err != nil {
		t.Fatal(err)
	}
	if err = store.TransitionPlan(ctx, workPlan.ID, plan.Active); err != nil {
		t.Fatal(err)
	}
	first, err := store.CreateTask(ctx, workPlan.ID, "First", "", 0)
	if err != nil {
		t.Fatal(err)
	}
	second, err := store.CreateTask(ctx, workPlan.ID, "Second", "", 1)
	if err != nil {
		t.Fatal(err)
	}
	if err = store.AddDependency(ctx, second.ID, first.ID); err != nil {
		t.Fatal(err)
	}

	if err = store.TransitionTask(ctx, second.ID, "worker", task.Ready); err == nil {
		t.Fatal("expected incomplete dependency to block ready")
	}
	if err = store.TransitionTask(ctx, first.ID, "", task.Ready); err != nil {
		t.Fatal(err)
	}
	if err = store.AssignTask(ctx, first.ID, "worker"); err != nil {
		t.Fatal(err)
	}
	if err = store.TransitionTask(ctx, first.ID, "worker", task.Running); err != nil {
		t.Fatal(err)
	}
	if err = store.TransitionTask(ctx, first.ID, "worker", task.Completed); err != nil {
		t.Fatal(err)
	}
	if err = store.TransitionTask(ctx, second.ID, "", task.Ready); err != nil {
		t.Fatal(err)
	}
	if err = store.AssignTask(ctx, second.ID, "worker"); err != nil {
		t.Fatal(err)
	}
	if err = store.TransitionTask(ctx, second.ID, "other-worker", task.Running); err == nil {
		t.Fatal("expected worker assignment to be enforced")
	}
	if err = store.TransitionTask(ctx, second.ID, "worker", task.Running); err != nil {
		t.Fatal(err)
	}
	if err = store.TransitionTask(ctx, second.ID, "worker", task.Completed); err != nil {
		t.Fatal(err)
	}

	var status string
	if err = store.db.QueryRowContext(ctx, "SELECT status FROM plans WHERE id = ?", workPlan.ID).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != string(plan.Completed) {
		t.Fatalf("expected completed plan, got %q", status)
	}
	var events int
	if err = store.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM task_events WHERE task_id = ?", first.ID).Scan(&events); err != nil {
		t.Fatal(err)
	}
	if events != 5 {
		t.Fatalf("expected create and three lifecycle events, got %d", events)
	}
}

func TestDependencyMustBeSamePlanAndAcyclic(t *testing.T) {
	ctx := context.Background()
	store, err := Open(ctx, ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	firstPlan, err := store.CreatePlan(ctx, "one", "")
	if err != nil {
		t.Fatal(err)
	}
	secondPlan, err := store.CreatePlan(ctx, "two", "")
	if err != nil {
		t.Fatal(err)
	}
	a, err := store.CreateTask(ctx, firstPlan.ID, "a", "", 0)
	if err != nil {
		t.Fatal(err)
	}
	b, err := store.CreateTask(ctx, firstPlan.ID, "b", "", 1)
	if err != nil {
		t.Fatal(err)
	}
	c, err := store.CreateTask(ctx, secondPlan.ID, "c", "", 0)
	if err != nil {
		t.Fatal(err)
	}
	if err = store.AddDependency(ctx, a.ID, c.ID); err == nil {
		t.Fatal("expected cross-plan dependency to be rejected")
	}
	if err = store.AddDependency(ctx, a.ID, b.ID); err != nil {
		t.Fatal(err)
	}
	if err = store.AddDependency(ctx, b.ID, a.ID); err == nil {
		t.Fatal("expected dependency cycle to be rejected")
	}
}
