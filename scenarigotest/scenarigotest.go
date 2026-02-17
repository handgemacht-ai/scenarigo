// Package scenarigotest provides test helpers for scenarigo.
package scenarigotest

import (
	"context"
	"reflect"
	"testing"

	"github.com/handgemacht-ai/scenarigo"
	"github.com/handgemacht-ai/scenarigo/store"
)

type testLogger struct {
	t testing.TB
}

func (l *testLogger) Infof(format string, args ...any) {
	l.t.Helper()
	l.t.Logf("[scenarigo INFO] "+format, args...)
}

func (l *testLogger) Debugf(format string, args ...any) {
	l.t.Helper()
	l.t.Logf("[scenarigo DEBUG] "+format, args...)
}

func (l *testLogger) Errorf(format string, args ...any) {
	l.t.Helper()
	l.t.Logf("[scenarigo ERROR] "+format, args...)
}

// TestLogger returns a Logger that writes to t.Logf with scenarigo prefixes.
func TestLogger(t testing.TB) scenarigo.Logger {
	t.Helper()
	return &testLogger{t: t}
}

// NewMemoryRegistry creates a Registry pre-configured with a MemoryStore,
// TestLogger, and fresh Sequences. It registers cleanup to reset sequences.
func NewMemoryRegistry(t testing.TB, opts ...scenarigo.RegistryOption) *scenarigo.Registry {
	t.Helper()
	seqs := scenarigo.NewSequences()
	t.Cleanup(func() { seqs.Reset() })

	defaults := []scenarigo.RegistryOption{
		scenarigo.WithDefaultStore(store.NewMemoryStore()),
		scenarigo.WithDefaultLogger(TestLogger(t)),
		scenarigo.WithSequences(seqs),
	}
	return scenarigo.NewRegistry(append(defaults, opts...)...)
}

// AssertCreated fails the test if ref is not present in results.
func AssertCreated(t testing.TB, results scenarigo.Results, ref scenarigo.PrototypeRef) {
	t.Helper()
	if _, ok := results[ref]; !ok {
		t.Fatalf("expected %s to be created, but not found in results", ref)
	}
}

// AssertAttr fails the test if the attribute value does not match expected.
func AssertAttr(t testing.TB, results scenarigo.Results, ref scenarigo.PrototypeRef, attr string, expected any) {
	t.Helper()
	record, ok := results[ref]
	if !ok {
		t.Fatalf("expected %s in results", ref)
	}
	got, ok := record[attr]
	if !ok {
		t.Fatalf("expected attr %q on %s", attr, ref)
	}
	if !reflect.DeepEqual(got, expected) {
		t.Fatalf("expected %s.%s = %v (%T), got %v (%T)", ref, attr, expected, expected, got, got)
	}
}

// AssertAttrNotEmpty fails the test if the attribute is missing or is a zero value.
func AssertAttrNotEmpty(t testing.TB, results scenarigo.Results, ref scenarigo.PrototypeRef, attr string) {
	t.Helper()
	record, ok := results[ref]
	if !ok {
		t.Fatalf("expected %s in results", ref)
	}
	got, ok := record[attr]
	if !ok {
		t.Fatalf("expected attr %q on %s", attr, ref)
	}
	if reflect.DeepEqual(got, reflect.Zero(reflect.TypeOf(got)).Interface()) {
		t.Fatalf("expected %s.%s to be non-empty, got %v", ref, attr, got)
	}
}

// Run calls Registry.Run and fails the test on error.
func Run(t testing.TB, ctx context.Context, reg *scenarigo.Registry, refs []scenarigo.PrototypeRef, opts ...scenarigo.RunOption) scenarigo.Results {
	t.Helper()
	results, err := reg.Run(ctx, refs, opts...)
	if err != nil {
		t.Fatalf("scenarigo.Run failed: %v", err)
	}
	return results
}

// RunScenario calls scenarigo.RunScenario and fails the test on error.
func RunScenario(t testing.TB, ctx context.Context, reg *scenarigo.Registry, s *scenarigo.Scenario, opts ...scenarigo.RunOption) scenarigo.Results {
	t.Helper()
	results, err := scenarigo.RunScenario(ctx, reg, s, opts...)
	if err != nil {
		t.Fatalf("scenarigo.RunScenario failed: %v", err)
	}
	return results
}

// MustRegister registers all prototypes and fails the test on error.
func MustRegister(t testing.TB, reg *scenarigo.Registry, prototypes ...*scenarigo.Prototype) {
	t.Helper()
	for _, p := range prototypes {
		if err := reg.Register(p); err != nil {
			t.Fatalf("failed to register %s: %v", p.Ref(), err)
		}
	}
}

// MustScenario creates a Scenario and fails the test on error.
func MustScenario(t testing.TB, name string, opts ...scenarigo.ScenarioOption) *scenarigo.Scenario {
	t.Helper()
	s, err := scenarigo.NewScenario(name, opts...)
	if err != nil {
		t.Fatalf("failed to create scenario %q: %v", name, err)
	}
	return s
}

// RunRefs is a shorthand for Run with variadic refs.
func RunRefs(t testing.TB, ctx context.Context, reg *scenarigo.Registry, refs ...scenarigo.PrototypeRef) scenarigo.Results {
	t.Helper()
	return Run(t, ctx, reg, refs)
}
