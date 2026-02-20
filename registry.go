package scenarigo

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
)

// TxFunc wraps execution in a consumer-controlled transaction.
type TxFunc func(ctx context.Context, fn func(context.Context) error) error

// RegistryOption configures a Registry.
type RegistryOption func(*Registry)

// Registry holds registered instances, their CreateFuncs, and executes them.
type Registry struct {
	instances        map[PrototypeRef]*Instance
	createFuncs      map[string]CreateFunc // keyed by type name
	defaultCreateFn  CreateFunc            // fallback when no type-specific CreateFunc
	seqs             *Sequences
	logger           Logger
	txFunc           TxFunc
	layerExecMode    LayerExecutionMode
}

// NewRegistry creates a new Registry with the given options.
func NewRegistry(opts ...RegistryOption) *Registry {
	r := &Registry{
		instances:     make(map[PrototypeRef]*Instance),
		createFuncs:   make(map[string]CreateFunc),
		seqs:          NewSequences(),
		layerExecMode: LayerExecutionSerial,
	}
	for _, opt := range opts {
		opt(r)
	}
	return r
}

// WithLogger sets the logger for the registry.
func WithLogger(l Logger) RegistryOption {
	return func(r *Registry) {
		r.logger = l
	}
}

// WithSequences sets the sequence generator for the registry.
func WithSequences(s *Sequences) RegistryOption {
	return func(r *Registry) {
		r.seqs = s
	}
}

// WithTx sets a transaction wrapper for the registry.
// All creates within a single Run call will be wrapped in this transaction.
func WithTx(fn TxFunc) RegistryOption {
	return func(r *Registry) {
		r.txFunc = fn
	}
}

// WithLayerExecutionMode sets how independent refs within a topological layer
// are executed. The default is LayerExecutionSerial, which is safe for use
// with a single transaction. Set to LayerExecutionParallel for concurrent
// execution within layers. Unknown or empty values fall back to serial.
func WithLayerExecutionMode(mode LayerExecutionMode) RegistryOption {
	return func(r *Registry) {
		switch mode {
		case LayerExecutionParallel:
			r.layerExecMode = LayerExecutionParallel
		default:
			r.layerExecMode = LayerExecutionSerial
		}
	}
}

// WithDefaultCreate sets a fallback CreateFunc used when no type-specific
// CreateFunc is registered. Useful with fixturegen where types are auto-detected.
func WithDefaultCreate(fn CreateFunc) RegistryOption {
	return func(r *Registry) {
		r.defaultCreateFn = fn
	}
}

// registerType registers all instances of a Type and associates a CreateFunc.
func (r *Registry) registerType(t *Type, fn CreateFunc) {
	r.createFuncs[t.name] = fn
	for _, inst := range t.instances {
		if _, exists := r.instances[inst.ref]; exists {
			panic(fmt.Sprintf("%s: %s", ErrDuplicatePrototype, inst.ref))
		}
		r.instances[inst.ref] = inst
	}
}

// Instances returns a copy of the registry's instance map, keyed by ref.String().
func (r *Registry) Instances() map[string]*Instance {
	out := make(map[string]*Instance, len(r.instances))
	for ref, inst := range r.instances {
		out[ref.String()] = inst
	}
	return out
}

// Refs returns all registered prototype references.
func (r *Registry) Refs() []PrototypeRef {
	refs := make([]PrototypeRef, 0, len(r.instances))
	for ref := range r.instances {
		refs = append(refs, ref)
	}
	return refs
}

// Results maps prototype references to their created records.
// Record values may be map[string]any, structs, or pointers to structs.
type Results map[PrototypeRef]Record

// Get returns the result for the given instance, or nil if not found.
func (res Results) Get(inst *Instance) Record {
	if inst == nil {
		return nil
	}
	return res[inst.ref]
}

// Attr resolves a single field from the record at the given ref.
// Returns the field value and true, or nil and false if not found.
func (res Results) Attr(ref PrototypeRef, field string) (any, bool) {
	record, ok := res[ref]
	if !ok {
		return nil, false
	}
	return ResolveField(record, field)
}

// MustAttr resolves a single field from the record at the given ref.
// Panics if the ref or field is not found.
func (res Results) MustAttr(ref PrototypeRef, field string) any {
	v, ok := res.Attr(ref, field)
	if !ok {
		panic("scenarigo: " + ref.String() + " has no field " + field)
	}
	return v
}

// Run creates records for the given runnables and all their transitive
// dependencies, respecting dependency ordering via topological layers.
func (r *Registry) Run(ctx context.Context, entries ...Runnable) (Results, error) {
	seqs := r.seqs
	if seqs == nil {
		seqs = defaultSequences
	}

	// Collect overrides from entries
	overrides := make(map[PrototypeRef]Attrs)
	refs := make([]PrototypeRef, 0, len(entries))
	for _, e := range entries {
		ref := e.protoRef()
		refs = append(refs, ref)
		if o := e.protoOverrides(); o != nil {
			overrides[ref] = o
		}
	}

	e := &executor{
		registry:      r,
		logger:        r.logger,
		seqs:          seqs,
		overrides:     overrides,
		layerExecMode: r.layerExecMode,
	}

	return e.run(ctx, refs)
}

// MemoryCreateFunc is a CreateFunc that returns attrs with a generated UUID id
// and timestamps, suitable for unit tests without a database.
func MemoryCreateFunc(_ context.Context, _ string, attrs Attrs) (Record, error) {
	record := make(Attrs, len(attrs)+3)
	for k, v := range attrs {
		record[k] = v
	}
	if _, ok := record["id"]; !ok {
		record["id"] = uuid.New().String()
	}
	now := time.Now().UTC()
	if _, ok := record["inserted_at"]; !ok {
		record["inserted_at"] = now
	}
	if _, ok := record["updated_at"]; !ok {
		record["updated_at"] = now
	}
	return record, nil
}

// getCreateFunc returns the CreateFunc for an instance, checking instance-level
// override first, then type-level, then registry default.
func (r *Registry) getCreateFunc(inst *Instance) CreateFunc {
	if inst.createFunc != nil {
		return inst.createFunc
	}
	if fn, ok := r.createFuncs[inst.ref.TypeName]; ok {
		return fn
	}
	return r.defaultCreateFn
}

// availableInstancesForType returns the string refs of all registered instances
// of a given type name.
func (r *Registry) availableInstancesForType(typeName string) []string {
	var available []string
	for ref := range r.instances {
		if ref.TypeName == typeName {
			available = append(available, ref.String())
		}
	}
	return available
}

// RegisterInstance adds a single instance directly. Used by fixturegen.
func (r *Registry) RegisterInstance(inst *Instance) error {
	if _, exists := r.instances[inst.ref]; exists {
		return fmt.Errorf("%w: %s", ErrDuplicatePrototype, inst.ref)
	}
	r.instances[inst.ref] = inst
	return nil
}

// RegisterCreateFunc associates a CreateFunc with a type name. Used by fixturegen.
func (r *Registry) RegisterCreateFunc(typeName string, fn CreateFunc) {
	r.createFuncs[typeName] = fn
}

// instanceRefs implements a thread-safe results map used during execution.
type instanceRefs struct {
	mu sync.RWMutex
	m  map[PrototypeRef]Record
}

func (ir *instanceRefs) set(ref PrototypeRef, record Record) {
	ir.mu.Lock()
	ir.m[ref] = record
	ir.mu.Unlock()
}

func (ir *instanceRefs) get(ref PrototypeRef) (Record, bool) {
	ir.mu.RLock()
	r, ok := ir.m[ref]
	ir.mu.RUnlock()
	return r, ok
}

func (ir *instanceRefs) snapshot() Results {
	ir.mu.RLock()
	defer ir.mu.RUnlock()
	out := make(Results, len(ir.m))
	for k, v := range ir.m {
		out[k] = v
	}
	return out
}
