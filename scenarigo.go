// Package scenarigo provides deterministic, composable test fixtures for Go
// services. It implements a named-prototype model with automatic dependency
// resolution, layer-based parallel execution, and scenario composition.
package scenarigo

// PrototypeRef uniquely identifies a prototype by its type name and instance name.
type PrototypeRef struct {
	// TypeName is the database table or resource type (e.g. "users", "posts").
	TypeName string
	// Name is the unique instance name within the type (e.g. "default", "admin").
	Name string
}

// String returns a human-readable representation of the reference.
func (r PrototypeRef) String() string {
	return r.TypeName + ":" + r.Name
}

// Ref creates a PrototypeRef with the given type and name.
func Ref(typeName, name string) PrototypeRef {
	return PrototypeRef{TypeName: typeName, Name: name}
}

// Attrs is a convenience alias for prototype attribute maps.
type Attrs = map[string]any

// Results maps prototype references to their created records.
type Results map[PrototypeRef]map[string]any

// ValueContext provides context to dynamic value functions during attribute resolution.
type ValueContext struct {
	// Ref is the prototype reference being created.
	Ref PrototypeRef
	// Attr is the attribute name being resolved.
	Attr string
	// SeqIndex is the monotonically incrementing sequence index for this attribute.
	SeqIndex int64
	// Results is a read-only snapshot of previously created records.
	Results Results
	// RunCtx holds per-run context values.
	RunCtx map[string]any
}

// DynamicValue is a function that computes an attribute value at execution time.
type DynamicValue func(ValueContext) any
