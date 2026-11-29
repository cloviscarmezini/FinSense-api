package database

import (
	"strings"
	"testing"
)

func TestLoadEmbeddedMigrations(t *testing.T) {
	migrations, err := loadEmbeddedMigrations(embeddedMigrationsFS)
	if err != nil {
		t.Fatalf("failed to load embedded migrations: %v", err)
	}
	if len(migrations) < 2 {
		t.Fatalf("expected at least 2 migrations, got %d", len(migrations))
	}

	if migrations[0].Version != "000001_initial_schema" {
		t.Fatalf("expected first migration 000001_initial_schema, got %s", migrations[0].Version)
	}
	if migrations[1].Version != "000002_domain_extensions" {
		t.Fatalf("expected second migration 000002_domain_extensions, got %s", migrations[1].Version)
	}

	for _, m := range migrations {
		if len(m.Checksum) != 64 {
			t.Fatalf("expected 64-char sha256 checksum for %s, got %d", m.Version, len(m.Checksum))
		}
		if strings.TrimSpace(m.SQL) == "" {
			t.Fatalf("expected non-empty SQL for %s", m.Version)
		}
		upper := strings.ToUpper(m.SQL)
		if strings.Contains(upper, "DROP TABLE") || strings.Contains(upper, "TRUNCATE ") {
			t.Fatalf("migration %s contains destructive DROP TABLE or TRUNCATE statement", m.Version)
		}
	}
}
