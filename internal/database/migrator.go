package database

import (
	"context"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"fmt"
	"io/fs"
	"log"
	"path/filepath"
	"sort"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed migrations/*.up.sql
var embeddedMigrationsFS embed.FS

const migrationAdvisoryLockID int64 = 728391045

// Migration represents a single embedded SQL migration file.
type Migration struct {
	Version  string
	Checksum string
	SQL      string
}

// loadEmbeddedMigrations reads and sorts all *.up.sql files from the provided filesystem.
func loadEmbeddedMigrations(fsys fs.FS) ([]Migration, error) {
	entries, err := fs.ReadDir(fsys, "migrations")
	if err != nil {
		return nil, fmt.Errorf("read embedded migrations dir: %w", err)
	}

	var migrations []Migration
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".up.sql") {
			continue
		}

		content, err := fs.ReadFile(fsys, filepath.ToSlash(filepath.Join("migrations", entry.Name())))
		if err != nil {
			return nil, fmt.Errorf("read migration %s: %w", entry.Name(), err)
		}

		sum := sha256.Sum256(content)
		migrations = append(migrations, Migration{
			Version:  strings.TrimSuffix(entry.Name(), ".up.sql"),
			Checksum: hex.EncodeToString(sum[:]),
			SQL:      string(content),
		})
	}

	sort.Slice(migrations, func(i, j int) bool {
		return migrations[i].Version < migrations[j].Version
	})

	return migrations, nil
}

// Migrate applies all pending versioned SQL migrations inside a single transaction
// protected by a transaction-scoped PostgreSQL advisory lock (compatible with PgBouncer)
// and tracked in schema_migrations.
func Migrate(ctx context.Context, pool *pgxpool.Pool) error {
	if pool == nil {
		return fmt.Errorf("database pool is nil")
	}

	migrations, err := loadEmbeddedMigrations(embeddedMigrationsFS)
	if err != nil {
		return err
	}

	tx, err := pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin migration transaction: %w", err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock($1)", migrationAdvisoryLockID); err != nil {
		return fmt.Errorf("acquire migration advisory lock: %w", err)
	}

	const createTrackingTableSQL = `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version VARCHAR(255) PRIMARY KEY,
			checksum VARCHAR(64) NOT NULL,
			applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);`
	if _, err := tx.Exec(ctx, createTrackingTableSQL); err != nil {
		return fmt.Errorf("ensure schema_migrations table: %w", err)
	}

	applied := make(map[string]string)
	rows, err := tx.Query(ctx, "SELECT version, checksum FROM schema_migrations")
	if err != nil {
		return fmt.Errorf("query applied migrations: %w", err)
	}
	for rows.Next() {
		var version, checksum string
		if scanErr := rows.Scan(&version, &checksum); scanErr != nil {
			rows.Close()
			return fmt.Errorf("scan applied migration: %w", scanErr)
		}
		applied[version] = checksum
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return fmt.Errorf("iterate applied migrations: %w", err)
	}
	rows.Close()

	appliedCount := 0
	for _, m := range migrations {
		if existingChecksum, ok := applied[m.Version]; ok {
			if existingChecksum != m.Checksum {
				return fmt.Errorf("checksum mismatch for already-applied migration %s (db=%s, file=%s): refusing to modify applied migration", m.Version, existingChecksum, m.Checksum)
			}
			continue
		}

		if _, err := tx.Exec(ctx, m.SQL); err != nil {
			return fmt.Errorf("execute migration %s: %w", m.Version, err)
		}

		if _, err := tx.Exec(ctx, "INSERT INTO schema_migrations (version, checksum) VALUES ($1, $2)", m.Version, m.Checksum); err != nil {
			return fmt.Errorf("record migration %s: %w", m.Version, err)
		}

		log.Printf("[DB MIGRATION] Applied %s", m.Version)
		appliedCount++
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit migrations: %w", err)
	}

	if appliedCount == 0 {
		log.Println("[DB MIGRATION] Schema is up to date (0 pending migrations).")
	} else {
		log.Printf("[DB MIGRATION] Successfully applied %d migration(s).", appliedCount)
	}

	return nil
}
