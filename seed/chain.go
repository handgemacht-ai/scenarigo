package seed

import "context"

// ChainSeeder runs multiple seeders in sequence, stopping on the first error.
type ChainSeeder struct {
	// Seeders is the ordered list of seeders to run.
	Seeders []Seeder
}

// NewChainSeeder creates a new ChainSeeder with the given seeders.
func NewChainSeeder(seeders ...Seeder) *ChainSeeder {
	return &ChainSeeder{Seeders: seeders}
}

// Add appends a seeder and returns the chain for builder-style chaining.
func (c *ChainSeeder) Add(s Seeder) *ChainSeeder {
	c.Seeders = append(c.Seeders, s)
	return c
}

// Seed runs each seeder in order. Returns nil if the chain is empty.
func (c *ChainSeeder) Seed(ctx context.Context) error {
	for _, s := range c.Seeders {
		if err := s.Seed(ctx); err != nil {
			return err
		}
	}
	return nil
}
