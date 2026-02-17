package seed

import "context"

// FuncSeeder wraps a function as a Seeder. A nil Fn will panic when Seed is called.
type FuncSeeder struct {
	// Name is a descriptive name for this seeder.
	Name string
	// Fn is the function to execute.
	Fn func(ctx context.Context) error
}

// NewFuncSeeder creates a new FuncSeeder. A nil fn will panic when Seed is called.
func NewFuncSeeder(name string, fn func(ctx context.Context) error) *FuncSeeder {
	return &FuncSeeder{Name: name, Fn: fn}
}

// Seed calls the wrapped function.
func (f *FuncSeeder) Seed(ctx context.Context) error {
	return f.Fn(ctx)
}
