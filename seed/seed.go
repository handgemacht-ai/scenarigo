// Package seed provides composable seeders for one-shot data population.
package seed

import "context"

// Seeder is the interface for populating data.
type Seeder interface {
	// Seed populates data and returns an error if any step fails.
	Seed(ctx context.Context) error
}
