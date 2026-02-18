package scenarigo

import "context"

// Record is the value returned by CreateFunc. It can be a map[string]any (Attrs),
// a struct, or a pointer to a struct. Dependency resolution uses reflection to
// extract field values from struct records.
type Record = any

// IDProvider is an optional interface that struct records can implement to
// provide their ID without relying on reflection. When present, Dep(instance)
// resolution tries this before falling back to struct field lookup.
type IDProvider interface {
	GetID() string
}

// CreateFunc is a function that creates a record from attributes.
// Consumers own the SQL — this replaces the Store interface.
type CreateFunc func(ctx context.Context, typeName string, attrs Attrs) (Record, error)

// InstanceOption configures an Instance during definition.
type InstanceOption func(*Instance)

// WithInstanceCreate sets a per-instance CreateFunc override.
// When set, this CreateFunc is used instead of the type-level one.
func WithInstanceCreate(fn CreateFunc) InstanceOption {
	return func(i *Instance) {
		i.createFunc = fn
	}
}

// Type groups related instances under a shared type name (e.g. "users").
// Define instances via Type.Define(), then register with Type.WithCreate().
type Type struct {
	name      string
	instances []*Instance
}

// NewType creates a new Type with the given name (typically the table name).
func NewType(name string) *Type {
	return &Type{name: name}
}

// Name returns the type name.
func (t *Type) Name() string {
	return t.name
}

// Define creates and registers a named instance under this type.
func (t *Type) Define(name string, attrs Attrs, opts ...InstanceOption) *Instance {
	inst := &Instance{
		ref:   PrototypeRef{TypeName: t.name, Name: name},
		attrs: copyAttrs(attrs),
	}
	for _, opt := range opts {
		opt(inst)
	}
	t.instances = append(t.instances, inst)
	return inst
}

// WithCreate returns a RegistryOption that registers all instances of this Type
// and associates the given CreateFunc.
func (t *Type) WithCreate(fn CreateFunc) RegistryOption {
	return func(r *Registry) {
		r.registerType(t, fn)
	}
}

// WithMemory returns a RegistryOption that registers all instances of this Type
// with an in-memory CreateFunc that returns attrs as-is (with a generated UUID id).
func (t *Type) WithMemory() RegistryOption {
	return func(r *Registry) {
		r.registerType(t, MemoryCreateFunc)
	}
}

// Instance is a named set of attributes belonging to a Type.
// It implements Runnable (no overrides) and can produce an Entry via With().
type Instance struct {
	ref        PrototypeRef
	attrs      Attrs
	dynamics   map[string]DynamicValue
	createFunc CreateFunc // per-instance override, nil means use type-level
}

// Ref returns the instance's prototype reference.
func (i *Instance) Ref() PrototypeRef {
	return i.ref
}

// Attrs returns a copy of the instance's static attributes.
func (i *Instance) Attrs() Attrs {
	return copyAttrs(i.attrs)
}

// With creates an Entry with attribute overrides applied on top of this instance.
func (i *Instance) With(keyvals ...any) Entry {
	if len(keyvals)%2 != 0 {
		panic("scenarigo: With requires even number of arguments (key-value pairs)")
	}
	overrides := make(Attrs, len(keyvals)/2)
	for j := 0; j < len(keyvals); j += 2 {
		key, ok := keyvals[j].(string)
		if !ok {
			panic("scenarigo: With keys must be strings")
		}
		overrides[key] = keyvals[j+1]
	}
	return Entry{instance: i, overrides: overrides}
}

// protoRef implements Runnable.
func (i *Instance) protoRef() PrototypeRef { return i.ref }

// protoOverrides implements Runnable.
func (i *Instance) protoOverrides() Attrs { return nil }

// Entry is an Instance with attribute overrides. Created by Instance.With().
type Entry struct {
	instance  *Instance
	overrides Attrs
}

// protoRef implements Runnable.
func (e Entry) protoRef() PrototypeRef { return e.instance.ref }

// protoOverrides implements Runnable.
func (e Entry) protoOverrides() Attrs { return e.overrides }

// Runnable is anything that can be passed to Registry.Run.
// Both *Instance and Entry implement this interface.
type Runnable interface {
	protoRef() PrototypeRef
	protoOverrides() Attrs
}

// depMarker is a sentinel value placed in attrs to declare a dependency.
type depMarker struct {
	instance *Instance
	field    string // which field to resolve from the dep's result (default: "id")
}

// Dep creates a dependency marker. When the executor encounters this value
// in an instance's attrs, it automatically adds a DAG edge and resolves the
// dependency's "id" field after creation.
func Dep(instance *Instance) depMarker {
	return depMarker{instance: instance, field: "id"}
}

// DepField creates a dependency marker that resolves a specific field from
// the dependency's created record.
func DepField(instance *Instance, field string) depMarker {
	return depMarker{instance: instance, field: field}
}

// Instances returns the type's registered instances.
func (t *Type) Instances() []*Instance {
	return t.instances
}

// SetAttr sets a single attribute on the instance. Used by fixturegen for
// late-binding of dependency markers.
func (i *Instance) SetAttr(key string, value any) {
	i.attrs[key] = value
}

// Dynamics returns the instance's dynamic value map (may be nil).
func (i *Instance) Dynamics() map[string]DynamicValue {
	return i.dynamics
}

// SetDynamics sets the instance's dynamic value map.
func (i *Instance) SetDynamics(m map[string]DynamicValue) {
	i.dynamics = m
}


func copyAttrs(src Attrs) Attrs {
	if src == nil {
		return make(Attrs)
	}
	out := make(Attrs, len(src))
	for k, v := range src {
		out[k] = v
	}
	return out
}
