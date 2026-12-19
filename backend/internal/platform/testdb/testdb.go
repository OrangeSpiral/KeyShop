// Package testdb gives integration tests a real Postgres to run against.
package testdb

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/jackc/pgx/v5"

	"marketplace/internal/platform/config"
)

// Begin opens a transaction on TEST_DATABASE_URL and rolls it back when the
// test ends, so tests never see each other's data and leave nothing behind.
// Without TEST_DATABASE_URL the test is skipped.
func Begin(t *testing.T) pgx.Tx {
	t.Helper()
	url := URL(t)

	ctx := context.Background()
	conn, err := pgx.Connect(ctx, url)
	if err != nil {
		t.Fatalf("connect to the test database: %v", err)
	}
	t.Cleanup(func() { conn.Close(ctx) })

	tx, err := conn.Begin(ctx)
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	t.Cleanup(func() { tx.Rollback(ctx) }) // cleanups run last-in first-out: rollback, then close
	return tx
}

// URL returns TEST_DATABASE_URL, and skips the test without it. "go test" runs in the package's own
// folder, so it looks for .env there and in each folder above, up to the repo root.
func URL(t *testing.T) string {
	t.Helper()
	dir := "."
	for range 6 {
		found, err := config.LoadDotEnv(filepath.Join(dir, ".env"))
		if err != nil {
			t.Fatal(err)
		}
		if found {
			break
		}
		dir = filepath.Join(dir, "..")
	}
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	return url
}
