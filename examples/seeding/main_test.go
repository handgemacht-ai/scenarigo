package seeding_test

import (
	"context"
	"testing"

	"github.com/handgemacht-ai/scenarigo/seed"
)

func TestChainSeederExample(t *testing.T) {
	var steps []string

	chain := seed.NewChainSeeder(
		seed.NewFuncSeeder("step1", func(ctx context.Context) error {
			steps = append(steps, "create-roles")
			return nil
		}),
		seed.NewFuncSeeder("step2", func(ctx context.Context) error {
			steps = append(steps, "create-admin")
			return nil
		}),
	)

	if err := chain.Seed(context.Background()); err != nil {
		t.Fatalf("seeding failed: %v", err)
	}

	if len(steps) != 2 {
		t.Fatalf("expected 2 steps, got %d", len(steps))
	}
	if steps[0] != "create-roles" || steps[1] != "create-admin" {
		t.Fatalf("unexpected order: %v", steps)
	}
}
