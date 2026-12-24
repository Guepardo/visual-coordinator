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
	domainplan "github.com/visual-coordinator/backend/internal/domain/plan"
	"github.com/visual-coordinator/backend/internal/domain/task"
)

func (r *Repository) GetTaskDetail(ctx context.Context, planID, taskID string) (planapp.TaskDetail, error) {
	return r.getTask(ctx, taskID, planID)
}

func (r *Repository) GetTask(ctx context.Context, taskID string) (planapp.TaskDetail, error) {
	return r.getTask(ctx, taskID, "")
}

func (r *Repository) getTask(ctx context.Context, taskID, planID string) (planapp.TaskDetail, error) {
	result := planapp.TaskDetail{
		Dependencies: make([]planapp.TaskSummary, 0),
		Dependents:   make([]planapp.TaskSummary, 0),
		Logs:         make([]planapp.TaskLog, 0),
		Events:       make([]planapp.TaskEvent, 0),
	}
	query := `
		SELECT tasks.id, tasks.plan_id, tasks.title, tasks.spec, tasks.result, tasks.assigned_to,
		       tasks.status, tasks.position, tasks.created_at, tasks.updated_at, tasks.completed_at,
		       plans.id, plans.title
		FROM tasks JOIN plans ON plans.id = tasks.plan_id
		WHERE tasks.id = ?`
	args := []any{taskID}
	if planID != "" {
		query += " AND tasks.plan_id = ?"
		args = append(args, planID)
	}
	var planTitle string
	err := r.store.db.QueryRowContext(ctx, query, args...).Scan(
		&result.Task.ID, &result.Task.PlanID, &result.Task.Title, &result.Task.Spec,
		&result.Task.Result, &result.Task.AssignedTo, &result.Task.Status, &result.Task.Position,
		&result.Task.CreatedAt, &result.Task.UpdatedAt, &result.Task.CompletedAt,
		&result.Plan.ID, &planTitle,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return result, planapp.ErrNotFound
	}
	if err != nil {
		return result, err
	}
	result.Plan.Title = planTitle
	return r.loadTaskDetail(ctx, taskID, result)
}

func (r *Repository) loadTaskDetail(ctx context.Context, taskID string, result planapp.TaskDetail) (planapp.TaskDetail, error) {
	var err error
	if result.Dependencies, err = r.listTaskSummaries(ctx, `
		SELECT dependency.id, dependency.title, dependency.status, dependency.assigned_to
		FROM task_dependencies
		JOIN tasks dependency ON dependency.id = task_dependencies.depends_on_task_id
		WHERE task_dependencies.task_id = ?
		ORDER BY dependency.position, dependency.created_at, dependency.id`, taskID); err != nil {
		return result, err
	}
	if result.Dependents, err = r.listTaskSummaries(ctx, `
		SELECT dependent.id, dependent.title, dependent.status, dependent.assigned_to
		FROM task_dependencies
		JOIN tasks dependent ON dependent.id = task_dependencies.task_id
		WHERE task_dependencies.depends_on_task_id = ?
		ORDER BY dependent.position, dependent.created_at, dependent.id`, taskID); err != nil {
		return result, err
	}
	if result.Logs, err = r.listTaskLogs(ctx, taskID); err != nil {
		return result, err
	}
	if result.Events, err = r.listTaskEvents(ctx, taskID); err != nil {
		return result, err
	}
	return result, nil
}

func (r *Repository) listTaskSummaries(ctx context.Context, query, taskID string) ([]planapp.TaskSummary, error) {
	rows, err := r.store.db.QueryContext(ctx, query, taskID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]planapp.TaskSummary, 0)
	for rows.Next() {
		var item planapp.TaskSummary
		if err := rows.Scan(&item.ID, &item.Title, &item.Status, &item.AssignedTo); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

func (r *Repository) listTaskLogs(ctx context.Context, taskID string) ([]planapp.TaskLog, error) {
	rows, err := r.store.db.QueryContext(ctx, `
		SELECT id, task_id, level, message, agent_id, metadata, created_at
		FROM task_logs WHERE task_id = ? ORDER BY created_at, id`, taskID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]planapp.TaskLog, 0)
	for rows.Next() {
		var item planapp.TaskLog
		var metadata string
		if err := rows.Scan(&item.ID, &item.TaskID, &item.Level, &item.Message, &item.AgentID, &metadata, &item.CreatedAt); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(metadata), &item.Metadata); err != nil {
			return nil, fmt.Errorf("decode task log metadata: %w", err)
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

func (r *Repository) listTaskEvents(ctx context.Context, taskID string) ([]planapp.TaskEvent, error) {
	rows, err := r.store.db.QueryContext(ctx, `
		SELECT id, task_id, type, payload, created_at
		FROM task_events WHERE task_id = ? ORDER BY created_at, id`, taskID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]planapp.TaskEvent, 0)
	for rows.Next() {
		var item planapp.TaskEvent
		var payload string
		if err := rows.Scan(&item.ID, &item.TaskID, &item.Type, &payload, &item.CreatedAt); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(payload), &item.Payload); err != nil {
			return nil, fmt.Errorf("decode task event payload: %w", err)
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

func (r *Repository) CreateTask(ctx context.Context, planID, title, spec string, position int, actor string) (planapp.Task, error) {
	taskID, err := id.New()
	if err != nil {
		return planapp.Task{}, err
	}
	now := time.Now().UTC()
	tx, err := r.store.db.BeginTx(ctx, nil)
	if err != nil {
		return planapp.Task{}, err
	}
	defer func() { _ = tx.Rollback() }()
	var planStatus string
	var documentRevision, approvedRevision sql.NullInt64
	err = tx.QueryRowContext(ctx, `
		SELECT plans.status, plan_documents.revision, plan_documents.approved_revision
		FROM plans
		LEFT JOIN plan_documents ON plan_documents.plan_id = plans.id
		WHERE plans.id = ?`, planID).Scan(&planStatus, &documentRevision, &approvedRevision)
	if errors.Is(err, sql.ErrNoRows) {
		return planapp.Task{}, planapp.ErrNotFound
	}
	if err != nil {
		return planapp.Task{}, err
	}
	approvedPtr := nullIntPtr(approvedRevision)
	if err := domainplan.EnsureCanCreateTasks(domainplan.Status(planStatus), int(documentRevision.Int64), approvedPtr); err != nil {
		return planapp.Task{}, repositoryConflict(err)
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO tasks (id, plan_id, title, spec, status, position, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`, taskID, planID, title, spec, task.Pending, position, now, now); err != nil {
		return planapp.Task{}, fmt.Errorf("create task: %w", err)
	}
	if err := insertLifecycleEvent(ctx, tx, planID, taskID, "task.created", map[string]string{"status": string(task.Pending)}, now); err != nil {
		return planapp.Task{}, err
	}
	if err := tx.Commit(); err != nil {
		return planapp.Task{}, fmt.Errorf("commit task: %w", err)
	}
	return planapp.Task{ID: taskID, PlanID: planID, Title: title, Spec: spec, Status: task.Pending, Position: position, CreatedAt: now, UpdatedAt: now}, nil
}

func (r *Repository) AssignTask(ctx context.Context, taskID, agent, actor string) error {
	tx, err := r.store.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	var planID string
	err = tx.QueryRowContext(ctx, "SELECT plan_id FROM tasks WHERE id = ?", taskID).Scan(&planID)
	if errors.Is(err, sql.ErrNoRows) {
		return planapp.ErrNotFound
	}
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	if _, err := tx.ExecContext(ctx, "UPDATE tasks SET assigned_to = ?, updated_at = ? WHERE id = ?", agent, now, taskID); err != nil {
		return err
	}
	if err := insertLifecycleEvent(ctx, tx, planID, taskID, "task.assigned", map[string]string{"assigned_to": agent}, now); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *Repository) SetTaskResult(ctx context.Context, taskID, result, agent, actor string) error {
	tx, err := r.store.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	var planID, assignedTo string
	err = tx.QueryRowContext(ctx, "SELECT plan_id, assigned_to FROM tasks WHERE id = ?", taskID).Scan(&planID, &assignedTo)
	if errors.Is(err, sql.ErrNoRows) {
		return planapp.ErrNotFound
	}
	if err != nil {
		return err
	}
	if err := authorizeWorker(assignedTo, agent); err != nil {
		return err
	}
	now := time.Now().UTC()
	if _, err := tx.ExecContext(ctx, "UPDATE tasks SET result = ?, updated_at = ? WHERE id = ?", result, now, taskID); err != nil {
		return err
	}
	if err := insertAggregateEvent(ctx, tx, planID, taskID, "task.result_updated", map[string]any{"agent_id": agent, "actor": actor}, now); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *Repository) TransitionTask(ctx context.Context, taskID, agent string, status task.Status, actor string) error {
	tx, err := r.store.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	var from task.Status
	var assignedTo, planID string
	err = tx.QueryRowContext(ctx, "SELECT status, assigned_to, plan_id FROM tasks WHERE id = ?", taskID).Scan(&from, &assignedTo, &planID)
	if errors.Is(err, sql.ErrNoRows) {
		return planapp.ErrNotFound
	}
	if err != nil {
		return err
	}
	if err := authorizeWorker(assignedTo, agent); err != nil {
		return err
	}
	if err := task.Transition(from, status); err != nil {
		return planapp.Conflictf("%v", err)
	}
	if status == task.Ready {
		var incomplete int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM task_dependencies d JOIN tasks dependency ON dependency.id = d.depends_on_task_id WHERE d.task_id = ? AND dependency.status <> ?`, taskID, task.Completed).Scan(&incomplete); err != nil {
			return err
		}
		if err := task.ValidateReady(incomplete); err != nil {
			return planapp.Conflictf("%v", err)
		}
	}
	now := time.Now().UTC()
	var completedAt any
	if status == task.Completed {
		completedAt = now
	}
	if _, err := tx.ExecContext(ctx, "UPDATE tasks SET status = ?, updated_at = ?, completed_at = ? WHERE id = ?", status, now, completedAt, taskID); err != nil {
		return err
	}
	if err := insertLifecycleEvent(ctx, tx, planID, taskID, task.EventType(from, status), map[string]string{"from": string(from), "to": string(status)}, now); err != nil {
		return err
	}
	if status == task.Completed {
		var remaining int
		if err := tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM tasks WHERE plan_id = ? AND status <> ?", planID, task.Completed).Scan(&remaining); err != nil {
			return err
		}
		if remaining == 0 {
			if _, err := tx.ExecContext(ctx, "UPDATE plans SET status = ?, updated_at = ? WHERE id = ? AND status = ?", domainplan.Completed, now, planID, domainplan.Active); err != nil {
				return err
			}
		}
	}
	return tx.Commit()
}

func authorizeWorker(assignedTo, worker string) error {
	if err := task.AuthorizeWorker(assignedTo, worker); err != nil {
		return planapp.Forbiddenf("%v", err)
	}
	return nil
}
