// Package fixturegen provides a JSON-driven fixture loader for scenarigo.
// It allows defining prototypes in JSON (inline or file) and wiring dynamic
// values and custom create functions from Go.
package fixturegen

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/handgemacht-ai/scenarigo"
)

// Fixture holds parsed JSON definitions and Go-side additions (dynamics, create funcs).
// Call Build or BuildAll to register instances, then use Ref to look up references.
type Fixture struct {
	reg    *scenarigo.Registry
	schema fixtureSchema
	dynMap map[scenarigo.PrototypeRef]map[string]scenarigo.DynamicValue
	cfMap  map[string]scenarigo.CreateFunc // keyed by type name
	built  bool
	// instances tracks created instances for Dep resolution
	instances map[scenarigo.PrototypeRef]*scenarigo.Instance
}

func newFixture(reg *scenarigo.Registry, schema fixtureSchema) *Fixture {
	return &Fixture{
		reg:       reg,
		schema:    schema,
		dynMap:    make(map[scenarigo.PrototypeRef]map[string]scenarigo.DynamicValue),
		cfMap:     make(map[string]scenarigo.CreateFunc),
		instances: make(map[scenarigo.PrototypeRef]*scenarigo.Instance),
	}
}

// Parse parses inline JSON and returns a Fixture. If no $dynamic placeholders
// exist, instances are registered immediately (auto-build).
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

// Load parses inline JSON and returns a Fixture. Calls t.Fatal on error.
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

// Instance returns the *Instance for a given "type:name" key.
// Panics if not found or not built.
func (f *Fixture) Instance(key string) *scenarigo.Instance {
	if !f.built {
		panic("fixturegen: Instance called before Build")
	}
	ref, err := parseRef(key)
	if err != nil {
		panic(err)
	}
	inst, ok := f.instances[ref]
	if !ok {
		panic(fmt.Sprintf("fixturegen: unknown instance %s", key))
	}
	return inst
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

// AddCreateFunc attaches a custom create function to a type.
func (f *Fixture) AddCreateFunc(typeName string, fn scenarigo.CreateFunc) {
	if f.built {
		panic("fixturegen: AddCreateFunc called after Build")
	}
	f.cfMap[typeName] = fn
}

// BuildAll registers all instances. It is idempotent.
func (f *Fixture) BuildAll() error {
	if f.built {
		return nil
	}
	f.built = true

	// First pass: create all instances (without dep resolution, just collecting)
	// We need all instances created first so $ref: can resolve to Instance pointers.
	type pending struct {
		ref  scenarigo.PrototypeRef
		ps   prototypeSchema
		inst *scenarigo.Instance
	}

	// Create bare instances first to build the ref->Instance map
	var items []pending
	for key, ps := range f.schema.Prototypes {
		ref, err := parseRef(key)
		if err != nil {
			return fmt.Errorf("fixturegen: %w", err)
		}
		items = append(items, pending{ref: ref, ps: ps})
	}

	// Build a temporary Type per type-name to produce Instances
	types := make(map[string]*scenarigo.Type)
	for _, item := range items {
		if _, ok := types[item.ref.TypeName]; !ok {
			types[item.ref.TypeName] = scenarigo.NewType(item.ref.TypeName)
		}
	}

	// Create instances with static attrs only (no deps yet)
	tempInstances := make(map[scenarigo.PrototypeRef]*scenarigo.Instance)
	for _, item := range items {
		attrs := make(scenarigo.Attrs)
		for attr, val := range item.ps.Attrs {
			if s, ok := val.(string); ok && s == dynamicPlaceholder {
				continue
			}
			if s, ok := val.(string); ok && strings.HasPrefix(s, refPrefix) {
				// Will be resolved in second pass
				continue
			}
			attrs[attr] = val
		}

		// Get dynamic values for this instance
		var instOpts []scenarigo.InstanceOption
		// We'll use a temporary type to define the instance
		t := types[item.ref.TypeName]
		inst := t.Define(item.ref.Name, attrs, instOpts...)
		tempInstances[item.ref] = inst

		// Set dynamics
		if dyns, ok := f.dynMap[item.ref]; ok {
			if inst.Dynamics() == nil {
				inst.SetDynamics(make(map[string]scenarigo.DynamicValue))
			}
			for attr, fn := range dyns {
				inst.Dynamics()[attr] = fn
			}
		}
	}

	// Second pass: resolve $ref: in attrs to Dep markers
	for _, item := range items {
		inst := tempInstances[item.ref]
		for attr, val := range item.ps.Attrs {
			if s, ok := val.(string); ok && strings.HasPrefix(s, refPrefix) {
				depKey := s[len(refPrefix):]
				depRef, err := parseRef(depKey)
				if err != nil {
					return fmt.Errorf("fixturegen: attr %q ref %q: %w", attr, s, err)
				}
				depInst, ok := tempInstances[depRef]
				if !ok {
					return fmt.Errorf("fixturegen: attr %q references unknown prototype %q", attr, depKey)
				}
				inst.SetAttr(attr, scenarigo.Dep(depInst))
			}
		}
	}

	// Register instances and CreateFuncs with the registry
	for typeName, t := range types {
		if fn, ok := f.cfMap[typeName]; ok {
			f.reg.RegisterCreateFunc(typeName, fn)
		}
		for _, inst := range t.Instances() {
			if err := f.reg.RegisterInstance(inst); err != nil {
				return fmt.Errorf("fixturegen: registering %s: %w", inst.Ref(), err)
			}
			f.instances[inst.Ref()] = inst
		}
	}

	return nil
}

// Build registers all instances. Calls t.Fatal on error.
func (f *Fixture) Build(t testing.TB) {
	t.Helper()
	if err := f.BuildAll(); err != nil {
		t.Fatalf("%v", err)
	}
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
