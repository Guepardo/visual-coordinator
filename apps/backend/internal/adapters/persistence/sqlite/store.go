package sqlite

import (
	"context"
	"database/sql"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/visual-coordinator/backend/internal/domain/id"
	"github.com/visual-coordinator/backend/internal/domain/plan"
	"github.com/visual-coordinator/backend/internal/domain/task"
	_ "modernc.org/sqlite"
)

// migrations contains the versioned schema used by the backend.
//
//go:embed migrations/*.sql
var migrations embed.FS

type Store struct {
	db *sql.DB
}

type Plan struct {
	ID, Title, Description string
	Status                 plan.Status
	CreatedAt, UpdatedAt   time.Time
}

type Task struct {
	ID, PlanID, Title, Spec, Result, AssignedTo string
	Status                                      task.Status
	Position                                    int
	CreatedAt, UpdatedAt                        time.Time
	CompletedAt                                 *time.Time
}

func Open(ctx context.Context, path string) (*Store, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("open SQLite database: %w", err)
	}
	// SQLite foreign-key enforcement is connection-local. A single connection
	// keeps that guarantee true for this small MVP and its transactions.
	db.SetMaxOpenConns(1)
	store := &Store{db: db}
	if _, err := db.ExecContext(ctx, "PRAGMA foreign_keys = ON"); err != nil {
		db.Close()
		return nil, fmt.Errorf("enable SQLite foreign keys: %w", err)
	}
	if err := store.migrate(ctx); err != nil {
		db.Close()
		return nil, err
	}
	return store, nil
}

func (s *Store) Close() error { return s.db.Close() }

func (s *Store) migrate(ctx context.Context) error {
	if _, err := s.db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (
		version INTEGER PRIMARY KEY,
		applied_at DATETIME NOT NULL
	)`); err != nil {
		return fmt.Errorf("create migration table: %w", err)
	}
	for version := 1; version <= 2; version++ {
		var applied bool
		if err := s.db.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM schema_migrations WHERE version = ?)", version).Scan(&applied); err != nil {
			return fmt.Errorf("read migration version: %w", err)
		}
		if applied {
			continue
		}
		name := fmt.Sprintf("migrations/%03d_%s.sql", version, map[int]string{1: "initial", 2: "events_and_logs"}[version])
		script, err := migrations.ReadFile(name)
		if err != nil {
			return fmt.Errorf("read migration %d: %w", version, err)
		}
		tx, err := s.db.BeginTx(ctx, nil)
		if err != nil {
			return fmt.Errorf("begin migration %d: %w", version, err)
		}
		if _, err := tx.ExecContext(ctx, string(script)); err != nil {
			tx.Rollback()
			return fmt.Errorf("apply migration %d: %w", version, err)
		}
		if _, err := tx.ExecContext(ctx, "INSERT INTO schema_migrations (version, applied_at) VALUES (?, ?)", version, time.Now().UTC()); err != nil {
			tx.Rollback()
			return fmt.Errorf("record migration %d: %w", version, err)
		}
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("commit migration %d: %w", version, err)
		}
	}
	return nil
}

func (s *Store) CreatePlan(ctx context.Context, title, description string) (Plan, error) {
	planID, err := id.New()
	if err != nil {
		return Plan{}, err
	}
	now := time.Now().UTC()
	_, err = s.db.ExecContext(ctx, `INSERT INTO plans (id, title, description, status, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?)`, planID, title, description, plan.Draft, now, now)
	if err != nil {
		return Plan{}, fmt.Errorf("create plan: %w", err)
	}
	return Plan{ID: planID, Title: title, Description: description, Status: plan.Draft, CreatedAt: now, UpdatedAt: now}, nil
}

func (s *Store) CreateTask(ctx context.Context, planID, title, spec string, position int) (Task, error) {
	taskID, err := id.New()
	if err != nil {
		return Task{}, err
	}
	now := time.Now().UTC()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Task{}, err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO tasks (id, plan_id, title, spec, status, position, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`, taskID, planID, title, spec, task.Pending, position, now, now); err != nil {
		tx.Rollback()
		return Task{}, fmt.Errorf("create task: %w", err)
	}
	if err = insertEvent(ctx, tx, taskID, "task.created", map[string]string{"status": string(task.Pending)}, now); err != nil {
		tx.Rollback()
		return Task{}, err
	}
	if err = tx.Commit(); err != nil {
		return Task{}, fmt.Errorf("commit task: %w", err)
	}
	return Task{ID: taskID, PlanID: planID, Title: title, Spec: spec, Status: task.Pending, Position: position, CreatedAt: now, UpdatedAt: now}, nil
}

func (s *Store) AssignTask(ctx context.Context, taskID, worker string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	var current string
	if err = tx.QueryRowContext(ctx, "SELECT assigned_to FROM tasks WHERE id = ?", taskID).Scan(&current); err != nil {
		tx.Rollback()
		return err
	}
	now := time.Now().UTC()
	if _, err = tx.ExecContext(ctx, "UPDATE tasks SET assigned_to = ?, updated_at = ? WHERE id = ?", worker, now, taskID); err != nil {
		tx.Rollback()
		return err
	}
	if err = insertEvent(ctx, tx, taskID, "task.assigned", map[string]string{"assigned_to": worker}, now); err != nil {
		tx.Rollback()
		return err
	}
	return tx.Commit()
}

func (s *Store) AddDependency(ctx context.Context, taskID, dependsOnID string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	var taskPlan, dependencyPlan string
	err = tx.QueryRowContext(ctx, "SELECT plan_id FROM tasks WHERE id = ?", taskID).Scan(&taskPlan)
	if errors.Is(err, sql.ErrNoRows) {
		tx.Rollback()
		return fmt.Errorf("task %q not found", taskID)
	}
	if err != nil {
		tx.Rollback()
		return err
	}
	err = tx.QueryRowContext(ctx, "SELECT plan_id FROM tasks WHERE id = ?", dependsOnID).Scan(&dependencyPlan)
	if errors.Is(err, sql.ErrNoRows) {
		tx.Rollback()
		return fmt.Errorf("dependency task %q not found", dependsOnID)
	}
	if err != nil {
		tx.Rollback()
		return err
	}
	if taskPlan != dependencyPlan {
		tx.Rollback()
		return errors.New("task dependencies must belong to the same plan")
	}
	if cycle, err := dependencyPathExists(ctx, tx, dependsOnID, taskID); err != nil {
		tx.Rollback()
		return err
	} else if cycle {
		tx.Rollback()
		return errors.New("task dependency would create a cycle")
	}
	if _, err := tx.ExecContext(ctx, "INSERT INTO task_dependencies (task_id, depends_on_task_id, created_at) VALUES (?, ?, ?)", taskID, dependsOnID, time.Now().UTC()); err != nil {
		tx.Rollback()
		return fmt.Errorf("create task dependency: %w", err)
	}
	return tx.Commit()
}

func dependencyPathExists(ctx context.Context, tx *sql.Tx, start, target string) (bool, error) {
	var found int
	err := tx.QueryRowContext(ctx, `WITH RECURSIVE ancestors(id) AS (
		SELECT ? UNION SELECT depends_on_task_id FROM task_dependencies JOIN ancestors ON task_id = ancestors.id
	) SELECT EXISTS (SELECT 1 FROM ancestors WHERE id = ?)`, start, target).Scan(&found)
	return found == 1, err
}

func (s *Store) TransitionPlan(ctx context.Context, planID string, to plan.Status) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	var from plan.Status
	if err = tx.QueryRowContext(ctx, "SELECT status FROM plans WHERE id = ?", planID).Scan(&from); err != nil {
		tx.Rollback()
		return err
	}
	if err = plan.Transition(from, to); err != nil {
		tx.Rollback()
		return err
	}
	if _, err = tx.ExecContext(ctx, "UPDATE plans SET status = ?, updated_at = ? WHERE id = ?", to, time.Now().UTC(), planID); err != nil {
		tx.Rollback()
		return err
	}
	return tx.Commit()
}

func (s *Store) TransitionTask(ctx context.Context, taskID, worker string, to task.Status) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	var from task.Status
	var assigned, planID string
	if err = tx.QueryRowContext(ctx, "SELECT status, assigned_to, plan_id FROM tasks WHERE id = ?", taskID).Scan(&from, &assigned, &planID); err != nil {
		tx.Rollback()
		return err
	}
	if worker != "" && (assigned == "" || assigned != worker) {
		tx.Rollback()
		return errors.New("only the assigned worker can update this task")
	}
	if err = task.Transition(from, to); err != nil {
		tx.Rollback()
		return err
	}
	if to == task.Ready {
		var incomplete int
		if err = tx.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM task_dependencies d JOIN tasks dependency ON dependency.id = d.depends_on_task_id WHERE d.task_id = ? AND dependency.status <> 'completed')`, taskID).Scan(&incomplete); err != nil {
			tx.Rollback()
			return err
		}
		if incomplete == 1 {
			tx.Rollback()
			return errors.New("task dependencies are not completed")
		}
	}
	now := time.Now().UTC()
	var completedAt any
	if to == task.Completed {
		completedAt = now
	}
	if _, err = tx.ExecContext(ctx, "UPDATE tasks SET status = ?, updated_at = ?, completed_at = ? WHERE id = ?", to, now, completedAt, taskID); err != nil {
		tx.Rollback()
		return err
	}
	eventType := "task.status_changed"
	if to == task.Running {
		eventType = "task.started"
	}
	if to == task.Completed {
		eventType = "task.completed"
	}
	if to == task.NeedsAttention {
		eventType = "task.needs_attention"
	}
	if from == task.NeedsAttention && to == task.Pending {
		eventType = "task.retried"
	}
	if err = insertEvent(ctx, tx, taskID, eventType, map[string]string{"from": string(from), "to": string(to)}, now); err != nil {
		tx.Rollback()
		return err
	}
	if to == task.Completed {
		var remaining int
		if err = tx.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM tasks WHERE plan_id = ? AND status <> 'completed')", planID).Scan(&remaining); err != nil {
			tx.Rollback()
			return err
		}
		if remaining == 0 {
			if _, err = tx.ExecContext(ctx, "UPDATE plans SET status = 'completed', updated_at = ? WHERE id = ? AND status = 'active'", now, planID); err != nil {
				tx.Rollback()
				return err
			}
		}
	}
	return tx.Commit()
}

func insertEvent(ctx context.Context, tx *sql.Tx, taskID, eventType string, payload any, now time.Time) error {
	eventID, err := id.New()
	if err != nil {
		return err
	}
	encoded, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("encode task event: %w", err)
	}
	if _, err = tx.ExecContext(ctx, "INSERT INTO task_events (id, task_id, type, payload, created_at) VALUES (?, ?, ?, ?, ?)", eventID, taskID, eventType, encoded, now); err != nil {
		return fmt.Errorf("create task event: %w", err)
	}
	var planID string
	if err = tx.QueryRowContext(ctx, "SELECT plan_id FROM tasks WHERE id = ?", taskID).Scan(&planID); err != nil {
		return fmt.Errorf("find task plan for event: %w", err)
	}
	aggregateEventID, err := id.New()
	if err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, "INSERT INTO events (id, plan_id, task_id, type, payload, created_at) VALUES (?, ?, ?, ?, ?, ?)", aggregateEventID, planID, taskID, eventType, encoded, now); err != nil {
		return fmt.Errorf("create aggregate event: %w", err)
	}
	return nil
}
