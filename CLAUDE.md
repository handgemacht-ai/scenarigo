# scenarigo

Deterministic, composable test fixtures for Go services. Port of ash_scenario from Elixir.

## Key Conventions

- **Functional options**: All configuration via `With*` option functions
- **No global state**: Registry is an explicit struct, no `init()` functions
- **Store interface**: `Create(ctx, typeName, attrs) (map[string]any, error)`
- **Package isolation**: `dag` and `store` packages must NOT import root `scenarigo` package
- **Explicit dependencies**: Use `WithDepRef` — no reflection-based detection
- **No ORM**: Store accepts/returns `map[string]any`

## Project Structure

```
scenarigo.go          # Core types: PrototypeRef, Results, ValueContext, DynamicValue
prototype.go          # Prototype with functional options
registry.go           # Registry: Register, MustRegister, Run
executor.go           # Unexported executor: DAG + layer-parallel execution
scenario.go           # Scenario composition with inheritance
sequence.go           # Per-attribute monotonic counters
errors.go             # Sentinel errors
options.go            # RunOption, Logger interface
dag/                  # Generic DAG with TopologicalLayers (Kahn's algorithm)
store/                # Store interface + MemoryStore
store/pgxstore/       # PostgreSQL store (separate go.mod sub-module)
internal/resolve/     # Dependency attribute resolution
internal/merge/       # Scenario inheritance merging
seed/                 # Seeder interface + FuncSeeder, SQLSeeder, ChainSeeder
scenarigotest/        # Test helpers: TestLogger, NewMemoryRegistry, assertions
```

## Commands

```bash
make test       # go test -race all packages
make lint       # golangci-lint
make vet        # go vet ./...
make examples   # go test ./examples/...
```

## Documentation

- **USAGE_RULES.md**: Public API reference and usage examples. **Keep in sync** when adding or changing public API surface (new functions, options, behavior changes).

## Issue Tracker

Uses `bd` (beads) for issue tracking. Run `bd ready` to find work.
