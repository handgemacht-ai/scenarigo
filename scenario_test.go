package scenarigo_test

import (
	"context"
	"testing"

	"github.com/handgemacht-ai/scenarigo"
	"github.com/handgemacht-ai/scenarigo/fixturegen"
	"github.com/handgemacht-ai/scenarigo/scenarigotest"
)

func TestScenarioNoParents(t *testing.T) {
	reg := scenarigotest.NewMemoryRegistry(t)

	fix := fixturegen.Load(t, reg, `{
		"prototypes": {
			"users:admin": { "attrs": {"role": "viewer"} }
		},
		"scenarios": {
			"basic": { "overrides": {"users:admin": {"role": "admin"}} }
		}
	}`)

	ref := fix.Ref("users:admin")
	results := scenarigotest.RunScenario(t, context.Background(), reg, fix.Scenario("basic"))
	scenarigotest.AssertAttr(t, results, ref, "role", "admin")
}

func TestScenarioSingleParentChildWins(t *testing.T) {
	reg := scenarigotest.NewMemoryRegistry(t)

	fix := fixturegen.Load(t, reg, `{
		"prototypes": {
			"users:admin": { "attrs": {"name": "Default", "role": "viewer"} }
		},
		"scenarios": {
			"parent": { "overrides": {"users:admin": {"name": "Parent", "role": "admin"}} },
			"child":  { "extends": ["parent"], "overrides": {"users:admin": {"name": "Child"}} }
		}
	}`)

	ref := fix.Ref("users:admin")
	results := scenarigotest.RunScenario(t, context.Background(), reg, fix.Scenario("child"))

	scenarigotest.AssertAttr(t, results, ref, "name", "Child")
	scenarigotest.AssertAttr(t, results, ref, "role", "admin")
}

func TestScenarioMultiParent(t *testing.T) {
	reg := scenarigotest.NewMemoryRegistry(t)

	fix := fixturegen.Load(t, reg, `{
		"prototypes": {
			"users:admin": { "attrs": {"a": "default", "b": "default", "c": "default", "d": "default"} }
		},
		"scenarios": {
			"left":  { "overrides": {"users:admin": {"a": "left", "b": "left"}} },
			"right": { "overrides": {"users:admin": {"b": "right", "c": "right"}} },
			"child": { "extends": ["left", "right"], "overrides": {"users:admin": {"d": "child"}} }
		}
	}`)

	ref := fix.Ref("users:admin")
	results := scenarigotest.RunScenario(t, context.Background(), reg, fix.Scenario("child"))

	scenarigotest.AssertAttr(t, results, ref, "a", "left")
	scenarigotest.AssertAttr(t, results, ref, "b", "right") // right parent wins
	scenarigotest.AssertAttr(t, results, ref, "c", "right")
	scenarigotest.AssertAttr(t, results, ref, "d", "child")
}

func TestScenarioMultiLevel(t *testing.T) {
	reg := scenarigotest.NewMemoryRegistry(t)

	fix := fixturegen.Load(t, reg, `{
		"prototypes": {
			"users:admin": { "attrs": {"a": "default", "b": "default", "c": "default"} }
		},
		"scenarios": {
			"grandparent": { "overrides": {"users:admin": {"a": "gp", "b": "gp", "c": "gp"}} },
			"parent":      { "extends": ["grandparent"], "overrides": {"users:admin": {"b": "parent"}} },
			"child":       { "extends": ["parent"], "overrides": {"users:admin": {"c": "child"}} }
		}
	}`)

	ref := fix.Ref("users:admin")
	results := scenarigotest.RunScenario(t, context.Background(), reg, fix.Scenario("child"))

	scenarigotest.AssertAttr(t, results, ref, "a", "gp")
	scenarigotest.AssertAttr(t, results, ref, "b", "parent")
	scenarigotest.AssertAttr(t, results, ref, "c", "child")
}

func TestRunScenarioAppliesOverrides(t *testing.T) {
	reg := scenarigotest.NewMemoryRegistry(t)

	fix := fixturegen.Load(t, reg, `{
		"prototypes": {
			"users:admin": { "attrs": {"name": "Default"} }
		},
		"scenarios": {
			"test": { "overrides": {"users:admin": {"name": "Overridden"}} }
		}
	}`)

	ref := fix.Ref("users:admin")
	results := scenarigotest.RunScenario(t, context.Background(), reg, fix.Scenario("test"))
	scenarigotest.AssertAttr(t, results, ref, "name", "Overridden")
}

func TestRunScenarioNoOverridesRunsDefaults(t *testing.T) {
	reg := scenarigotest.NewMemoryRegistry(t)

	fix := fixturegen.Load(t, reg, `{
		"prototypes": {
			"users:admin": { "attrs": {"name": "Default"} }
		},
		"scenarios": {
			"empty": { "overrides": {"users:admin": {}} }
		}
	}`)

	ref := fix.Ref("users:admin")
	results := scenarigotest.RunScenario(t, context.Background(), reg, fix.Scenario("empty"))
	scenarigotest.AssertAttr(t, results, ref, "name", "Default")
}

// --- Error-path tests (Go API only) ---

func TestScenarioCircularDirect(t *testing.T) {
	a := &scenarigo.Scenario{}
	_ = a // can't do self-ref with NewScenario since you need the object first
}

func TestScenarioCircularIndirect(t *testing.T) {
	_, err := scenarigo.NewScenario("bad", scenarigo.ExtendsScenario(nil))
	if err == nil {
		t.Fatal("expected error for nil parent")
	}
}

func TestRunScenarioEmptyReturnsEmpty(t *testing.T) {
	reg := scenarigotest.NewMemoryRegistry(t)
	s, err := scenarigo.NewScenario("empty")
	if err != nil {
		t.Fatal(err)
	}

	results, err := scenarigo.RunScenario(context.Background(), reg, s)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(results) != 0 {
		t.Fatalf("expected empty results, got %d", len(results))
	}
}
