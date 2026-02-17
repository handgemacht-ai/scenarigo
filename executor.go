package scenarigo

import (
	"context"
	"fmt"
	"sync"

	"github.com/handgemacht-ai/scenarigo/dag"
	"github.com/handgemacht-ai/scenarigo/internal/resolve"
	"github.com/handgemacht-ai/scenarigo/store"
	"golang.org/x/sync/errgroup"
)

// executor is the unexported engine that orchestrates prototype creation.
type executor struct {
	registry  *Registry
	store     store.Store
	logger    Logger
	seqs      *Sequences
	overrides map[PrototypeRef]map[string]any
}

func (e *executor) run(ctx context.Context, refs []PrototypeRef) (Results, error) {
	// 1. Collect refs + transitive deps
	allRefs, err := e.collectTransitiveDeps(refs)
	if err != nil {
		return nil, err
	}

	// 2. Build DAG
	d := dag.New[PrototypeRef]()
	for _, ref := range allRefs {
		d.AddNode(ref)
		p := e.registry.prototypes[ref]
		for _, dr := range p.depRefs {
			if err := d.AddEdge(ref, dr.Ref); err != nil {
				return nil, fmt.Errorf("%w: %v", ErrCycleDetected, err)
			}
		}
	}

	// 3. Get topological layers
	layers, err := d.TopologicalLayers()
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrCycleDetected, err)
	}

	// 4. Handle transactions
	var txStore store.Transactional
	var isTx bool
	if e.store != nil {
		txStore, isTx = e.store.(store.Transactional)
	}
	if isTx {
		var txCtx context.Context
		txCtx, err = txStore.Begin(ctx)
		if err != nil {
			return nil, fmt.Errorf("beginning transaction: %w", err)
		}
		ctx = txCtx
		defer func() {
			if err != nil {
				_ = txStore.Rollback(ctx)
			}
		}()
	}

	// 5. Execute layers
	results := make(Results)
	for _, layer := range layers {
		layerResults, layerErr := e.executeLayer(ctx, layer, results)
		if layerErr != nil {
			err = layerErr
			return nil, layerErr
		}
		for ref, record := range layerResults {
			results[ref] = record
		}
	}

	// 6. Commit transaction
	if isTx {
		if commitErr := txStore.Commit(ctx); commitErr != nil {
			err = commitErr
			return nil, fmt.Errorf("committing transaction: %w", commitErr)
		}
	}

	return results, nil
}

func (e *executor) collectTransitiveDeps(refs []PrototypeRef) ([]PrototypeRef, error) {
	visited := make(map[PrototypeRef]bool)
	var all []PrototypeRef
	var visit func(ref PrototypeRef) error

	visit = func(ref PrototypeRef) error {
		if visited[ref] {
			return nil
		}
		p, ok := e.registry.prototypes[ref]
		if !ok {
			return fmt.Errorf("%w: %s", ErrNotFound, ref)
		}
		visited[ref] = true
		for _, dr := range p.depRefs {
			if err := visit(dr.Ref); err != nil {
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
	if len(layer) == 1 {
		record, err := e.createOne(ctx, layer[0], results)
		if err != nil {
			return nil, err
		}
		return Results{layer[0]: record}, nil
	}

	// Parallel execution within layer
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

func (e *executor) createOne(ctx context.Context, ref PrototypeRef, results Results) (map[string]any, error) {
	p := e.registry.prototypes[ref]

	// Start with static attrs
	attrs := p.Attrs()

	// Resolve dynamic values
	for key, fn := range p.dynamics {
		vc := ValueContext{
			Ref:      ref,
			Attr:     key,
			SeqIndex: e.seqs.Next(ref, key),
			Results:  results,
		}
		attrs[key] = fn(vc)
	}

	// Resolve dependency references
	depRefs := make([]resolve.DepRef, len(p.depRefs))
	for i, dr := range p.depRefs {
		depRefs[i] = resolve.DepRef{Attr: dr.Attr, Key: dr.Ref.String()}
	}
	// Convert Results to string-keyed map for resolve package
	stringResults := make(map[string]map[string]any, len(results))
	for k, v := range results {
		stringResults[k.String()] = v
	}
	resolved, err := resolve.Attrs(attrs, depRefs, stringResults)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrDepResolution, err)
	}
	attrs = resolved

	// Apply per-run overrides (override wins over everything)
	if overrides, ok := e.overrides[ref]; ok {
		for k, v := range overrides {
			attrs[k] = v
		}
	}

	if e.logger != nil {
		e.logger.Debugf("creating %s with %d attrs", ref, len(attrs))
	}

	// Call create func or store
	var record map[string]any
	if p.createFunc != nil {
		record, err = p.createFunc(ctx, ref.TypeName, attrs)
	} else if e.store != nil {
		record, err = e.store.Create(ctx, ref.TypeName, attrs)
	} else {
		return nil, fmt.Errorf("creating %s: no store configured and no CreateFunc set", ref)
	}
	if err != nil {
		return nil, fmt.Errorf("creating %s: %w: %w", ref, ErrStoreFailed, err)
	}

	if e.logger != nil {
		e.logger.Infof("created %s", ref)
	}

	return record, nil
}
