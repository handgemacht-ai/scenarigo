// Package scenarigotest provides test helpers for scenarigo.
package scenarigotest

import (
	"context"
	"reflect"
	"testing"

	"github.com/handgemacht-ai/scenarigo"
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

// NewMemoryRegistry creates a Registry pre-configured with TestLogger and
// fresh Sequences. Pass Type.WithMemory() options to register types.
func NewMemoryRegistry(t testing.TB, opts ...scenarigo.RegistryOption) *scenarigo.Registry {
	t.Helper()
	seqs := scenarigo.NewSequences()
	t.Cleanup(func() { seqs.Reset() })

	defaults := []scenarigo.RegistryOption{
		scenarigo.WithLogger(TestLogger(t)),
		scenarigo.WithSequences(seqs),
		scenarigo.WithDefaultCreate(scenarigo.MemoryCreateFunc),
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
// Supports both map-based and struct-based records via ResolveField.
func AssertAttr(t testing.TB, results scenarigo.Results, ref scenarigo.PrototypeRef, attr string, expected any) {
	t.Helper()
	record, ok := results[ref]
	if !ok {
		t.Fatalf("expected %s in results", ref)
	}
	got, ok := scenarigo.ResolveField(record, attr)
	if !ok {
		t.Fatalf("expected attr %q on %s", attr, ref)
	}
	if !reflect.DeepEqual(got, expected) {
		t.Fatalf("expected %s.%s = %v (%T), got %v (%T)", ref, attr, expected, expected, got, got)
	}
}

// AssertAttrNotEmpty fails the test if the attribute is missing or is a zero value.
// Supports both map-based and struct-based records via ResolveField.
func AssertAttrNotEmpty(t testing.TB, results scenarigo.Results, ref scenarigo.PrototypeRef, attr string) {
	t.Helper()
	record, ok := results[ref]
	if !ok {
		t.Fatalf("expected %s in results", ref)
	}
	got, ok := scenarigo.ResolveField(record, attr)
	if !ok {
		t.Fatalf("expected attr %q on %s", attr, ref)
	}
	if reflect.DeepEqual(got, reflect.Zero(reflect.TypeOf(got)).Interface()) {
		t.Fatalf("expected %s.%s to be non-empty, got %v", ref, attr, got)
	}
}

// Run calls Registry.Run and fails the test on error.
func Run(t testing.TB, ctx context.Context, reg *scenarigo.Registry, entries ...scenarigo.Runnable) scenarigo.Results {
	t.Helper()
	results, err := reg.Run(ctx, entries...)
	if err != nil {
		t.Fatalf("scenarigo.Run failed: %v", err)
	}
	return results
}
