package merge_test

import (
	"testing"

	"github.com/handgemacht-ai/scenarigo/internal/merge"
)

func TestMergeAttrsNoConflict(t *testing.T) {
	base := map[string]any{"a": 1}
	overlay := map[string]any{"b": 2}
	result := merge.MergeAttrs(base, overlay)
	if result["a"] != 1 || result["b"] != 2 {
		t.Fatalf("expected {a:1, b:2}, got %v", result)
	}
}

func TestMergeAttrsOverlayWins(t *testing.T) {
	base := map[string]any{"a": 1, "b": 2}
	overlay := map[string]any{"a": 99}
	result := merge.MergeAttrs(base, overlay)
	if result["a"] != 99 {
		t.Fatalf("expected overlay to win, got %v", result["a"])
	}
}

func TestMergeAttrsDoesNotMutateInputs(t *testing.T) {
	base := map[string]any{"a": 1}
	overlay := map[string]any{"b": 2}
	_ = merge.MergeAttrs(base, overlay)
	if _, ok := base["b"]; ok {
		t.Fatal("base was mutated")
	}
	if _, ok := overlay["a"]; ok {
		t.Fatal("overlay was mutated")
	}
}

func TestMergeOverridesParentOnly(t *testing.T) {
	parent := []merge.PrototypeOverride{
		{TypeName: "users", Name: "admin", Attrs: map[string]any{"role": "admin"}},
	}
	result := merge.MergeOverrides(parent, nil)
	if len(result) != 1 || result[0].Attrs["role"] != "admin" {
		t.Fatalf("expected parent passthrough, got %v", result)
	}
}

func TestMergeOverridesChildAdditive(t *testing.T) {
	parent := []merge.PrototypeOverride{
		{TypeName: "users", Name: "admin", Attrs: map[string]any{"role": "admin"}},
	}
	child := []merge.PrototypeOverride{
		{TypeName: "posts", Name: "first", Attrs: map[string]any{"title": "Hello"}},
	}
	result := merge.MergeOverrides(parent, child)
	if len(result) != 2 {
		t.Fatalf("expected 2 overrides, got %d", len(result))
	}
}

func TestMergeOverridesChildWins(t *testing.T) {
	parent := []merge.PrototypeOverride{
		{TypeName: "users", Name: "admin", Attrs: map[string]any{"name": "Parent", "role": "admin"}},
	}
	child := []merge.PrototypeOverride{
		{TypeName: "users", Name: "admin", Attrs: map[string]any{"name": "Child"}},
	}
	result := merge.MergeOverrides(parent, child)
	if len(result) != 1 {
		t.Fatalf("expected 1 merged override, got %d", len(result))
	}
	if result[0].Attrs["name"] != "Child" {
		t.Fatalf("expected child to win, got %v", result[0].Attrs["name"])
	}
	if result[0].Attrs["role"] != "admin" {
		t.Fatalf("expected parent role to survive, got %v", result[0].Attrs["role"])
	}
}

func TestResolveInheritanceSimple(t *testing.T) {
	parent := &merge.Scenario{
		Name: "parent",
		Overrides: []merge.PrototypeOverride{
			{TypeName: "users", Name: "admin", Attrs: map[string]any{"role": "admin"}},
		},
	}
	child := &merge.Scenario{
		Name:    "child",
		Parents: []*merge.Scenario{parent},
		Overrides: []merge.PrototypeOverride{
			{TypeName: "users", Name: "admin", Attrs: map[string]any{"name": "Override"}},
		},
	}

	result, err := merge.ResolveInheritance(child, make(map[*merge.Scenario]bool))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result) != 1 {
		t.Fatalf("expected 1 override, got %d", len(result))
	}
	if result[0].Attrs["name"] != "Override" {
		t.Fatal("expected child name to win")
	}
	if result[0].Attrs["role"] != "admin" {
		t.Fatal("expected parent role to survive")
	}
}

func TestResolveInheritanceCircular(t *testing.T) {
	a := &merge.Scenario{Name: "a"}
	b := &merge.Scenario{Name: "b", Parents: []*merge.Scenario{a}}
	a.Parents = []*merge.Scenario{b}

	_, err := merge.ResolveInheritance(a, make(map[*merge.Scenario]bool))
	if err == nil {
		t.Fatal("expected circular inheritance error")
	}
}
