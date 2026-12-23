package sqlite

import (
	"context"
	"testing"
	"time"
)

func TestEventHelpersRejectUnencodablePayloads(t *testing.T) {
	ctx := context.Background()
	store, _ := newTestRepository(t)
	tx, err := store.db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	payload := map[string]any{"bad": make(chan int)}
	if err := insertAggregateEvent(ctx, tx, "plan", "", "test", payload, time.Now().UTC()); err == nil {
		t.Fatal("expected aggregate event encoding error")
	}
	if err := insertLifecycleEvent(ctx, tx, "plan", "task", "test", payload, time.Now().UTC()); err == nil {
		t.Fatal("expected lifecycle event encoding error")
	}
	_ = tx.Rollback()
}
