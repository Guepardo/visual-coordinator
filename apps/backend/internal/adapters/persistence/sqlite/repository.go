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
	"github.com/visual-coordinator/backend/internal/domain/task"
)

type Repository struct{ store *Store }

func NewRepository(store *Store) *Repository { return &Repository{store: store} }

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
		LIMIT ?`, task.Running, limit)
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

func parseStoredTime(value string) (time.Time, error) {
	for _, layout := range []string{
		time.RFC3339Nano,
		"2006-01-02 15:04:05.999999999 -0700 MST",
		"2006-01-02 15:04:05 -0700 MST",
	} {
		if parsed, err := time.Parse(layout, value); err == nil {
			return parsed, nil
		}
	}
	return time.Time{}, fmt.Errorf("unsupported timestamp format %q", value)
}

func (r *Repository) GetPlan(ctx context.Context, planID string) (planapp.Aggregate, error) {
	result := planapp.Aggregate{
		Tasks:        make([]planapp.Task, 0),
		Dependencies: make([]planapp.Dependency, 0),
		Events:       make([]planapp.Event, 0),
	}
	if err := r.store.db.QueryRowContext(ctx, "SELECT id, title, description, status, created_at, updated_at FROM plans WHERE id = ?", planID).
		Scan(&result.Plan.ID, &result.Plan.Title, &result.Plan.Description, &result.Plan.Status, &result.Plan.CreatedAt, &result.Plan.UpdatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return result, planapp.ErrNotFound
		}
		return result, err
	}
	rows, err := r.store.db.QueryContext(ctx, `SELECT id, plan_id, title, spec, result, assigned_to, status, position, created_at, updated_at, completed_at FROM tasks WHERE plan_id = ? ORDER BY position, created_at, id`, planID)
	if err != nil {
		return result, err
	}
	for rows.Next() {
		var item planapp.Task
		if err := rows.Scan(&item.ID, &item.PlanID, &item.Title, &item.Spec, &item.Result, &item.AssignedTo, &item.Status, &item.Position, &item.CreatedAt, &item.UpdatedAt, &item.CompletedAt); err != nil {
			rows.Close()
			return result, err
		}
		result.Tasks = append(result.Tasks, item)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return result, err
	}
	rows.Close()
	depRows, err := r.store.db.QueryContext(ctx, `SELECT task_id, depends_on_task_id, created_at FROM task_dependencies WHERE task_id IN (SELECT id FROM tasks WHERE plan_id = ?) ORDER BY created_at, task_id`, planID)
	if err != nil {
		return result, err
	}
	for depRows.Next() {
		var item planapp.Dependency
		if err := depRows.Scan(&item.TaskID, &item.DependsOnTaskID, &item.CreatedAt); err != nil {
			depRows.Close()
			return result, err
		}
		result.Dependencies = append(result.Dependencies, item)
	}
	if err := depRows.Err(); err != nil {
		depRows.Close()
		return result, err
	}
	depRows.Close()
	eventRows, err := r.store.db.QueryContext(ctx, `SELECT id, plan_id, COALESCE(task_id, ''), type, payload, created_at FROM events WHERE plan_id = ? ORDER BY created_at, id`, planID)
	if err != nil {
		return result, err
	}
	for eventRows.Next() {
		var item planapp.Event
		var payload string
		if err := eventRows.Scan(&item.ID, &item.PlanID, &item.TaskID, &item.Type, &payload, &item.CreatedAt); err != nil {
			eventRows.Close()
			return result, err
		}
		if err := json.Unmarshal([]byte(payload), &item.Payload); err != nil {
			eventRows.Close()
			return result, fmt.Errorf("decode event payload: %w", err)
		}
		result.Events = append(result.Events, item)
	}
	eventRows.Close()
	return result, eventRows.Err()
}

func (r *Repository) GetTaskDetail(ctx context.Context, planID, taskID string) (planapp.TaskDetail, error) {
	result := planapp.TaskDetail{
		Dependencies: make([]planapp.TaskSummary, 0),
		Dependents:   make([]planapp.TaskSummary, 0),
		Logs:         make([]planapp.TaskLog, 0),
		Events:       make([]planapp.TaskEvent, 0),
	}
	var planTitle string
	if err := r.store.db.QueryRowContext(ctx, `
		SELECT tasks.id, tasks.plan_id, tasks.title, tasks.spec, tasks.result, tasks.assigned_to,
		       tasks.status, tasks.position, tasks.created_at, tasks.updated_at, tasks.completed_at,
		       plans.id, plans.title
		FROM tasks JOIN plans ON plans.id = tasks.plan_id
		WHERE tasks.id = ? AND tasks.plan_id = ?`, taskID, planID).Scan(
		&result.Task.ID, &result.Task.PlanID, &result.Task.Title, &result.Task.Spec,
		&result.Task.Result, &result.Task.AssignedTo, &result.Task.Status, &result.Task.Position,
		&result.Task.CreatedAt, &result.Task.UpdatedAt, &result.Task.CompletedAt,
		&result.Plan.ID, &planTitle,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return result, planapp.ErrNotFound
		}
		return result, err
	}
	result.Plan.Title = planTitle
	return r.loadTaskDetail(ctx, taskID, result)
}

func (r *Repository) GetTask(ctx context.Context, taskID string) (planapp.TaskDetail, error) {
	result := planapp.TaskDetail{
		Dependencies: make([]planapp.TaskSummary, 0),
		Dependents:   make([]planapp.TaskSummary, 0),
		Logs:         make([]planapp.TaskLog, 0),
		Events:       make([]planapp.TaskEvent, 0),
	}
	var planTitle string
	if err := r.store.db.QueryRowContext(ctx, `
		SELECT tasks.id, tasks.plan_id, tasks.title, tasks.spec, tasks.result, tasks.assigned_to,
		       tasks.status, tasks.position, tasks.created_at, tasks.updated_at, tasks.completed_at,
		       plans.id, plans.title
		FROM tasks JOIN plans ON plans.id = tasks.plan_id
		WHERE tasks.id = ?`, taskID).Scan(
		&result.Task.ID, &result.Task.PlanID, &result.Task.Title, &result.Task.Spec,
		&result.Task.Result, &result.Task.AssignedTo, &result.Task.Status, &result.Task.Position,
		&result.Task.CreatedAt, &result.Task.UpdatedAt, &result.Task.CompletedAt,
		&result.Plan.ID, &planTitle,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return result, planapp.ErrNotFound
		}
		return result, err
	}
	result.Plan.Title = planTitle
	return r.loadTaskDetail(ctx, taskID, result)
}

func (r *Repository) loadTaskDetail(ctx context.Context, taskID string, result planapp.TaskDetail) (planapp.TaskDetail, error) {

	readSummaries := func(query string) ([]planapp.TaskSummary, error) {
		rows, err := r.store.db.QueryContext(ctx, query, taskID)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		items := make([]planapp.TaskSummary, 0)
		for rows.Next() {
			var item planapp.TaskSummary
			if err := rows.Scan(&item.ID, &item.Title, &item.Status, &item.AssignedTo); err != nil {
				return nil, err
			}
			items = append(items, item)
		}
		return items, rows.Err()
	}
	var err error
	if result.Dependencies, err = readSummaries(`
		SELECT dependency.id, dependency.title, dependency.status, dependency.assigned_to
		FROM task_dependencies
		JOIN tasks dependency ON dependency.id = task_dependencies.depends_on_task_id
		WHERE task_dependencies.task_id = ?
		ORDER BY dependency.position, dependency.created_at, dependency.id`); err != nil {
		return result, err
	}
	if result.Dependents, err = readSummaries(`
		SELECT dependent.id, dependent.title, dependent.status, dependent.assigned_to
		FROM task_dependencies
		JOIN tasks dependent ON dependent.id = task_dependencies.task_id
		WHERE task_dependencies.depends_on_task_id = ?
		ORDER BY dependent.position, dependent.created_at, dependent.id`); err != nil {
		return result, err
	}

	logRows, err := r.store.db.QueryContext(ctx, `
		SELECT id, task_id, level, message, agent_id, metadata, created_at
		FROM task_logs WHERE task_id = ? ORDER BY created_at, id`, taskID)
	if err != nil {
		return result, err
	}
	for logRows.Next() {
		var item planapp.TaskLog
		var metadata string
		if err := logRows.Scan(&item.ID, &item.TaskID, &item.Level, &item.Message, &item.AgentID, &metadata, &item.CreatedAt); err != nil {
			logRows.Close()
			return result, err
		}
		if err := json.Unmarshal([]byte(metadata), &item.Metadata); err != nil {
			logRows.Close()
			return result, fmt.Errorf("decode task log metadata: %w", err)
		}
		result.Logs = append(result.Logs, item)
	}
	if err := logRows.Err(); err != nil {
		logRows.Close()
		return result, err
	}
	logRows.Close()

	eventRows, err := r.store.db.QueryContext(ctx, `
		SELECT id, task_id, type, payload, created_at
		FROM task_events WHERE task_id = ? ORDER BY created_at, id`, taskID)
	if err != nil {
		return result, err
	}
	for eventRows.Next() {
		var item planapp.TaskEvent
		var payload string
		if err := eventRows.Scan(&item.ID, &item.TaskID, &item.Type, &payload, &item.CreatedAt); err != nil {
			eventRows.Close()
			return result, err
		}
		if err := json.Unmarshal([]byte(payload), &item.Payload); err != nil {
			eventRows.Close()
			return result, fmt.Errorf("decode task event payload: %w", err)
		}
		result.Events = append(result.Events, item)
	}
	return result, eventRows.Err()
}

func (r *Repository) CreatePlan(ctx context.Context, title, description, actor string) (planapp.Plan, error) {
	item, err := r.store.CreatePlan(ctx, title, description)
	if err != nil {
		return planapp.Plan{}, err
	}
	if err := r.recordPlanEvent(ctx, item.ID, "", "plan.created", map[string]any{"actor": actor}, item.CreatedAt); err != nil {
		return planapp.Plan{}, err
	}
	return toAppPlan(item), nil
}

func (r *Repository) CreateTask(ctx context.Context, planID, title, spec string, position int, actor string) (planapp.Task, error) {
	item, err := r.store.CreateTask(ctx, planID, title, spec, position)
	if err != nil {
		return planapp.Task{}, err
	}
	return toAppTask(item), nil
}

func (r *Repository) AddDependency(ctx context.Context, taskID, dependsOnID, actor string) (planapp.Dependency, error) {
	if err := r.store.AddDependency(ctx, taskID, dependsOnID); err != nil {
		return planapp.Dependency{}, err
	}
	var planID string
	if err := r.store.db.QueryRowContext(ctx, "SELECT plan_id FROM tasks WHERE id = ?", taskID).Scan(&planID); err != nil {
		return planapp.Dependency{}, err
	}
	now := time.Now().UTC()
	if err := r.recordPlanEvent(ctx, planID, taskID, "task.dependency_added", map[string]any{"depends_on_task_id": dependsOnID, "actor": actor}, now); err != nil {
		return planapp.Dependency{}, err
	}
	return planapp.Dependency{TaskID: taskID, DependsOnTaskID: dependsOnID, CreatedAt: now}, nil
}

func (r *Repository) RemoveDependency(ctx context.Context, taskID, dependsOnID, actor string) error {
	result, err := r.store.db.ExecContext(ctx, "DELETE FROM task_dependencies WHERE task_id = ? AND depends_on_task_id = ?", taskID, dependsOnID)
	if err != nil {
		return err
	}
	if count, _ := result.RowsAffected(); count == 0 {
		return planapp.ErrNotFound
	}
	var planID string
	if err := r.store.db.QueryRowContext(ctx, "SELECT plan_id FROM tasks WHERE id = ?", taskID).Scan(&planID); err != nil {
		return err
	}
	return r.recordPlanEvent(ctx, planID, taskID, "task.dependency_removed", map[string]any{"depends_on_task_id": dependsOnID, "actor": actor}, time.Now().UTC())
}

func (r *Repository) AssignTask(ctx context.Context, taskID, agent, actor string) error {
	if err := r.store.AssignTask(ctx, taskID, agent); err != nil {
		return err
	}
	return nil
}

func (r *Repository) SetTaskResult(ctx context.Context, taskID, result, agent, actor string) error {
	if err := r.verifyAgent(ctx, taskID, agent); err != nil {
		return err
	}
	now := time.Now().UTC()
	if _, err := r.store.db.ExecContext(ctx, "UPDATE tasks SET result = ?, updated_at = ? WHERE id = ?", result, now, taskID); err != nil {
		return err
	}
	var planID string
	if err := r.store.db.QueryRowContext(ctx, "SELECT plan_id FROM tasks WHERE id = ?", taskID).Scan(&planID); err != nil {
		return err
	}
	return r.recordPlanEvent(ctx, planID, taskID, "task.result_updated", map[string]any{"agent_id": agent, "actor": actor}, now)
}

func (r *Repository) AddTaskLog(ctx context.Context, taskID, level, message, agent string, metadata map[string]any) error {
	if err := r.verifyAgent(ctx, taskID, agent); err != nil {
		return err
	}
	if metadata == nil {
		metadata = map[string]any{}
	}
	encoded, err := json.Marshal(metadata)
	if err != nil {
		return err
	}
	logID, err := id.New()
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	if _, err := r.store.db.ExecContext(ctx, "INSERT INTO task_logs (id, task_id, level, message, agent_id, metadata, created_at) VALUES (?, ?, ?, ?, ?, ?, ?)", logID, taskID, level, message, agent, encoded, now); err != nil {
		return err
	}
	var planID string
	if err := r.store.db.QueryRowContext(ctx, "SELECT plan_id FROM tasks WHERE id = ?", taskID).Scan(&planID); err != nil {
		return err
	}
	return r.recordPlanEvent(ctx, planID, taskID, "task.log", map[string]any{"level": level, "message": message, "agent_id": agent, "metadata": metadata}, now)
}

func (r *Repository) TransitionPlan(ctx context.Context, planID string, status plan.Status, actor string) error {
	if err := r.store.TransitionPlan(ctx, planID, status); err != nil {
		return err
	}
	return r.recordPlanEvent(ctx, planID, "", "plan.status_changed", map[string]any{"to": status, "actor": actor}, time.Now().UTC())
}

func (r *Repository) TransitionTask(ctx context.Context, taskID, agent string, status task.Status, actor string) error {
	return r.store.TransitionTask(ctx, taskID, agent, status)
}

func (r *Repository) verifyAgent(ctx context.Context, taskID, agent string) error {
	var assigned string
	if err := r.store.db.QueryRowContext(ctx, "SELECT assigned_to FROM tasks WHERE id = ?", taskID).Scan(&assigned); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return planapp.ErrNotFound
		}
		return err
	}
	if assigned != "" && assigned != agent {
		return errors.New("only the assigned worker can update this task")
	}
	return nil
}

func (r *Repository) recordPlanEvent(ctx context.Context, planID, taskID, eventType string, payload map[string]any, now time.Time) error {
	encoded, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	eventID, err := id.New()
	if err != nil {
		return err
	}
	_, err = r.store.db.ExecContext(ctx, "INSERT INTO events (id, plan_id, task_id, type, payload, created_at) VALUES (?, ?, NULLIF(?, ''), ?, ?, ?)", eventID, planID, taskID, eventType, encoded, now)
	return err
}

func toAppPlan(item Plan) planapp.Plan {
	return planapp.Plan{ID: item.ID, Title: item.Title, Description: item.Description, Status: item.Status, CreatedAt: item.CreatedAt, UpdatedAt: item.UpdatedAt}
}
func toAppTask(item Task) planapp.Task {
	return planapp.Task{ID: item.ID, PlanID: item.PlanID, Title: item.Title, Spec: item.Spec, Result: item.Result, AssignedTo: item.AssignedTo, Status: item.Status, Position: item.Position, CreatedAt: item.CreatedAt, UpdatedAt: item.UpdatedAt, CompletedAt: item.CompletedAt}
}
