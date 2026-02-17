package pgxstore_test

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/handgemacht-ai/scenarigo/store/pgxstore"
)

func getTestPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dsn := os.Getenv("PGXSTORE_TEST_DSN")
	if dsn == "" {
		t.Skip("PGXSTORE_TEST_DSN not set; skipping pgxstore integration test")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("connecting to test database: %v", err)
	}
	t.Cleanup(pool.Close)

	// Create test table
	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS test_users (
			id TEXT PRIMARY KEY,
			name TEXT,
			email TEXT,
			inserted_at TIMESTAMPTZ,
			updated_at TIMESTAMPTZ
		)
	`)
	if err != nil {
		t.Fatalf("creating test table: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), "DROP TABLE IF EXISTS test_users")
	})

	return pool
}

func TestPgxStoreCreate(t *testing.T) {
	pool := getTestPool(t)
	s := pgxstore.New(pool)
	ctx := context.Background()

	result, err := s.Create(ctx, "test_users", map[string]any{
		"name":  "Alice",
		"email": "alice@example.com",
	})
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}

	id, ok := result["id"].(string)
	if !ok || id == "" {
		t.Fatal("expected string id")
	}
	if result["name"] != "Alice" {
		t.Fatalf("expected Alice, got %v", result["name"])
	}
	if result["inserted_at"] == nil {
		t.Fatal("expected inserted_at")
	}
}

func TestPgxStoreTransactionCommit(t *testing.T) {
	pool := getTestPool(t)
	s := pgxstore.New(pool)
	ctx := context.Background()

	txCtx, err := s.Begin(ctx)
	if err != nil {
		t.Fatalf("Begin failed: %v", err)
	}

	_, err = s.Create(txCtx, "test_users", map[string]any{
		"name":  "Bob",
		"email": "bob@example.com",
	})
	if err != nil {
		t.Fatalf("Create in tx failed: %v", err)
	}

	_, err = s.Create(txCtx, "test_users", map[string]any{
		"name":  "Carol",
		"email": "carol@example.com",
	})
	if err != nil {
		t.Fatalf("Create in tx failed: %v", err)
	}

	if err := s.Commit(txCtx); err != nil {
		t.Fatalf("Commit failed: %v", err)
	}

	// Verify both rows visible
	var count int
	err = pool.QueryRow(ctx, "SELECT count(*) FROM test_users WHERE name IN ('Bob', 'Carol')").Scan(&count)
	if err != nil {
		t.Fatalf("count query failed: %v", err)
	}
	if count != 2 {
		t.Fatalf("expected 2 rows after commit, got %d", count)
	}
}

func TestPgxStoreTransactionRollback(t *testing.T) {
	pool := getTestPool(t)
	s := pgxstore.New(pool)
	ctx := context.Background()

	txCtx, err := s.Begin(ctx)
	if err != nil {
		t.Fatalf("Begin failed: %v", err)
	}

	_, err = s.Create(txCtx, "test_users", map[string]any{
		"name":  fmt.Sprintf("rollback-test-%d", time.Now().UnixNano()),
		"email": "rollback@example.com",
	})
	if err != nil {
		t.Fatalf("Create in tx failed: %v", err)
	}

	if err := s.Rollback(txCtx); err != nil {
		t.Fatalf("Rollback failed: %v", err)
	}

	// Verify row not visible
	var count int
	err = pool.QueryRow(ctx, "SELECT count(*) FROM test_users WHERE email = 'rollback@example.com'").Scan(&count)
	if err != nil {
		t.Fatalf("count query failed: %v", err)
	}
	if count != 0 {
		t.Fatalf("expected 0 rows after rollback, got %d", count)
	}
}

func TestPgxStoreDoubleBeginErrors(t *testing.T) {
	pool := getTestPool(t)
	s := pgxstore.New(pool)
	ctx := context.Background()

	txCtx, err := s.Begin(ctx)
	if err != nil {
		t.Fatalf("Begin failed: %v", err)
	}
	defer func() { _ = s.Rollback(txCtx) }()

	_, err = s.Begin(txCtx)
	if err == nil {
		t.Fatal("expected error on double Begin")
	}
}
