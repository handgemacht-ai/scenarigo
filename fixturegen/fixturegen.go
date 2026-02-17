// Package fixturegen provides a JSON-driven fixture loader for scenarigo.
// It allows defining prototypes and scenarios in JSON (inline or file) and
// wiring dynamic values and custom create functions from Go.
package fixturegen

import (
	"encoding/json"
	"fmt"
	"os"
	"testing"

	"github.com/handgemacht-ai/scenarigo"
)

// Fixture holds parsed JSON definitions and Go-side additions (dynamics, create funcs).
// Call Build or BuildAll to register prototypes, then use Scenario to retrieve named scenarios.
type Fixture struct {
	reg     *scenarigo.Registry
	schema  fixtureSchema
	dynMap  map[scenarigo.PrototypeRef]map[string]scenarigo.DynamicValue
	cfMap   map[scenarigo.PrototypeRef]scenarigo.CreateFunc
	built   bool
	scenMap map[string]*scenarigo.Scenario
}

func newFixture(reg *scenarigo.Registry, schema fixtureSchema) *Fixture {
	return &Fixture{
		reg:     reg,
		schema:  schema,
		dynMap:  make(map[scenarigo.PrototypeRef]map[string]scenarigo.DynamicValue),
		cfMap:   make(map[scenarigo.PrototypeRef]scenarigo.CreateFunc),
		scenMap: make(map[string]*scenarigo.Scenario),
	}
}

// Parse parses inline JSON and returns a Fixture. If no $dynamic placeholders
// exist, prototypes are registered immediately (auto-build).
func Parse(reg *scenarigo.Registry, jsonStr string) (*Fixture, error) {
	var schema fixtureSchema
	if err := json.Unmarshal([]byte(jsonStr), &schema); err != nil {
		return nil, fmt.Errorf("fixturegen: invalid JSON: %w", err)
	}
	f := newFixture(reg, schema)
	if !f.hasDynamicPlaceholders() {
		if err := f.BuildAll(); err != nil {
			return nil, err
		}
	}
	return f, nil
}

// ParseFile reads a JSON file and delegates to Parse.
func ParseFile(reg *scenarigo.Registry, path string) (*Fixture, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("fixturegen: reading %s: %w", path, err)
	}
	return Parse(reg, string(data))
}

// Load parses inline JSON and returns a Fixture. If no $dynamic placeholders
// exist, prototypes are registered immediately (auto-build).
func Load(t testing.TB, reg *scenarigo.Registry, jsonStr string) *Fixture {
	t.Helper()
	f, err := Parse(reg, jsonStr)
	if err != nil {
		t.Fatalf("%v", err)
	}
	return f
}

// LoadFile reads a JSON file and delegates to Load.
func LoadFile(t testing.TB, reg *scenarigo.Registry, path string) *Fixture {
	t.Helper()
	f, err := ParseFile(reg, path)
	if err != nil {
		t.Fatalf("%v", err)
	}
	return f
}

// Ref parses a "type:name" key into a PrototypeRef.
func (f *Fixture) Ref(key string) scenarigo.PrototypeRef {
	ref, err := parseRef(key)
	if err != nil {
		panic(err)
	}
	return ref
}

// AddDynamic registers a dynamic value function for an attribute marked as $dynamic.
func (f *Fixture) AddDynamic(ref scenarigo.PrototypeRef, attr string, fn scenarigo.DynamicValue) {
	if f.built {
		panic("fixturegen: AddDynamic called after Build")
	}
	if f.dynMap[ref] == nil {
		f.dynMap[ref] = make(map[string]scenarigo.DynamicValue)
	}
	f.dynMap[ref][attr] = fn
}

// AddCreateFunc attaches a custom create function to a prototype.
func (f *Fixture) AddCreateFunc(ref scenarigo.PrototypeRef, fn scenarigo.CreateFunc) {
	if f.built {
		panic("fixturegen: AddCreateFunc called after Build")
	}
	f.cfMap[ref] = fn
}

// BuildAll registers all prototypes and builds all scenarios. It is idempotent.
func (f *Fixture) BuildAll() error {
	if f.built {
		return nil
	}
	f.built = true

	// Register prototypes.
	for key, ps := range f.schema.Prototypes {
		ref, err := parseRef(key)
		if err != nil {
			return fmt.Errorf("fixturegen: %w", err)
		}

		var opts []scenarigo.PrototypeOption

		// Static attrs (skip $dynamic placeholders).
		for attr, val := range ps.Attrs {
			if s, ok := val.(string); ok && s == dynamicPlaceholder {
				continue
			}
			opts = append(opts, scenarigo.WithAttr(attr, val))
		}

		// Dep refs.
		for attr, refStr := range ps.DepRefs {
			depKey := refStr
			if len(depKey) > len(refPrefix) && depKey[:len(refPrefix)] == refPrefix {
				depKey = depKey[len(refPrefix):]
			}
			depRef, err := parseRef(depKey)
			if err != nil {
				return fmt.Errorf("fixturegen: dep_ref %q: %w", refStr, err)
			}
			opts = append(opts, scenarigo.WithDepRef(attr, depRef))
		}

		// Dynamic values.
		if dyns, ok := f.dynMap[ref]; ok {
			for attr, fn := range dyns {
				opts = append(opts, scenarigo.WithDynamic(attr, fn))
			}
		}

		// Create func.
		if cf, ok := f.cfMap[ref]; ok {
			opts = append(opts, scenarigo.WithCreateFunc(cf))
		}

		p := scenarigo.NewPrototype(ref, opts...)
		if err := f.reg.Register(p); err != nil {
			return fmt.Errorf("fixturegen: registering %s: %w", key, err)
		}
	}

	// Build scenarios in dependency order (extends references).
	for name, ss := range f.schema.Scenarios {
		if _, err := f.buildScenarioErr(name, ss); err != nil {
			return err
		}
	}

	return nil
}

// Build registers all prototypes and builds all scenarios. It is idempotent.
func (f *Fixture) Build(t testing.TB) {
	t.Helper()
	if err := f.BuildAll(); err != nil {
		t.Fatalf("%v", err)
	}
}

func (f *Fixture) buildScenarioErr(name string, ss scenarioSchema) (*scenarigo.Scenario, error) {
	if s, ok := f.scenMap[name]; ok {
		return s, nil
	}

	var opts []scenarigo.ScenarioOption

	// Resolve parent scenarios.
	for _, parentName := range ss.Extends {
		parentSchema, ok := f.schema.Scenarios[parentName]
		if !ok {
			return nil, fmt.Errorf("fixturegen: scenario %q extends unknown scenario %q", name, parentName)
		}
		parent, err := f.buildScenarioErr(parentName, parentSchema)
		if err != nil {
			return nil, err
		}
		opts = append(opts, scenarigo.ExtendsScenario(parent))
	}

	// Add overrides.
	for refKey, attrs := range ss.Overrides {
		ref, err := parseRef(refKey)
		if err != nil {
			return nil, fmt.Errorf("fixturegen: scenario %q override: %w", name, err)
		}
		opts = append(opts, scenarigo.WithPrototypeOverride(ref, attrs))
	}

	s, err := scenarigo.NewScenario(name, opts...)
	if err != nil {
		return nil, fmt.Errorf("fixturegen: creating scenario %q: %w", name, err)
	}
	f.scenMap[name] = s
	return s, nil
}

// Scenario returns a named scenario. Panics if not found or not built.
func (f *Fixture) Scenario(name string) *scenarigo.Scenario {
	if !f.built {
		panic("fixturegen: Scenario called before Build")
	}
	s, ok := f.scenMap[name]
	if !ok {
		panic("fixturegen: unknown scenario " + name)
	}
	return s
}

// hasDynamicPlaceholders checks if any prototype attribute uses $dynamic.
func (f *Fixture) hasDynamicPlaceholders() bool {
	for _, ps := range f.schema.Prototypes {
		for _, val := range ps.Attrs {
			if s, ok := val.(string); ok && s == dynamicPlaceholder {
				return true
			}
		}
	}
	return false
}
