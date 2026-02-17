package scenarigo

import (
	"context"
	"fmt"

	"github.com/handgemacht-ai/scenarigo/internal/merge"
)

// PrototypeOverride pairs a prototype reference with attribute overrides
// to apply during scenario execution.
type PrototypeOverride struct {
	// Ref is the prototype reference to override.
	Ref PrototypeRef
	// Attrs are the attribute overrides.
	Attrs map[string]any
}

// Scenario is a named collection of prototype overrides that supports
// single and multiple inheritance with child-wins semantics.
type Scenario struct {
	name      string
	extends   []*Scenario
	overrides []PrototypeOverride
	resolved  []PrototypeOverride
}

// ScenarioOption configures a Scenario during construction.
type ScenarioOption func(*scenarioBuilder)

type scenarioBuilder struct {
	parents   []*Scenario
	overrides []PrototypeOverride
}

// ExtendsScenario adds a parent scenario. Multiple calls establish left-to-right
// merge order. Returns an error at NewScenario time if parent is nil.
func ExtendsScenario(parent *Scenario) ScenarioOption {
	return func(b *scenarioBuilder) {
		b.parents = append(b.parents, parent)
	}
}

// WithPrototypeOverride adds attribute overrides for a specific prototype.
func WithPrototypeOverride(ref PrototypeRef, attrs map[string]any) ScenarioOption {
	return func(b *scenarioBuilder) {
		b.overrides = append(b.overrides, PrototypeOverride{Ref: ref, Attrs: attrs})
	}
}

// NewScenario creates a new Scenario, eagerly resolving inheritance. Returns an
// error if circular inheritance is detected or if a nil parent is provided.
func NewScenario(name string, opts ...ScenarioOption) (*Scenario, error) {
	b := &scenarioBuilder{}
	for _, opt := range opts {
		opt(b)
	}

	for i, p := range b.parents {
		if p == nil {
			return nil, fmt.Errorf("nil parent at index %d for scenario %q", i, name)
		}
	}

	s := &Scenario{
		name:      name,
		extends:   b.parents,
		overrides: b.overrides,
	}

	// Convert to internal merge types
	ms := toMergeScenario(s)
	resolved, err := merge.ResolveInheritance(ms, make(map[*merge.Scenario]bool))
	if err != nil {
		return nil, err
	}

	// Convert back
	s.resolved = fromMergeOverrides(resolved)
	return s, nil
}

// Name returns the scenario's name.
func (s *Scenario) Name() string {
	return s.name
}

// Resolved returns the fully resolved prototype overrides after inheritance.
func (s *Scenario) Resolved() []PrototypeOverride {
	return s.resolved
}

// RunScenario executes a scenario against a registry. It extracts all prototype
// refs from resolved overrides and calls Registry.Run with appropriate overrides.
func RunScenario(ctx context.Context, reg *Registry, s *Scenario, opts ...RunOption) (Results, error) {
	var refs []PrototypeRef
	var runOpts []RunOption

	for _, o := range s.resolved {
		refs = append(refs, o.Ref)
		if len(o.Attrs) > 0 {
			runOpts = append(runOpts, WithOverride(o.Ref, o.Attrs))
		}
	}

	runOpts = append(runOpts, opts...)
	return reg.Run(ctx, refs, runOpts...)
}

func toMergeScenario(s *Scenario) *merge.Scenario {
	ms := &merge.Scenario{
		Name: s.name,
	}
	for _, o := range s.overrides {
		ms.Overrides = append(ms.Overrides, merge.PrototypeOverride{
			TypeName: o.Ref.TypeName,
			Name:     o.Ref.Name,
			Attrs:    o.Attrs,
		})
	}
	for _, parent := range s.extends {
		ms.Parents = append(ms.Parents, toMergeScenario(parent))
	}
	return ms
}

func fromMergeOverrides(mos []merge.PrototypeOverride) []PrototypeOverride {
	out := make([]PrototypeOverride, len(mos))
	for i, mo := range mos {
		out[i] = PrototypeOverride{
			Ref:   Ref(mo.TypeName, mo.Name),
			Attrs: mo.Attrs,
		}
	}
	return out
}
