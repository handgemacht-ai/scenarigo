package scenarigo

import (
	"context"
	"fmt"

	"github.com/handgemacht-ai/scenarigo/store"
)

// RegistryOption configures a Registry.
type RegistryOption func(*Registry)

// Registry holds registered prototypes and executes them via a Store.
type Registry struct {
	prototypes map[PrototypeRef]*Prototype
	store      store.Store
	seqs       *Sequences
	logger     Logger
}

// NewRegistry creates a new Registry with the given options.
func NewRegistry(opts ...RegistryOption) *Registry {
	r := &Registry{
		prototypes: make(map[PrototypeRef]*Prototype),
		seqs:       NewSequences(),
	}
	for _, opt := range opts {
		opt(r)
	}
	return r
}

// WithDefaultStore sets the default store for the registry.
func WithDefaultStore(s store.Store) RegistryOption {
	return func(r *Registry) {
		r.store = s
	}
}

// WithDefaultLogger sets the default logger for the registry.
func WithDefaultLogger(l Logger) RegistryOption {
	return func(r *Registry) {
		r.logger = l
	}
}

// WithSequences sets the sequence generator for the registry.
func WithSequences(s *Sequences) RegistryOption {
	return func(r *Registry) {
		r.seqs = s
	}
}

// Refs returns all registered prototype references.
func (r *Registry) Refs() []PrototypeRef {
	refs := make([]PrototypeRef, 0, len(r.prototypes))
	for ref := range r.prototypes {
		refs = append(refs, ref)
	}
	return refs
}

// Register adds a prototype to the registry. Returns ErrDuplicatePrototype
// if a prototype with the same ref is already registered.
func (r *Registry) Register(p *Prototype) error {
	if _, exists := r.prototypes[p.ref]; exists {
		return fmt.Errorf("%w: %s", ErrDuplicatePrototype, p.ref)
	}
	r.prototypes[p.ref] = p
	return nil
}

// MustRegister is like Register but panics on error.
func (r *Registry) MustRegister(p *Prototype) {
	if err := r.Register(p); err != nil {
		panic(err)
	}
}

// Run creates records for the given prototype refs and all their transitive
// dependencies, respecting dependency ordering via topological layers.
func (r *Registry) Run(ctx context.Context, refs []PrototypeRef, opts ...RunOption) (Results, error) {
	cfg := &runConfig{}
	for _, opt := range opts {
		opt(cfg)
	}

	s := cfg.store
	if s == nil {
		s = r.store
	}

	logger := cfg.logger
	if logger == nil {
		logger = r.logger
	}

	seqs := r.seqs
	if seqs == nil {
		seqs = defaultSequences
	}

	e := &executor{
		registry:  r,
		store:     s,
		logger:    logger,
		seqs:      seqs,
		overrides: cfg.overrides,
	}

	return e.run(ctx, refs)
}
