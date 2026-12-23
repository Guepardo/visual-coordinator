package sqlite

import (
	"context"
	"encoding/json"
	"time"

	planapp "github.com/visual-coordinator/backend/internal/application/plan"
)

func (r *Repository) AddTaskLog(ctx context.Context, taskID, level, message, agent string, metadata map[string]any) error {
	tx, err := r.store.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	var planID, assignedTo string
	err = tx.QueryRowContext(ctx, "SELECT plan_id, assigned_to FROM tasks WHERE id = ?", taskID).Scan(&planID, &assignedTo)
	if isNoRows(err) {
		return planapp.ErrNotFound
	}
	if err != nil {
		return err
	}
	if err := authorizeWorker(assignedTo, agent); err != nil {
		return err
	}
	if metadata == nil {
		metadata = map[string]any{}
	}
	encoded, err := json.Marshal(metadata)
	if err != nil {
		return err
	}
	logID, err := newEventID()
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	if _, err := tx.ExecContext(ctx, "INSERT INTO task_logs (id, task_id, level, message, agent_id, metadata, created_at) VALUES (?, ?, ?, ?, ?, ?, ?)", logID, taskID, level, message, agent, encoded, now); err != nil {
		return err
	}
	if err := insertAggregateEvent(ctx, tx, planID, taskID, "task.log", map[string]any{"level": level, "message": message, "agent_id": agent, "metadata": metadata}, now); err != nil {
		return err
	}
	return tx.Commit()
}
