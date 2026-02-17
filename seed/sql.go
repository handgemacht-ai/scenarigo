package seed

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"strings"
)

// SQLSeeder executes SQL statements from a file.
type SQLSeeder struct {
	// DB is the database connection to use.
	DB *sql.DB
	// FilePath is the path to the SQL file.
	FilePath string
}

// NewSQLSeeder creates a new SQLSeeder.
func NewSQLSeeder(db *sql.DB, filePath string) *SQLSeeder {
	return &SQLSeeder{DB: db, FilePath: filePath}
}

// Seed reads the SQL file, splits on semicolons, and executes each statement
// sequentially. Empty statements are skipped. No rollback is performed on
// partial failure; the caller is responsible for wrapping in a transaction.
func (s *SQLSeeder) Seed(ctx context.Context) error {
	if s.FilePath == "" {
		return fmt.Errorf("sql seeder: empty file path")
	}

	data, err := os.ReadFile(s.FilePath)
	if err != nil {
		return err
	}

	statements := strings.Split(string(data), ";")
	for _, stmt := range statements {
		stmt = strings.TrimSpace(stmt)
		if stmt == "" {
			continue
		}
		if _, err := s.DB.ExecContext(ctx, stmt); err != nil {
			return fmt.Errorf("sql seeder: executing %q: %w", stmt, err)
		}
	}

	return nil
}
