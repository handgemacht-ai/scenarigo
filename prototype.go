package scenarigo

import "context"

// DepRef declares that a prototype attribute should be populated with the "id"
// of a dependency prototype's created record.
type DepRef struct {
	// Attr is the attribute name to populate (e.g. "blog_id").
	Attr string
	// Ref is the prototype reference whose created record's "id" to use.
	Ref PrototypeRef
}

// CreateFunc is a custom creation function that replaces Store.Create for a prototype.
type CreateFunc func(ctx context.Context, typeName string, attrs map[string]any) (map[string]any, error)

// Prototype defines a named template for creating a record. Prototypes are
// immutable after construction.
type Prototype struct {
	ref        PrototypeRef
	attrs      map[string]any
	dynamics   map[string]DynamicValue
	depRefs    []DepRef
	createFunc CreateFunc
}

// PrototypeOption configures a Prototype during construction.
type PrototypeOption func(*Prototype)

// NewPrototype creates a new Prototype with the given reference and options.
func NewPrototype(ref PrototypeRef, opts ...PrototypeOption) *Prototype {
	p := &Prototype{
		ref:      ref,
		attrs:    make(map[string]any),
		dynamics: make(map[string]DynamicValue),
	}
	for _, opt := range opts {
		opt(p)
	}
	return p
}

// WithAttr sets a static attribute on the prototype.
func WithAttr(key string, value any) PrototypeOption {
	return func(p *Prototype) {
		p.attrs[key] = value
	}
}

// WithDynamic sets a dynamic attribute that is computed at execution time.
func WithDynamic(key string, fn DynamicValue) PrototypeOption {
	return func(p *Prototype) {
		p.dynamics[key] = fn
	}
}

// WithDepRef declares a dependency: attr will be populated with the "id" from
// the created record of the referenced prototype.
func WithDepRef(attr string, ref PrototypeRef) PrototypeOption {
	return func(p *Prototype) {
		p.depRefs = append(p.depRefs, DepRef{Attr: attr, Ref: ref})
	}
}

// WithCreateFunc sets a custom creation function. When set, Store.Create is bypassed.
func WithCreateFunc(fn CreateFunc) PrototypeOption {
	return func(p *Prototype) { p.createFunc = fn }
}

// WithTypeName overrides the TypeName on the prototype's ref.
func WithTypeName(name string) PrototypeOption {
	return func(p *Prototype) {
		p.ref.TypeName = name
	}
}

// Ref returns the prototype's reference.
func (p *Prototype) Ref() PrototypeRef {
	return p.ref
}

// Attrs returns a copy of the prototype's static attributes.
func (p *Prototype) Attrs() map[string]any {
	out := make(map[string]any, len(p.attrs))
	for k, v := range p.attrs {
		out[k] = v
	}
	return out
}

// DepRefs returns the prototype's dependency references.
func (p *Prototype) DepRefs() []DepRef {
	return p.depRefs
}
