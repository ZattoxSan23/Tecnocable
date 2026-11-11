package main

import (
	"errors"
	"log/slog"
	"os"
	"strings"

	"tecnocable-go/backend/internal/platform/postgres"
)

func run(getenv func(string) string, migrate func(string, string) error) error {
	url := strings.TrimSpace(getenv("DATABASE_URL"))
	if url == "" {
		return errors.New("DATABASE_URL is required")
	}
	directory := strings.TrimSpace(getenv("MIGRATIONS_DIR"))
	if directory == "" {
		directory = "migrations"
	}
	return migrate(url, directory)
}

func main() {
	if err := run(os.Getenv, postgres.Migrate); err != nil {
		slog.Error("database migration failed", "error", err)
		os.Exit(1)
	}
}
