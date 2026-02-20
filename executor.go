package scenarigo

import (
	"context"
	"fmt"
	"sync"

	"github.com/handgemacht-ai/scenarigo/dag"
	"golang.org/x/sync/errgroup"
)

// executor is the unexported engine that orchestrates instance creation.
type executor struct {
	registry      *Registry
	logger        Logger
	seqs          *Sequences
	overrides     map[PrototypeRef]Attrs
	layerExecMode LayerExecutionMode
}

func (e *executor) run(ctx context.Context, refs []PrototypeRef) (Results, error) {
	// 1. Collect refs + transitive deps
	allRefs, err := e.collectTransitiveDeps(refs)
	if err != nil {
		return nil, err
	}

	// 2. Build DAG from depMarkers in attrs
	d := dag.New[PrototypeRef]()
	for _, ref := range allRefs {
		d.AddNode(ref)
		inst := e.registry.instances[ref]
		for _, dep := range e.depsOf(inst) {
			if err := d.AddEdge(ref, dep); err != nil {
				return nil, fmt.Errorf("%w: %v", ErrCycleDetected, err)
			}
		}
	}

	// 3. Get topological layers
	layers, err := d.TopologicalLayers()
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrCycleDetected, err)
	}

	// 4. Execute with optional transaction
	results := make(Results)
	execFn := func(ctx context.Context) error {
		for _, layer := range layers {
			layerResults, layerErr := e.executeLayer(ctx, layer, results)
			if layerErr != nil {
				return layerErr
			}
			for ref, record := range layerResults {
				results[ref] = record
			}
		}
		return nil
	}

	if e.registry.txFunc != nil {
		if err := e.registry.txFunc(ctx, execFn); err != nil {
			return nil, err
		}
	} else {
		if err := execFn(ctx); err != nil {
			return nil, err
		}
	}

	return results, nil
}

// depsOf extracts dependency refs from an instance's effective attrs
// (base attrs merged with per-run overrides, where overrides win).
func (e *executor) depsOf(inst *Instance) []PrototypeRef {
	effective := make(Attrs, len(inst.attrs))
	for k, v := range inst.attrs {
		effective[k] = v
	}
	if overrides, ok := e.overrides[inst.ref]; ok {
		for k, v := range overrides {
			effective[k] = v
		}
	}
	var deps []PrototypeRef
	for _, v := range effective {
		if dm, ok := v.(depMarker); ok {
			deps = append(deps, dm.instance.ref)
		}
	}
	return deps
}

func (e *executor) collectTransitiveDeps(refs []PrototypeRef) ([]PrototypeRef, error) {
	visited := make(map[PrototypeRef]bool)
	var all []PrototypeRef
	var visit func(ref PrototypeRef) error

	visit = func(ref PrototypeRef) error {
		if visited[ref] {
			return nil
		}
		inst, ok := e.registry.instances[ref]
		if !ok {
			return &NotFoundError{
				Ref:       ref,
				Available: e.registry.availableInstancesForType(ref.TypeName),
			}
		}
		visited[ref] = true
		for _, dep := range e.depsOf(inst) {
			if err := visit(dep); err != nil {
				return err
			}
		}
		all = append(all, ref)
		return nil
	}

	for _, ref := range refs {
		if err := visit(ref); err != nil {
			return nil, err
		}
	}
	return all, nil
}

func (e *executor) executeLayer(ctx context.Context, layer []PrototypeRef, results Results) (Results, error) {
	if e.layerExecMode == LayerExecutionParallel {
		return e.executeLayerParallel(ctx, layer, results)
	}
	return e.executeLayerSerial(ctx, layer, results)
}

func (e *executor) executeLayerSerial(ctx context.Context, layer []PrototypeRef, results Results) (Results, error) {
	layerResults := make(Results, len(layer))
	for _, ref := range layer {
		record, err := func() (retRecord Record, retErr error) {
			defer func() {
				if r := recover(); r != nil {
					retErr = fmt.Errorf("panic in dynamic value for %s: %v", ref, r)
				}
			}()
			return e.createOne(ctx, ref, results)
		}()
		if err != nil {
			return nil, err
		}
		layerResults[ref] = record
	}
	return layerResults, nil
}

func (e *executor) executeLayerParallel(ctx context.Context, layer []PrototypeRef, results Results) (Results, error) {
	var mu sync.Mutex
	layerResults := make(Results)
	g, gctx := errgroup.WithContext(ctx)

	for _, ref := range layer {
		ref := ref
		g.Go(func() (retErr error) {
			defer func() {
				if r := recover(); r != nil {
					retErr = fmt.Errorf("panic in dynamic value for %s: %v", ref, r)
				}
			}()

			record, err := e.createOne(gctx, ref, results)
			if err != nil {
				return err
			}
			mu.Lock()
			layerResults[ref] = record
			mu.Unlock()
			return nil
		})
	}

	if err := g.Wait(); err != nil {
		return nil, err
	}
	return layerResults, nil
}

func (e *executor) createOne(ctx context.Context, ref PrototypeRef, results Results) (Record, error) {
	inst := e.registry.instances[ref]

	// Start with static attrs, resolving depMarkers.
	// Skip attrs that will be replaced by per-run overrides.
	refOverrides := e.overrides[ref]
	attrs := make(Attrs, len(inst.attrs))
	for k, v := range inst.attrs {
		if _, overridden := refOverrides[k]; overridden {
			continue
		}
		if dm, ok := v.(depMarker); ok {
			// Resolve dependency using reflection-aware helper
			depResult, found := results[dm.instance.ref]
			if !found {
				return nil, fmt.Errorf("%w: %s not found in results (needed by %s attr %q)",
					ErrDepResolution, dm.instance.ref, ref, k)
			}
			resolved, err := resolveDepField(depResult, dm.instance.ref, dm.field, k, ref)
			if err != nil {
				return nil, err
			}
			attrs[k] = resolved
		} else {
			attrs[k] = v
		}
	}

	// Resolve dynamic values
	if inst.dynamics != nil {
		for key, fn := range inst.dynamics {
			vc := ValueContext{
				Ref:      ref,
				Attr:     key,
				SeqIndex: e.seqs.Next(ref, key),
				Results:  results,
			}
			attrs[key] = fn(vc)
		}
	}

	// Apply per-run overrides (override wins over everything)
	if overrides, ok := e.overrides[ref]; ok {
		for k, v := range overrides {
			if dm, ok := v.(depMarker); ok {
				depResult, found := results[dm.instance.ref]
				if !found {
					return nil, fmt.Errorf("%w: %s not found in results (needed by %s override attr %q)",
						ErrDepResolution, dm.instance.ref, ref, k)
				}
				resolved, err := resolveDepField(depResult, dm.instance.ref, dm.field, k, ref)
				if err != nil {
					return nil, err
				}
				attrs[k] = resolved
			} else {
				attrs[k] = v
			}
		}
	}

	if e.logger != nil {
		e.logger.Debugf("creating %s with %d attrs", ref, len(attrs))
	}

	// Get CreateFunc
	createFn := e.registry.getCreateFunc(inst)
	if createFn == nil {
		return nil, &MissingCreateFuncError{TypeName: ref.TypeName, Ref: ref}
	}

	record, err := createFn(ctx, ref.TypeName, attrs)
	if err != nil {
		return nil, fmt.Errorf("creating %s: %w: %w", ref, ErrCreateFailed, err)
	}

	if e.logger != nil {
		e.logger.Infof("created %s", ref)
	}

	return record, nil
}
