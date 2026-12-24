package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	planapp "github.com/visual-coordinator/backend/internal/application/plan"
	"github.com/visual-coordinator/backend/internal/domain/id"
	"github.com/visual-coordinator/backend/internal/domain/plan"
)

func (r *Repository) ListPlans(ctx context.Context) ([]planapp.Plan, error) {
	rows, err := r.store.db.QueryContext(ctx, "SELECT id, title, description, status, created_at, updated_at FROM plans ORDER BY updated_at DESC, id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]planapp.Plan, 0)
	for rows.Next() {
		var item planapp.Plan
		if err := rows.Scan(&item.ID, &item.Title, &item.Description, &item.Status, &item.CreatedAt, &item.UpdatedAt); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

func (r *Repository) ListRunningTasks(ctx context.Context, limit int) ([]planapp.RunningTaskSummary, error) {
	if limit <= 0 {
		limit = 3
	}
	rows, err := r.store.db.QueryContext(ctx, `
		SELECT tasks.id, tasks.plan_id, plans.title, tasks.title, tasks.status, tasks.assigned_to,
		       (SELECT MIN(created_at) FROM task_events WHERE task_id = tasks.id AND type = 'task.started'),
		       tasks.updated_at
		FROM tasks
		JOIN plans ON plans.id = tasks.plan_id
		WHERE tasks.status = ?
		ORDER BY tasks.updated_at DESC, tasks.id
		LIMIT ?`, "running", limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]planapp.RunningTaskSummary, 0)
	for rows.Next() {
		var item planapp.RunningTaskSummary
		var startedAt sql.NullString
		if err := rows.Scan(&item.ID, &item.PlanID, &item.PlanTitle, &item.Title, &item.Status, &item.AssignedTo, &startedAt, &item.UpdatedAt); err != nil {
			return nil, err
		}
		if startedAt.Valid {
			parsedStartedAt, err := parseStoredTime(startedAt.String)
			if err != nil {
				return nil, fmt.Errorf("parse task start time: %w", err)
			}
			item.StartedAt = &parsedStartedAt
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

func (r *Repository) GetPlan(ctx context.Context, planID string) (planapp.Aggregate, error) {
	result := planapp.Aggregate{
		Tasks:        make([]planapp.Task, 0),
		Dependencies: make([]planapp.Dependency, 0),
		Events:       make([]planapp.Event, 0),
	}
	err := r.store.db.QueryRowContext(ctx, "SELECT id, title, description, status, created_at, updated_at FROM plans WHERE id = ?", planID).
		Scan(&result.Plan.ID, &result.Plan.Title, &result.Plan.Description, &result.Plan.Status, &result.Plan.CreatedAt, &result.Plan.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return result, planapp.ErrNotFound
	}
	if err != nil {
		return result, err
	}
	if result.Tasks, err = r.listPlanTasks(ctx, planID); err != nil {
		return result, err
	}
	if result.Dependencies, err = r.listPlanDependencies(ctx, planID); err != nil {
		return result, err
	}
	if result.Events, err = r.listPlanEvents(ctx, planID); err != nil {
		return result, err
	}
	return result, nil
}

func (r *Repository) listPlanTasks(ctx context.Context, planID string) ([]planapp.Task, error) {
	rows, err := r.store.db.QueryContext(ctx, `SELECT id, plan_id, title, spec, result, assigned_to, status, position, created_at, updated_at, completed_at FROM tasks WHERE plan_id = ? ORDER BY position, created_at, id`, planID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]planapp.Task, 0)
	for rows.Next() {
		var item planapp.Task
		if err := rows.Scan(&item.ID, &item.PlanID, &item.Title, &item.Spec, &item.Result, &item.AssignedTo, &item.Status, &item.Position, &item.CreatedAt, &item.UpdatedAt, &item.CompletedAt); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

func (r *Repository) listPlanDependencies(ctx context.Context, planID string) ([]planapp.Dependency, error) {
	rows, err := r.store.db.QueryContext(ctx, `SELECT task_id, depends_on_task_id, created_at FROM task_dependencies WHERE task_id IN (SELECT id FROM tasks WHERE plan_id = ?) ORDER BY created_at, task_id`, planID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]planapp.Dependency, 0)
	for rows.Next() {
		var item planapp.Dependency
		if err := rows.Scan(&item.TaskID, &item.DependsOnTaskID, &item.CreatedAt); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

func (r *Repository) listPlanEvents(ctx context.Context, planID string) ([]planapp.Event, error) {
	rows, err := r.store.db.QueryContext(ctx, `SELECT id, plan_id, COALESCE(task_id, ''), type, payload, created_at FROM events WHERE plan_id = ? ORDER BY created_at, id`, planID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]planapp.Event, 0)
	for rows.Next() {
		var item planapp.Event
		var payload string
		if err := rows.Scan(&item.ID, &item.PlanID, &item.TaskID, &item.Type, &payload, &item.CreatedAt); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(payload), &item.Payload); err != nil {
			return nil, fmt.Errorf("decode event payload: %w", err)
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

func (r *Repository) CreatePlan(ctx context.Context, title, description, actor string) (planapp.Plan, error) {
	planID, err := id.New()
	if err != nil {
		return planapp.Plan{}, err
	}
	now := time.Now().UTC()
	tx, err := r.store.db.BeginTx(ctx, nil)
	if err != nil {
		return planapp.Plan{}, err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `INSERT INTO plans (id, title, description, status, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?)`, planID, title, description, plan.Draft, now, now); err != nil {
		return planapp.Plan{}, fmt.Errorf("create plan: %w", err)
	}
	if err := insertAggregateEvent(ctx, tx, planID, "", "plan.created", map[string]any{"actor": actor}, now); err != nil {
		return planapp.Plan{}, err
	}
	if err := tx.Commit(); err != nil {
		return planapp.Plan{}, fmt.Errorf("commit plan: %w", err)
	}
	return planapp.Plan{ID: planID, Title: title, Description: description, Status: plan.Draft, CreatedAt: now, UpdatedAt: now}, nil
}

func (r *Repository) TransitionPlan(ctx context.Context, planID string, status plan.Status, actor string) error {
	tx, err := r.store.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	var from plan.Status
	err = tx.QueryRowContext(ctx, "SELECT status FROM plans WHERE id = ?", planID).Scan(&from)
	if errors.Is(err, sql.ErrNoRows) {
		return planapp.ErrNotFound
	}
	if err != nil {
		return err
	}
	if err := plan.Transition(from, status); err != nil {
		return planapp.Conflictf("%v", err)
	}
	if from == plan.Draft && status == plan.Active {
		return planapp.Conflictf("plan activation requires document approval")
	}
	now := time.Now().UTC()
	if _, err := tx.ExecContext(ctx, "UPDATE plans SET status = ?, updated_at = ? WHERE id = ?", status, now, planID); err != nil {
		return err
	}
	if err := insertAggregateEvent(ctx, tx, planID, "", "plan.status_changed", map[string]any{"to": status, "actor": actor}, now); err != nil {
		return err
	}
	return tx.Commit()
}
