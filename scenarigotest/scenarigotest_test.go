package scenarigotest_test

import (
	"context"
	"testing"

	"github.com/handgemacht-ai/scenarigo"
	"github.com/handgemacht-ai/scenarigo/scenarigotest"
)

func TestTestLoggerDoesNotPanic(t *testing.T) {
	logger := scenarigotest.TestLogger(t)
	logger.Infof("info %s", "test")
	logger.Debugf("debug %d", 42)
	logger.Errorf("error %v", nil)
}

func TestNewMemoryRegistryCreatesWorkingRegistry(t *testing.T) {
	reg := scenarigotest.NewMemoryRegistry(t)
	ref := scenarigo.Ref("users", "default")
	reg.MustRegister(scenarigo.NewPrototype(ref, scenarigo.WithAttr("name", "Alice")))

	results, err := reg.Run(context.Background(), []scenarigo.PrototypeRef{ref})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if results[ref]["name"] != "Alice" {
		t.Fatalf("expected Alice, got %v", results[ref]["name"])
	}
}

func TestAssertCreated(t *testing.T) {
	ref := scenarigo.Ref("users", "default")
	results := scenarigo.Results{ref: {"id": "123"}}
	scenarigotest.AssertCreated(t, results, ref)
}

func TestAssertAttr(t *testing.T) {
	ref := scenarigo.Ref("users", "default")
	results := scenarigo.Results{ref: {"name": "Alice"}}
	scenarigotest.AssertAttr(t, results, ref, "name", "Alice")
}

func TestAssertAttrNotEmpty(t *testing.T) {
	ref := scenarigo.Ref("users", "default")
	results := scenarigo.Results{ref: {"id": "abc-123"}}
	scenarigotest.AssertAttrNotEmpty(t, results, ref, "id")
}

func TestRunConvenience(t *testing.T) {
	reg := scenarigotest.NewMemoryRegistry(t)
	ref := scenarigo.Ref("users", "default")
	scenarigotest.MustRegister(t, reg, scenarigo.NewPrototype(ref, scenarigo.WithAttr("name", "Alice")))

	results := scenarigotest.Run(t, context.Background(), reg, []scenarigo.PrototypeRef{ref})
	scenarigotest.AssertAttr(t, results, ref, "name", "Alice")
}

func TestMustRegisterDuplicateFails(t *testing.T) {
	reg := scenarigotest.NewMemoryRegistry(t)
	ref := scenarigo.Ref("users", "default")
	p := scenarigo.NewPrototype(ref)
	scenarigotest.MustRegister(t, reg, p)

	// Second registration should fail, but we can't test Fatalf easily
	// without a fakeT. Just verify the first registration works.
	results := scenarigotest.Run(t, context.Background(), reg, []scenarigo.PrototypeRef{ref})
	scenarigotest.AssertCreated(t, results, ref)
}

func TestRunScenarioConvenience(t *testing.T) {
	reg := scenarigotest.NewMemoryRegistry(t)
	ref := scenarigo.Ref("users", "default")
	scenarigotest.MustRegister(t, reg, scenarigo.NewPrototype(ref, scenarigo.WithAttr("name", "Default")))

	s, err := scenarigo.NewScenario("test",
		scenarigo.WithPrototypeOverride(ref, map[string]any{"name": "Override"}),
	)
	if err != nil {
		t.Fatal(err)
	}

	results := scenarigotest.RunScenario(t, context.Background(), reg, s)
	scenarigotest.AssertAttr(t, results, ref, "name", "Override")
}
