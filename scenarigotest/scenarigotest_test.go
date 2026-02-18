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
	userType := scenarigo.NewType("users")
	alice := userType.Define("alice", scenarigo.Attrs{"name": "Alice"})

	reg := scenarigotest.NewMemoryRegistry(t, userType.WithMemory())
	results := scenarigotest.Run(t, context.Background(), reg, alice)
	if results.MustAttr(alice.Ref(), "name") != "Alice" {
		t.Fatalf("expected Alice, got %v", results.MustAttr(alice.Ref(), "name"))
	}
}

func TestAssertCreated(t *testing.T) {
	ref := scenarigo.Ref("users", "default")
	results := scenarigo.Results{ref: scenarigo.Attrs{"id": "123"}}
	scenarigotest.AssertCreated(t, results, ref)
}

func TestAssertAttr(t *testing.T) {
	ref := scenarigo.Ref("users", "default")
	results := scenarigo.Results{ref: scenarigo.Attrs{"name": "Alice"}}
	scenarigotest.AssertAttr(t, results, ref, "name", "Alice")
}

func TestAssertAttrNotEmpty(t *testing.T) {
	ref := scenarigo.Ref("users", "default")
	results := scenarigo.Results{ref: scenarigo.Attrs{"id": "abc-123"}}
	scenarigotest.AssertAttrNotEmpty(t, results, ref, "id")
}

func TestRunConvenience(t *testing.T) {
	userType := scenarigo.NewType("users")
	alice := userType.Define("alice", scenarigo.Attrs{"name": "Alice"})

	reg := scenarigotest.NewMemoryRegistry(t, userType.WithMemory())
	results := scenarigotest.Run(t, context.Background(), reg, alice)
	scenarigotest.AssertAttr(t, results, alice.Ref(), "name", "Alice")
}
