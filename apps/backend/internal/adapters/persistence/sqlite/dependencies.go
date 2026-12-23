package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	planapp "github.com/visual-coordinator/backend/internal/application/plan"
)

func (r *Repository) AddDependency(ctx context.Context, taskID, dependsOnID, actor string) (planapp.Dependency, error) {
	tx, err := r.store.db.BeginTx(ctx, nil)
	if err != nil {
		return planapp.Dependency{}, err
	}
	defer func() { _ = tx.Rollback() }()
	var taskPlan, dependencyPlan string
	err = tx.QueryRowContext(ctx, "SELECT plan_id FROM tasks WHERE id = ?", taskID).Scan(&taskPlan)
	if isNoRows(err) {
		return planapp.Dependency{}, planapp.ErrNotFound
	}
	if err != nil {
		return planapp.Dependency{}, err
	}
	err = tx.QueryRowContext(ctx, "SELECT plan_id FROM tasks WHERE id = ?", dependsOnID).Scan(&dependencyPlan)
	if isNoRows(err) {
		return planapp.Dependency{}, fmt.Errorf("%w: dependency task %q not found", planapp.ErrNotFound, dependsOnID)
	}
	if err != nil {
		return planapp.Dependency{}, err
	}
	if taskPlan != dependencyPlan {
		return planapp.Dependency{}, planapp.Conflictf("task dependencies must belong to the same plan")
	}
	var exists int
	if err := tx.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM task_dependencies WHERE task_id = ? AND depends_on_task_id = ?)", taskID, dependsOnID).Scan(&exists); err != nil {
		return planapp.Dependency{}, err
	}
	if exists == 1 {
		return planapp.Dependency{}, planapp.Conflictf("task dependency already exists")
	}
	cycle, err := dependencyPathExists(ctx, tx, dependsOnID, taskID)
	if err != nil {
		return planapp.Dependency{}, err
	}
	if cycle {
		return planapp.Dependency{}, planapp.Conflictf("task dependency would create a cycle")
	}
	now := time.Now().UTC()
	if _, err := tx.ExecContext(ctx, "INSERT INTO task_dependencies (task_id, depends_on_task_id, created_at) VALUES (?, ?, ?)", taskID, dependsOnID, now); err != nil {
		return planapp.Dependency{}, fmt.Errorf("create task dependency: %w", err)
	}
	if err := insertAggregateEvent(ctx, tx, taskPlan, taskID, "task.dependency_added", map[string]any{"depends_on_task_id": dependsOnID, "actor": actor}, now); err != nil {
		return planapp.Dependency{}, err
	}
	if err := tx.Commit(); err != nil {
		return planapp.Dependency{}, err
	}
	return planapp.Dependency{TaskID: taskID, DependsOnTaskID: dependsOnID, CreatedAt: now}, nil
}

func (r *Repository) RemoveDependency(ctx context.Context, taskID, dependsOnID, actor string) error {
	tx, err := r.store.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	result, err := tx.ExecContext(ctx, "DELETE FROM task_dependencies WHERE task_id = ? AND depends_on_task_id = ?", taskID, dependsOnID)
	if err != nil {
		return err
	}
	if count, _ := result.RowsAffected(); count == 0 {
		return planapp.ErrNotFound
	}
	var planID string
	err = tx.QueryRowContext(ctx, "SELECT plan_id FROM tasks WHERE id = ?", taskID).Scan(&planID)
	if isNoRows(err) {
		return planapp.ErrNotFound
	}
	if err != nil {
		return err
	}
	if err := insertAggregateEvent(ctx, tx, planID, taskID, "task.dependency_removed", map[string]any{"depends_on_task_id": dependsOnID, "actor": actor}, time.Now().UTC()); err != nil {
		return err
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

func isNoRows(err error) bool { return errors.Is(err, sql.ErrNoRows) }
