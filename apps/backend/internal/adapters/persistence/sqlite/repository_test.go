package sqlite

import (
	"context"
	"testing"

	"github.com/visual-coordinator/backend/internal/domain/plan"
	"github.com/visual-coordinator/backend/internal/domain/task"
)

func TestListResponsesUseEmptySlicesWhenThereAreNoRows(t *testing.T) {
	ctx := context.Background()
	store, err := Open(ctx, ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	repository := NewRepository(store)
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

func TestListRunningTasksParsesSQLiteTimestamp(t *testing.T) {
	ctx := context.Background()
	store, err := Open(ctx, ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	workPlan, err := store.CreatePlan(ctx, "MVP", "demo")
	if err != nil {
		t.Fatal(err)
	}
	if err := store.TransitionPlan(ctx, workPlan.ID, plan.Active); err != nil {
		t.Fatal(err)
	}
	taskItem, err := store.CreateTask(ctx, workPlan.ID, "Exportar relatório", "", 0)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.AssignTask(ctx, taskItem.ID, "agent-demo"); err != nil {
		t.Fatal(err)
	}
	if err := store.TransitionTask(ctx, taskItem.ID, "agent-demo", task.Ready); err != nil {
		t.Fatal(err)
	}
	if err := store.TransitionTask(ctx, taskItem.ID, "agent-demo", task.Running); err != nil {
		t.Fatal(err)
	}

	runningTasks, err := NewRepository(store).ListRunningTasks(ctx, 3)
	if err != nil {
		t.Fatal(err)
	}
	if len(runningTasks) != 1 {
		t.Fatalf("expected one running task, got %d", len(runningTasks))
	}
	if runningTasks[0].StartedAt == nil {
		t.Fatal("expected started_at to be parsed")
	}
}

func TestGetTaskReturnsTaskDetailWithoutPlanID(t *testing.T) {
	ctx := context.Background()
	store, err := Open(ctx, ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	repository := NewRepository(store)
	workPlan, err := repository.CreatePlan(ctx, "MVP", "demo", "orchestrator")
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
}
