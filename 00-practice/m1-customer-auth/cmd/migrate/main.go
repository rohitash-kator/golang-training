package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"time"

	"example.com/customer-auth/db/migrations"
	"example.com/customer-auth/internal/auth"
	"example.com/customer-auth/internal/config"
	"example.com/customer-auth/internal/repository/postgres"
)

func main() {
	if err := run(); err != nil {
		slog.Error("database migration failed", "error", err)
		os.Exit(1)
	}
}

func run() error {
	if len(os.Args) != 2 || os.Args[1] != "up" {
		return fmt.Errorf("usage: go run ./cmd/migrate up")
	}

	databaseURL, err := config.DatabaseURL()
	if err != nil {
		return err
	}

	demoPassword, err := config.Value("DEMO_PASSWORD")
	if err != nil {
		return err
	}
	if err := migrations.ValidateDemoPassword(demoPassword); err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*15)
	defer cancel()

	pool, err := postgres.OpenPool(ctx, databaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	if err := migrations.Up(ctx, pool); err != nil {
		return err
	}

	passwordHash, err := auth.HashPassword(demoPassword)
	if err != nil {
		return fmt.Errorf("hash synthetic demo password: %w", err)
	}

	if err := postgres.New(pool).SeedDemo(ctx, passwordHash); err != nil {
		return nil
	}

	slog.Info("database migration and synthetic seed completed")
	return nil
}
