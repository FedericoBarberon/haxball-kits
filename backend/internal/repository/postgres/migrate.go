package postgres

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"sort"
	"strconv"
	"strings"
)

//go:embed migrations/*.sql
var migrationFiles embed.FS

const migrationLockID int64 = 723841905237

// Migrate applies embedded, versioned PostgreSQL migrations transactionally.
func Migrate(ctx context.Context, db *sql.DB) error {
	entries, err := fs.ReadDir(migrationFiles, "migrations")
	if err != nil {
		return fmt.Errorf("read embedded migrations: %w", err)
	}

	migrations, err := loadMigrations(entries)
	if err != nil {
		return err
	}

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin migration transaction: %w", err)
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock($1)", migrationLockID); err != nil {
		return fmt.Errorf("lock database migrations: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version INTEGER PRIMARY KEY,
			name TEXT NOT NULL,
			applied_at TIMESTAMPTZ NOT NULL DEFAULT now()
		)`); err != nil {
		return fmt.Errorf("create schema migrations table: %w", err)
	}

	var appliedCount, maxAppliedVersion int
	if err := tx.QueryRowContext(ctx, `
		SELECT COUNT(*), COALESCE(MAX(version), 0)
		FROM schema_migrations`).Scan(&appliedCount, &maxAppliedVersion); err != nil {
		return fmt.Errorf("inspect applied migrations: %w", err)
	}
	if maxAppliedVersion > len(migrations) || appliedCount != maxAppliedVersion {
		return fmt.Errorf("database migration history is not a prefix of the embedded migrations")
	}

	for _, migration := range migrations {
		var appliedName string
		err := tx.QueryRowContext(ctx,
			"SELECT name FROM schema_migrations WHERE version = $1", migration.version,
		).Scan(&appliedName)
		switch {
		case err == nil:
			if appliedName != migration.name {
				return fmt.Errorf("migration version %d is already recorded as %q, not %q", migration.version, appliedName, migration.name)
			}
			continue
		case errors.Is(err, sql.ErrNoRows):
		case err != nil:
			return fmt.Errorf("check migration %d: %w", migration.version, err)
		}

		if _, err := tx.ExecContext(ctx, migration.sql); err != nil {
			return fmt.Errorf("apply migration %s: %w", migration.name, err)
		}
		if _, err := tx.ExecContext(ctx,
			"INSERT INTO schema_migrations (version, name) VALUES ($1, $2)", migration.version, migration.name,
		); err != nil {
			return fmt.Errorf("record migration %s: %w", migration.name, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit database migrations: %w", err)
	}
	return nil
}

type migration struct {
	version int
	name    string
	sql     string
}

func loadMigrations(entries []fs.DirEntry) ([]migration, error) {
	migrations := make([]migration, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || path.Ext(entry.Name()) != ".sql" {
			continue
		}

		name := entry.Name()
		versionText, _, ok := strings.Cut(name, "_")
		if !ok {
			return nil, fmt.Errorf("invalid migration filename %q: expected numeric prefix and underscore", name)
		}
		version, err := strconv.Atoi(versionText)
		if err != nil || version < 1 {
			return nil, fmt.Errorf("invalid migration version in filename %q", name)
		}

		content, err := migrationFiles.ReadFile(path.Join("migrations", name))
		if err != nil {
			return nil, fmt.Errorf("read migration %q: %w", name, err)
		}
		migrations = append(migrations, migration{
			version: version,
			name:    name,
			sql:     string(content),
		})
	}

	sort.Slice(migrations, func(i, j int) bool {
		return migrations[i].version < migrations[j].version
	})
	for i, migration := range migrations {
		wantVersion := i + 1
		if migration.version != wantVersion {
			return nil, fmt.Errorf("migration version sequence has %d, want %d", migration.version, wantVersion)
		}
	}
	return migrations, nil
}
