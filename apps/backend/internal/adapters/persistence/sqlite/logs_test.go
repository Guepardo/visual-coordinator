package sqlite

import (
	"context"
	"errors"
	"testing"

	planapp "github.com/visual-coordinator/backend/internal/application/plan"
)

func TestAddTaskLogAuthorizationAndPersistence(t *testing.T) {
	ctx := context.Background()
	store, repository := newTestRepository(t)
	if err := repository.AddTaskLog(ctx, "missing", "info", "msg", "worker", nil); !errors.Is(err, planapp.ErrNotFound) {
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
	if err := repository.AddTaskLog(ctx, item.ID, "info", "msg", "worker", nil); !errors.Is(err, planapp.ErrForbidden) {
		t.Fatalf("expected unassigned worker forbidden, got %v", err)
	}
	if err := repository.AssignTask(ctx, item.ID, "worker", "actor"); err != nil {
		t.Fatal(err)
	}
	if err := repository.AddTaskLog(ctx, item.ID, "info", "msg", "other-worker", nil); !errors.Is(err, planapp.ErrForbidden) {
		t.Fatalf("expected wrong worker forbidden, got %v", err)
	}
	if err := repository.AddTaskLog(ctx, item.ID, "info", "msg", "worker", nil); err != nil {
		t.Fatal(err)
	}
	if err := repository.AddTaskLog(ctx, item.ID, "warn", "detail", "worker", map[string]any{"step": 2}); err != nil {
		t.Fatal(err)
	}
	if err := repository.AddTaskLog(ctx, item.ID, "error", "bad metadata", "worker", map[string]any{"bad": make(chan int)}); err == nil {
		t.Fatal("expected metadata encoding error")
	}

	detail, err := repository.GetTask(ctx, item.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(detail.Logs) != 2 {
		t.Fatalf("expected two persisted logs, got %+v", detail.Logs)
	}
	if detail.Logs[0].Metadata == nil || len(detail.Logs[0].Metadata) != 0 {
		t.Fatalf("expected nil metadata to become empty object: %+v", detail.Logs[0])
	}
	if detail.Logs[1].Message != "detail" || detail.Logs[1].Metadata["step"] != float64(2) {
		t.Fatalf("unexpected second log: %+v", detail.Logs[1])
	}
	var eventCount int
	if err := store.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM events WHERE plan_id = ? AND type = 'task.log'", planItem.ID).Scan(&eventCount); err != nil {
		t.Fatal(err)
	}
	if eventCount != 2 {
		t.Fatalf("expected two log events, got %d", eventCount)
	}
}
