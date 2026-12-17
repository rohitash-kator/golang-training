package migrations

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed 001_init.up.sql
var files embed.FS

func Up(ctx context.Context, pool *pgxpool.Pool) error {
	createMigrationQuery := `CREATE TABLE IF NOT EXISTS schema_migrations (
		version TEXT PRIMARY KEY,
		applied_at TIMESTAMPTZ NOT NULL DEFAULT now()
	)
	`
	_, err := pool.Exec(ctx, createMigrationQuery)
	if err != nil {
		return fmt.Errorf("create migration table: %w", err)
	}

	var applied bool

	err = pool.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM schema_migrations WHERE version = $1)", "001_init").Scan(&applied)
	if err != nil {
		return fmt.Errorf("check migration version: %w", err)
	}
	if applied {
		return nil
	}

	migration, err := files.ReadFile("001_init.up.sql")
	if err != nil {
		return fmt.Errorf("read initial migration: %w", err)
	}

	for _, statement := range strings.Split(string(migration), ";") {
		statement = strings.TrimSpace(statement)
		if statement == "" {
			continue
		}

		if _, err := pool.Exec(ctx, statement); err != nil {
			return fmt.Errorf("apply initial migration: %w, Statement: %s", err, statement)
		}
	}
	if _, err := pool.Exec(ctx, "INSERT INTO schema_migrations (version) VALUES ($1)", "001_init"); err != nil {
		return fmt.Errorf("record initial migration: %w", err)
	}

	return nil
}

func ValidateDemoPassword(password string) error {
	if len(password) < 12 || len(password) > 72 {
		return errors.New("DEMO_PASSWORD must contains 12 to 72 bytes")
	}
	return nil
}
