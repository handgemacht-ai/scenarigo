package scenarigo

import (
	"sync"
	"sync/atomic"
)

type seqKey struct {
	ref  PrototypeRef
	attr string
}

// Sequences provides per-attribute monotonic counters for dynamic value functions.
type Sequences struct {
	m sync.Map // seqKey -> *atomic.Int64
}

// NewSequences creates a new Sequences instance.
func NewSequences() *Sequences {
	return &Sequences{}
}

// Next returns the next sequence value (0-based) for the given ref and attribute.
func (s *Sequences) Next(ref PrototypeRef, attr string) int64 {
	key := seqKey{ref: ref, attr: attr}
	val, _ := s.m.LoadOrStore(key, &atomic.Int64{})
	counter := val.(*atomic.Int64)
	return counter.Add(1) - 1
}

// Reset clears all sequence counters.
func (s *Sequences) Reset() {
	s.m.Range(func(key, _ any) bool {
		s.m.Delete(key)
		return true
	})
}

// defaultSequences is a package-level Sequences instance used as fallback.
var defaultSequences = NewSequences()
