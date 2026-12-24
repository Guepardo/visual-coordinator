package sqlite

import (
	"context"
	"testing"
	"time"

	domainplan "github.com/visual-coordinator/backend/internal/domain/plan"
	domaintask "github.com/visual-coordinator/backend/internal/domain/task"
)

func execSQL(t *testing.T, store *Store, query string, args ...any) {
	t.Helper()
	if _, err := store.db.ExecContext(context.Background(), query, args...); err != nil {
		t.Fatalf("exec %q: %v", query, err)
	}
}

func setupPlanAndTask(t *testing.T) (*Store, *Repository, string, string) {
	t.Helper()
	store, repository := newTestRepository(t)
	planItem := createApprovedPlan(t, repository, "MVP", "", "actor")
	item, err := repository.CreateTask(context.Background(), planItem.ID, "Task", "", 0, "actor")
	if err != nil {
		t.Fatal(err)
	}
	return store, repository, planItem.ID, item.ID
}

func TestRepositoryClosedDatabaseErrors(t *testing.T) {
	ctx := context.Background()
	store, repository := newTestRepository(t)
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	calls := []func() error{
		func() error { _, err := repository.ListPlans(ctx); return err },
		func() error { _, err := repository.ListRunningTasks(ctx, 3); return err },
		func() error { _, err := repository.GetPlan(ctx, "p1"); return err },
		func() error { _, err := repository.GetTaskDetail(ctx, "p1", "t1"); return err },
		func() error { _, err := repository.GetTask(ctx, "t1"); return err },
		func() error { _, err := repository.CreatePlan(ctx, "Title", "", "actor"); return err },
		func() error { _, err := repository.CreateTask(ctx, "p1", "Title", "", 0, "actor"); return err },
		func() error { _, err := repository.AddDependency(ctx, "t1", "t0", "actor"); return err },
		func() error { return repository.RemoveDependency(ctx, "t1", "t0", "actor") },
		func() error { return repository.AssignTask(ctx, "t1", "agent", "actor") },
		func() error { return repository.SetTaskResult(ctx, "t1", "done", "agent", "actor") },
		func() error { return repository.AddTaskLog(ctx, "t1", "info", "msg", "agent", nil) },
		func() error { return repository.TransitionPlan(ctx, "p1", domainplan.Active, "actor") },
		func() error { return repository.TransitionTask(ctx, "t1", "agent", domaintask.Ready, "actor") },
	}
	for i, call := range calls {
		if err := call(); err == nil {
			t.Fatalf("closed database call %d should fail", i)
		}
	}
}

func TestRepositoryDecodeErrorsForCorruptJSON(t *testing.T) {
	ctx := context.Background()
	t.Run("plan event", func(t *testing.T) {
		store, repository, planID, _ := setupPlanAndTask(t)
		execSQL(t, store, "DROP TABLE events")
		execSQL(t, store, `CREATE TABLE events (
			id TEXT PRIMARY KEY, plan_id TEXT NOT NULL, task_id TEXT,
			type TEXT NOT NULL, payload TEXT NOT NULL, created_at DATETIME NOT NULL
		)`)
		execSQL(t, store, "INSERT INTO events (id, plan_id, task_id, type, payload, created_at) VALUES ('bad', ?, NULL, 'x', 'not-json', ?)", planID, time.Now().UTC())
		if _, err := repository.GetPlan(ctx, planID); err == nil {
			t.Fatal("expected corrupt plan event error")
		}
	})
	t.Run("task event", func(t *testing.T) {
		store, repository, _, taskID := setupPlanAndTask(t)
		execSQL(t, store, "DROP TABLE task_events")
		execSQL(t, store, `CREATE TABLE task_events (
			id TEXT PRIMARY KEY, task_id TEXT NOT NULL, type TEXT NOT NULL,
			payload TEXT NOT NULL, created_at DATETIME NOT NULL
		)`)
		execSQL(t, store, "INSERT INTO task_events (id, task_id, type, payload, created_at) VALUES ('bad', ?, 'x', 'not-json', ?)", taskID, time.Now().UTC())
		if _, err := repository.GetTask(ctx, taskID); err == nil {
			t.Fatal("expected corrupt task event error")
		}
	})
	t.Run("task log", func(t *testing.T) {
		store, repository, _, taskID := setupPlanAndTask(t)
		execSQL(t, store, "DROP TABLE task_logs")
		execSQL(t, store, `CREATE TABLE task_logs (
			id TEXT PRIMARY KEY, task_id TEXT NOT NULL, level TEXT NOT NULL,
			message TEXT NOT NULL, agent_id TEXT NOT NULL, metadata TEXT NOT NULL,
			created_at DATETIME NOT NULL
		)`)
		execSQL(t, store, "INSERT INTO task_logs (id, task_id, level, message, agent_id, metadata, created_at) VALUES ('bad', ?, 'info', 'm', '', 'not-json', ?)", taskID, time.Now().UTC())
		if _, err := repository.GetTask(ctx, taskID); err == nil {
			t.Fatal("expected corrupt task log error")
		}
	})
}

func TestRepositoryReadQueryErrors(t *testing.T) {
	ctx := context.Background()
	t.Run("plan list helpers", func(t *testing.T) {
		store, repository, planID, _ := setupPlanAndTask(t)
		execSQL(t, store, "DROP TABLE tasks")
		if _, err := repository.GetPlan(ctx, planID); err == nil {
			t.Fatal("expected tasks query error")
		}
	})
	t.Run("plan dependency list", func(t *testing.T) {
		store, repository, planID, _ := setupPlanAndTask(t)
		execSQL(t, store, "DROP TABLE task_dependencies")
		if _, err := repository.GetPlan(ctx, planID); err == nil {
			t.Fatal("expected dependencies query error")
		}
	})
	t.Run("plan event list", func(t *testing.T) {
		store, repository, planID, _ := setupPlanAndTask(t)
		execSQL(t, store, "DROP TABLE events")
		if _, err := repository.GetPlan(ctx, planID); err == nil {
			t.Fatal("expected events query error")
		}
	})
	t.Run("task dependency summaries", func(t *testing.T) {
		store, repository, _, taskID := setupPlanAndTask(t)
		execSQL(t, store, "DROP TABLE task_dependencies")
		if _, err := repository.GetTask(ctx, taskID); err == nil {
			t.Fatal("expected dependency summaries error")
		}
	})
	t.Run("task log list", func(t *testing.T) {
		store, repository, _, taskID := setupPlanAndTask(t)
		execSQL(t, store, "DROP TABLE task_logs")
		if _, err := repository.GetTask(ctx, taskID); err == nil {
			t.Fatal("expected task logs query error")
		}
	})
	t.Run("task event list", func(t *testing.T) {
		store, repository, _, taskID := setupPlanAndTask(t)
		execSQL(t, store, "DROP TABLE task_events")
		if _, err := repository.GetTask(ctx, taskID); err == nil {
			t.Fatal("expected task events query error")
		}
	})
}

func TestEventWriteFailuresRollbackState(t *testing.T) {
	ctx := context.Background()

	t.Run("create plan event", func(t *testing.T) {
		store, repository := newTestRepository(t)
		execSQL(t, store, "DROP TABLE events")
		if _, err := repository.CreatePlan(ctx, "MVP", "", "actor"); err == nil {
			t.Fatal("expected event failure")
		}
		plans, err := repository.ListPlans(ctx)
		if err != nil || len(plans) != 0 {
			t.Fatalf("plan must be rolled back: %+v, %v", plans, err)
		}
	})

	t.Run("transition plan event", func(t *testing.T) {
		store, repository := newTestRepository(t)
		planItem, err := repository.CreatePlan(ctx, "MVP", "", "actor")
		if err != nil {
			t.Fatal(err)
		}
		execSQL(t, store, "DROP TABLE events")
		if err := repository.TransitionPlan(ctx, planItem.ID, domainplan.Cancelled, "actor"); err == nil {
			t.Fatal("expected event failure")
		}
		var status string
		if err := store.db.QueryRowContext(ctx, "SELECT status FROM plans WHERE id = ?", planItem.ID).Scan(&status); err != nil {
			t.Fatal(err)
		}
		if status != string(domainplan.Draft) {
			t.Fatalf("status must remain draft, got %q", status)
		}
	})

	t.Run("create task task event", func(t *testing.T) {
		store, repository := newTestRepository(t)
		planItem := createApprovedPlan(t, repository, "MVP", "", "actor")
		execSQL(t, store, "DROP TABLE task_events")
		if _, err := repository.CreateTask(ctx, planItem.ID, "Task", "", 0, "actor"); err == nil {
			t.Fatal("expected task event failure")
		}
		rows, err := store.db.QueryContext(ctx, "SELECT id FROM tasks")
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		if rows.Next() {
			t.Fatal("task must be rolled back when lifecycle event fails")
		}
	})

	t.Run("create task aggregate event", func(t *testing.T) {
		store, repository := newTestRepository(t)
		planItem := createApprovedPlan(t, repository, "MVP", "", "actor")
		execSQL(t, store, "DROP TABLE events")
		if _, err := repository.CreateTask(ctx, planItem.ID, "Task", "", 0, "actor"); err == nil {
			t.Fatal("expected aggregate event failure")
		}
		rows, err := store.db.QueryContext(ctx, "SELECT id FROM tasks")
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		if rows.Next() {
			t.Fatal("task must be rolled back")
		}
	})

	t.Run("assign task event", func(t *testing.T) {
		store, repository, _, taskID := setupPlanAndTask(t)
		execSQL(t, store, "DROP TABLE events")
		if err := repository.AssignTask(ctx, taskID, "worker", "actor"); err == nil {
			t.Fatal("expected event failure")
		}
		var assigned string
		if err := store.db.QueryRowContext(ctx, "SELECT assigned_to FROM tasks WHERE id = ?", taskID).Scan(&assigned); err != nil {
			t.Fatal(err)
		}
		if assigned != "" {
			t.Fatalf("assignment must be rolled back, got %q", assigned)
		}
	})

	t.Run("set result event", func(t *testing.T) {
		store, repository, _, taskID := setupPlanAndTask(t)
		if err := repository.AssignTask(ctx, taskID, "worker", "actor"); err != nil {
			t.Fatal(err)
		}
		execSQL(t, store, "DROP TABLE events")
		if err := repository.SetTaskResult(ctx, taskID, "done", "worker", "actor"); err == nil {
			t.Fatal("expected event failure")
		}
	})

	t.Run("transition task event", func(t *testing.T) {
		store, repository, _, taskID := setupPlanAndTask(t)
		if err := repository.AssignTask(ctx, taskID, "worker", "actor"); err != nil {
			t.Fatal(err)
		}
		execSQL(t, store, "DROP TABLE events")
		if err := repository.TransitionTask(ctx, taskID, "worker", domaintask.Ready, "actor"); err == nil {
			t.Fatal("expected event failure")
		}
		var status string
		if err := store.db.QueryRowContext(ctx, "SELECT status FROM tasks WHERE id = ?", taskID).Scan(&status); err != nil {
			t.Fatal(err)
		}
		if status != string(domaintask.Pending) {
			t.Fatalf("status must remain pending, got %q", status)
		}
	})

	t.Run("set result aggregate event", func(t *testing.T) {
		store, repository, _, taskID := setupPlanAndTask(t)
		if err := repository.AssignTask(ctx, taskID, "worker", "actor"); err != nil {
			t.Fatal(err)
		}
		execSQL(t, store, "DROP TABLE events")
		if err := repository.SetTaskResult(ctx, taskID, "done", "worker", "actor"); err == nil {
			t.Fatal("expected event failure")
		}
	})

	t.Run("add task log event", func(t *testing.T) {
		store, repository, _, taskID := setupPlanAndTask(t)
		if err := repository.AssignTask(ctx, taskID, "worker", "actor"); err != nil {
			t.Fatal(err)
		}
		execSQL(t, store, "DROP TABLE events")
		if err := repository.AddTaskLog(ctx, taskID, "info", "msg", "worker", nil); err == nil {
			t.Fatal("expected event failure")
		}
	})

	t.Run("add task log insert", func(t *testing.T) {
		store, repository, _, taskID := setupPlanAndTask(t)
		if err := repository.AssignTask(ctx, taskID, "worker", "actor"); err != nil {
			t.Fatal(err)
		}
		execSQL(t, store, "DROP TABLE task_logs")
		if err := repository.AddTaskLog(ctx, taskID, "info", "msg", "worker", nil); err == nil {
			t.Fatal("expected task log insert failure")
		}
	})

	t.Run("add dependency event", func(t *testing.T) {
		store, repository, _, firstID := setupPlanAndTask(t)
		second, err := repository.CreateTask(ctx, mustPlanID(t, repository), "Second", "", 1, "actor")
		if err != nil {
			t.Fatal(err)
		}
		execSQL(t, store, "DROP TABLE events")
		if _, err := repository.AddDependency(ctx, second.ID, firstID, "actor"); err == nil {
			t.Fatal("expected dependency event failure")
		}
	})

	t.Run("remove dependency event", func(t *testing.T) {
		store, repository, _, firstID := setupPlanAndTask(t)
		planID := mustPlanID(t, repository)
		second, err := repository.CreateTask(ctx, planID, "Second", "", 1, "actor")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := repository.AddDependency(ctx, second.ID, firstID, "actor"); err != nil {
			t.Fatal(err)
		}
		execSQL(t, store, "DROP TABLE events")
		if err := repository.RemoveDependency(ctx, second.ID, firstID, "actor"); err == nil {
			t.Fatal("expected dependency removal event failure")
		}
	})

	t.Run("remove dependency delete", func(t *testing.T) {
		store, repository, _, taskID := setupPlanAndTask(t)
		execSQL(t, store, "DROP TABLE task_dependencies")
		if err := repository.RemoveDependency(ctx, taskID, "t0", "actor"); err == nil {
			t.Fatal("expected dependency delete failure")
		}
	})
}

func mustPlanID(t *testing.T, repository *Repository) string {
	t.Helper()
	plans, err := repository.ListPlans(context.Background())
	if err != nil || len(plans) == 0 {
		t.Fatalf("expected plan in list: %+v, %v", plans, err)
	}
	return plans[len(plans)-1].ID
}

func TestAddDependencyIntermediateErrors(t *testing.T) {
	ctx := context.Background()
	t.Run("first task query", func(t *testing.T) {
		store, repository := newTestRepository(t)
		execSQL(t, store, "DROP TABLE tasks")
		if _, err := repository.AddDependency(ctx, "t1", "t0", "actor"); err == nil {
			t.Fatal("expected first query error")
		}
	})
	t.Run("exists query", func(t *testing.T) {
		store, repository, _, firstID := setupPlanAndTask(t)
		planID := mustPlanID(t, repository)
		second, err := repository.CreateTask(ctx, planID, "Second", "", 1, "actor")
		if err != nil {
			t.Fatal(err)
		}
		execSQL(t, store, "DROP TABLE task_dependencies")
		if _, err := repository.AddDependency(ctx, second.ID, firstID, "actor"); err == nil {
			t.Fatal("expected exists query error")
		}
	})
}
