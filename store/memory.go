package store

import (
	"context"
	"sync"
	"time"

	"github.com/google/uuid"
)

// MemoryStore is an in-memory Store implementation suitable for unit tests.
type MemoryStore struct {
	mu      sync.Mutex
	records map[string][]map[string]any
}

// NewMemoryStore creates a new empty MemoryStore.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		records: make(map[string][]map[string]any),
	}
}

// Create stores a record in memory. It generates a UUID id and sets
// inserted_at/updated_at timestamps if not already present in attrs.
func (m *MemoryStore) Create(_ context.Context, typeName string, attrs map[string]any) (map[string]any, error) {
	record := make(map[string]any, len(attrs)+3)
	for k, v := range attrs {
		record[k] = v
	}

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

	m.mu.Lock()
	m.records[typeName] = append(m.records[typeName], record)
	m.mu.Unlock()

	return record, nil
}

// All returns a copy of all records of the given type name.
func (m *MemoryStore) All(typeName string) []map[string]any {
	m.mu.Lock()
	defer m.mu.Unlock()
	src := m.records[typeName]
	out := make([]map[string]any, len(src))
	copy(out, src)
	return out
}

// Reset clears all stored records.
func (m *MemoryStore) Reset() {
	m.mu.Lock()
	m.records = make(map[string][]map[string]any)
	m.mu.Unlock()
}
