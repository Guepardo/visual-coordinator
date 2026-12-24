package sqlite

import (
	"context"
	"embed"
	"fmt"
	"time"
)

// migrations contains the versioned schema used by the backend.
//
//go:embed migrations/*.sql
var migrationsFS embed.FS

type migration struct {
	version int
	name    string
}

// migrationList is ordered by version so new migrations only need a new entry
// here and a matching SQL file.
var migrationList = []migration{
	{version: 1, name: "initial"},
	{version: 2, name: "events_and_logs"},
	{version: 3, name: "planning_workflow"},
}

func (s *Store) migrate(ctx context.Context) error {
	if _, err := s.db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (
		version INTEGER PRIMARY KEY,
		applied_at DATETIME NOT NULL
	)`); err != nil {
		return fmt.Errorf("create migration table: %w", err)
	}
	for _, item := range migrationList {
		var applied bool
		if err := s.db.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM schema_migrations WHERE version = ?)", item.version).Scan(&applied); err != nil {
			return fmt.Errorf("read migration version: %w", err)
		}
		if applied {
			continue
		}
		name := fmt.Sprintf("migrations/%03d_%s.sql", item.version, item.name)
		script, err := migrationsFS.ReadFile(name)
		if err != nil {
			return fmt.Errorf("read migration %d: %w", item.version, err)
		}
		tx, err := s.db.BeginTx(ctx, nil)
		if err != nil {
			return fmt.Errorf("begin migration %d: %w", item.version, err)
		}
		if _, err := tx.ExecContext(ctx, string(script)); err != nil {
			tx.Rollback()
			return fmt.Errorf("apply migration %d: %w", item.version, err)
		}
		if _, err := tx.ExecContext(ctx, "INSERT INTO schema_migrations (version, applied_at) VALUES (?, ?)", item.version, time.Now().UTC()); err != nil {
			tx.Rollback()
			return fmt.Errorf("record migration %d: %w", item.version, err)
		}
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("commit migration %d: %w", item.version, err)
		}
	}
	return nil
}
