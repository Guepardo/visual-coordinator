package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/visual-coordinator/backend/internal/domain/id"
)

func newEventID() (string, error) { return id.New() }

func insertLifecycleEvent(ctx context.Context, tx *sql.Tx, planID, taskID, eventType string, payload any, now time.Time) error {
	encoded, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("encode task event: %w", err)
	}
	eventID, err := newEventID()
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "INSERT INTO task_events (id, task_id, type, payload, created_at) VALUES (?, ?, ?, ?, ?)", eventID, taskID, eventType, encoded, now); err != nil {
		return fmt.Errorf("create task event: %w", err)
	}
	aggregateEventID, err := newEventID()
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "INSERT INTO events (id, plan_id, task_id, type, payload, created_at) VALUES (?, ?, ?, ?, ?, ?)", aggregateEventID, planID, taskID, eventType, encoded, now); err != nil {
		return fmt.Errorf("create aggregate event: %w", err)
	}
	return nil
}

func insertAggregateEvent(ctx context.Context, tx *sql.Tx, planID, taskID, eventType string, payload any, now time.Time) error {
	encoded, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("encode aggregate event: %w", err)
	}
	eventID, err := newEventID()
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "INSERT INTO events (id, plan_id, task_id, type, payload, created_at) VALUES (?, ?, NULLIF(?, ''), ?, ?, ?)", eventID, planID, taskID, eventType, encoded, now); err != nil {
		return fmt.Errorf("create aggregate event: %w", err)
	}
	return nil
}
