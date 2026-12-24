package sqlite

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
	"time"

	_ "modernc.org/sqlite"
)

func prepareDatabase(t *testing.T, setup string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "backend.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(setup); err != nil {
		db.Close()
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestMigrationErrors(t *testing.T) {
	ctx := context.Background()

	t.Run("apply migration", func(t *testing.T) {
		path := prepareDatabase(t, "CREATE TABLE plans (id TEXT PRIMARY KEY)")
		if store, err := Open(ctx, path); err == nil {
			_ = store.Close()
			t.Fatal("expected migration apply error")
		}
	})

	t.Run("read migration version", func(t *testing.T) {
		path := prepareDatabase(t, "CREATE TABLE schema_migrations (applied_at DATETIME NOT NULL)")
		if store, err := Open(ctx, path); err == nil {
			_ = store.Close()
			t.Fatal("expected migration version query error")
		}
	})

	t.Run("record migration", func(t *testing.T) {
		path := prepareDatabase(t, `
			CREATE TABLE schema_migrations (version INTEGER PRIMARY KEY, applied_at DATETIME NOT NULL);
			CREATE TRIGGER fail_migration_insert BEFORE INSERT ON schema_migrations
			BEGIN SELECT RAISE(ABORT, 'fail'); END;
		`)
		if store, err := Open(ctx, path); err == nil {
			_ = store.Close()
			t.Fatal("expected migration record error")
		}
	})

	t.Run("missing embedded migration", func(t *testing.T) {
		original := append([]migration(nil), migrationList...)
		migrationList = append(migrationList, migration{version: len(original) + 1, name: "missing"})
		t.Cleanup(func() { migrationList = original })
		store, err := Open(ctx, ":memory:")
		if err == nil {
			_ = store.Close()
			t.Fatal("expected missing migration error")
		}
	})

	t.Run("create migration table", func(t *testing.T) {
		store, err := Open(ctx, ":memory:")
		if err != nil {
			t.Fatal(err)
		}
		if err := store.Close(); err != nil {
			t.Fatal(err)
		}
		if err := store.migrate(ctx); err == nil {
			t.Fatal("expected closed database migration error")
		}
	})
}

func TestMigration003UpgradePreservesExistingDataAndCreatesPlanningSchema(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "backend.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, "PRAGMA foreign_keys = ON"); err != nil {
		db.Close()
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `CREATE TABLE schema_migrations (
		version INTEGER PRIMARY KEY,
		applied_at DATETIME NOT NULL
	)`); err != nil {
		db.Close()
		t.Fatal(err)
	}
	for _, item := range []struct {
		version int
		file    string
	}{
		{version: 1, file: "migrations/001_initial.sql"},
		{version: 2, file: "migrations/002_events_and_logs.sql"},
	} {
		script, err := migrationsFS.ReadFile(item.file)
		if err != nil {
			db.Close()
			t.Fatal(err)
		}
		if _, err := db.ExecContext(ctx, string(script)); err != nil {
			db.Close()
			t.Fatal(err)
		}
		if _, err := db.ExecContext(ctx, "INSERT INTO schema_migrations (version, applied_at) VALUES (?, ?)", item.version, time.Now().UTC()); err != nil {
			db.Close()
			t.Fatal(err)
		}
	}
	now := time.Now().UTC()
	if _, err := db.ExecContext(ctx, "INSERT INTO plans (id, title, description, status, created_at, updated_at) VALUES ('plan-existing', 'Existing', 'kept', 'draft', ?, ?)", now, now); err != nil {
		db.Close()
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, "INSERT INTO tasks (id, plan_id, title, status, position, created_at, updated_at) VALUES ('task-existing', 'plan-existing', 'Task', 'pending', 0, ?, ?)", now, now); err != nil {
		db.Close()
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, "INSERT INTO events (id, plan_id, type, payload, created_at) VALUES ('event-existing', 'plan-existing', 'plan.created', '{}', ?)", now); err != nil {
		db.Close()
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	store, err := Open(ctx, path)
	if err != nil {
		t.Fatalf("upgrade from version 2 failed: %v", err)
	}
	defer store.Close()

	var versions int
	if err := store.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM schema_migrations").Scan(&versions); err != nil {
		t.Fatal(err)
	}
	if versions != len(migrationList) {
		t.Fatalf("expected %d applied migrations, got %d", len(migrationList), versions)
	}
	repository := NewRepository(store)
	aggregate, err := repository.GetPlan(ctx, "plan-existing")
	if err != nil {
		t.Fatal(err)
	}
	if aggregate.Plan.Title != "Existing" || len(aggregate.Tasks) != 1 || aggregate.Tasks[0].ID != "task-existing" ||
		len(aggregate.Events) != 1 || aggregate.Events[0].ID != "event-existing" {
		t.Fatalf("existing data was not preserved: %+v", aggregate)
	}

	for _, table := range []string{"plan_documents", "plan_sections", "plan_feedback"} {
		var exists int
		if err := store.db.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM sqlite_master WHERE type = 'table' AND name = ?)", table).Scan(&exists); err != nil {
			t.Fatal(err)
		}
		if exists != 1 {
			t.Fatalf("expected table %s", table)
		}
	}
	for _, index := range []string{"plan_sections_plan_position_idx", "plan_feedback_plan_status_created_idx", "plan_feedback_batch_idx"} {
		var exists int
		if err := store.db.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM sqlite_master WHERE type = 'index' AND name = ?)", index).Scan(&exists); err != nil {
			t.Fatal(err)
		}
		if exists != 1 {
			t.Fatalf("expected index %s", index)
		}
	}

	if _, err := store.db.ExecContext(ctx, "INSERT INTO plan_documents (plan_id, revision, updated_by, created_at, updated_at) VALUES ('plan-existing', 1, 'actor', ?, ?)", now, now); err != nil {
		t.Fatal(err)
	}
	if _, err := store.db.ExecContext(ctx, "INSERT INTO plan_sections (id, plan_id, position, level, heading, body_markdown, created_at, updated_at) VALUES ('sec-1', 'plan-existing', 0, 1, 'H', 'B', ?, ?)", now, now); err != nil {
		t.Fatal(err)
	}
	if _, err := store.db.ExecContext(ctx, "INSERT INTO plan_sections (id, plan_id, position, level, created_at, updated_at) VALUES ('sec-dup', 'plan-existing', 0, 1, ?, ?)", now, now); err == nil {
		t.Fatal("expected duplicate plan position constraint failure")
	}
	if _, err := store.db.ExecContext(ctx, "INSERT INTO plan_sections (id, plan_id, position, level, created_at, updated_at) VALUES ('sec-bad-level', 'plan-existing', 1, 7, ?, ?)", now, now); err == nil {
		t.Fatal("expected invalid level constraint failure")
	}
	if _, err := store.db.ExecContext(ctx, "INSERT INTO plan_feedback (id, plan_id, batch_id, revision, section_id, comment, status, created_at) VALUES ('fb-1', 'plan-existing', 'batch-1', 1, 'sec-1', 'note', 'open', ?)", now); err != nil {
		t.Fatal(err)
	}
	if _, err := store.db.ExecContext(ctx, "INSERT INTO plan_feedback (id, plan_id, batch_id, revision, comment, status, created_at) VALUES ('fb-bad', 'plan-existing', 'batch-2', 1, 'note', 'bogus', ?)", now); err == nil {
		t.Fatal("expected invalid feedback status constraint failure")
	}

	if _, err := store.db.ExecContext(ctx, "DELETE FROM plans WHERE id = 'plan-existing'"); err != nil {
		t.Fatal(err)
	}
	for _, table := range []string{"plan_documents", "plan_sections", "plan_feedback", "tasks", "events"} {
		var count int
		if err := store.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM "+table).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != 0 {
			t.Fatalf("expected cascade delete to clear %s, got %d rows", table, count)
		}
	}
}
