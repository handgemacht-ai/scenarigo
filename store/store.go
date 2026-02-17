// Package store defines the Store interface for persisting prototype records.
package store

import "context"

// Store is the interface for creating records from prototype attributes.
type Store interface {
	// Create persists a record of the given type with the provided attributes
	// and returns the resulting record (with generated fields like id, timestamps).
	Create(ctx context.Context, typeName string, attrs map[string]any) (map[string]any, error)
}

// Transactional is an optional interface for stores that support transactions.
type Transactional interface {
	// Begin starts a new transaction and returns a context carrying it.
	Begin(ctx context.Context) (context.Context, error)
	// Commit commits the transaction in the context.
	Commit(ctx context.Context) error
	// Rollback rolls back the transaction in the context.
	Rollback(ctx context.Context) error
}

// ConcurrencyAware is an optional interface for stores that declare
// whether concurrent creates within a layer are safe.
type ConcurrencyAware interface {
	// ConcurrentLayerOK returns true if concurrent Create calls within a single
	// execution layer are safe.
	ConcurrentLayerOK() bool
}

// CreateOptions provides additional context to store implementations.
type CreateOptions struct {
	// PrototypeRef is the string representation of the prototype reference.
	PrototypeRef string
	// TypeName is the type name of the record being created.
	TypeName string
	// LayerIndex is the index of the execution layer this create belongs to.
	LayerIndex int
}
