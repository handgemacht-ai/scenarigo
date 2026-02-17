package store_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/handgemacht-ai/scenarigo/store"
)

func TestMemoryStoreCreate(t *testing.T) {
	s := store.NewMemoryStore()
	ctx := context.Background()

	result, err := s.Create(ctx, "users", map[string]any{"name": "Alice"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	id, ok := result["id"].(string)
	if !ok || id == "" {
		t.Fatal("expected UUID id")
	}

	if result["name"] != "Alice" {
		t.Fatalf("expected name=Alice, got %v", result["name"])
	}

	if _, ok := result["inserted_at"].(time.Time); !ok {
		t.Fatal("expected inserted_at to be time.Time")
	}
	if _, ok := result["updated_at"].(time.Time); !ok {
		t.Fatal("expected updated_at to be time.Time")
	}
}

func TestMemoryStorePreservesCallerID(t *testing.T) {
	s := store.NewMemoryStore()
	ctx := context.Background()

	result, err := s.Create(ctx, "users", map[string]any{"id": "custom-id"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result["id"] != "custom-id" {
		t.Fatalf("expected custom-id, got %v", result["id"])
	}
}

func TestMemoryStoreConcurrentCreates(t *testing.T) {
	s := store.NewMemoryStore()
	ctx := context.Background()

	var wg sync.WaitGroup
	n := 100
	wg.Add(n)
	for i := 0; i < n; i++ {
		go func() {
			defer wg.Done()
			_, err := s.Create(ctx, "items", map[string]any{"val": 1})
			if err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		}()
	}
	wg.Wait()

	items := s.All("items")
	if len(items) != n {
		t.Fatalf("expected %d items, got %d", n, len(items))
	}
}

func TestMemoryStoreReset(t *testing.T) {
	s := store.NewMemoryStore()
	ctx := context.Background()

	_, _ = s.Create(ctx, "users", map[string]any{})
	s.Reset()

	if len(s.All("users")) != 0 {
		t.Fatal("expected empty after reset")
	}
}

func TestMemoryStoreAll(t *testing.T) {
	s := store.NewMemoryStore()
	ctx := context.Background()

	_, _ = s.Create(ctx, "users", map[string]any{"name": "A"})
	_, _ = s.Create(ctx, "users", map[string]any{"name": "B"})
	_, _ = s.Create(ctx, "posts", map[string]any{"title": "X"})

	users := s.All("users")
	if len(users) != 2 {
		t.Fatalf("expected 2 users, got %d", len(users))
	}
	posts := s.All("posts")
	if len(posts) != 1 {
		t.Fatalf("expected 1 post, got %d", len(posts))
	}
	if len(s.All("nothing")) != 0 {
		t.Fatal("expected 0 for unknown type")
	}
}
