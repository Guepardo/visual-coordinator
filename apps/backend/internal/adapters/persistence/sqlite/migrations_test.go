package sqlite

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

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
