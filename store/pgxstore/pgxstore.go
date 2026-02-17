// Package pgxstore provides a PostgreSQL Store implementation using pgx/v5.
package pgxstore

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ctxKey struct{}

// PgxStore implements the scenarigo store.Store interface backed by PostgreSQL.
// It is safe for concurrent use as pgxpool manages connections internally.
type PgxStore struct {
	pool *pgxpool.Pool
}

// New creates a PgxStore from an existing connection pool.
func New(pool *pgxpool.Pool) *PgxStore {
	return &PgxStore{pool: pool}
}

// NewFromConnString creates a PgxStore by connecting to the given connection string.
func NewFromConnString(ctx context.Context, connString string) (*PgxStore, error) {
	pool, err := pgxpool.New(ctx, connString)
	if err != nil {
		return nil, fmt.Errorf("pgxstore: connecting: %w", err)
	}
	return &PgxStore{pool: pool}, nil
}

// Create inserts a row into the table named typeName with the given attributes
// and returns the full row via RETURNING *.
func (s *PgxStore) Create(ctx context.Context, typeName string, attrs map[string]any) (map[string]any, error) {
	if typeName == "" {
		return nil, fmt.Errorf("pgxstore: empty type name")
	}

	// Copy attrs to avoid mutating the caller's map
	record := make(map[string]any, len(attrs)+3)
	for k, v := range attrs {
		record[k] = v
	}

	// Add defaults
	if _, ok := record["id"]; !ok {
		record["id"] = uuid.New().String()
	}
	now := time.Now().UTC()
	if _, ok := record["inserted_at"]; !ok {
		record["inserted_at"] = now
	}
	if _, ok := record["updated_at"]; !ok {
		record["updated_at"] = now
	}
	attrs = record

	// Sort keys for deterministic query
	keys := make([]string, 0, len(attrs))
	for k := range attrs {
		if k == "" {
			return nil, fmt.Errorf("pgxstore: empty attribute key")
		}
		keys = append(keys, k)
	}
	sort.Strings(keys)

	// Build column list and placeholders
	cols := make([]string, len(keys))
	placeholders := make([]string, len(keys))
	values := make([]any, len(keys))
	for i, k := range keys {
		cols[i] = pgx.Identifier{k}.Sanitize()
		placeholders[i] = fmt.Sprintf("$%d", i+1)
		values[i] = attrs[k]
	}

	table := pgx.Identifier{typeName}.Sanitize()
	query := fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s) RETURNING *",
		table,
		strings.Join(cols, ", "),
		strings.Join(placeholders, ", "),
	)

	// Use transaction if available in context
	var (
		rows pgx.Rows
		err  error
	)
	if tx := txFromCtx(ctx); tx != nil {
		rows, err = tx.Query(ctx, query, values...)
	} else {
		rows, err = s.pool.Query(ctx, query, values...)
	}
	if err != nil {
		return nil, fmt.Errorf("pgxstore: querying %s: %w", typeName, err)
	}
	defer rows.Close()

	result, err := pgx.CollectOneRow(rows, pgx.RowToMap)
	if err != nil {
		return nil, fmt.Errorf("pgxstore: scanning %s: %w", typeName, err)
	}

	return result, nil
}

// Begin starts a new transaction. Returns an error if a transaction is already
// active in the context (no nesting).
func (s *PgxStore) Begin(ctx context.Context) (context.Context, error) {
	if txFromCtx(ctx) != nil {
		return ctx, fmt.Errorf("pgxstore: transaction already active (no nesting)")
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return ctx, fmt.Errorf("pgxstore: begin: %w", err)
	}
	return context.WithValue(ctx, ctxKey{}, tx), nil
}

// Commit commits the active transaction.
func (s *PgxStore) Commit(ctx context.Context) error {
	tx := txFromCtx(ctx)
	if tx == nil {
		return fmt.Errorf("pgxstore: no active transaction to commit")
	}
	return tx.Commit(ctx)
}

// Rollback rolls back the active transaction.
func (s *PgxStore) Rollback(ctx context.Context) error {
	tx := txFromCtx(ctx)
	if tx == nil {
		return fmt.Errorf("pgxstore: no active transaction to rollback")
	}
	return tx.Rollback(ctx)
}

func txFromCtx(ctx context.Context) pgx.Tx {
	tx, _ := ctx.Value(ctxKey{}).(pgx.Tx)
	return tx
}
