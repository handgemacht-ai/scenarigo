# scenarigo Usage Rules

Deterministic, composable test fixtures for Go. Define types and instances as Go code, resolve dependencies automatically via `Dep()` markers, create records in topological order.

## Import

```go
import (
    "github.com/handgemacht-ai/scenarigo"
    "github.com/handgemacht-ai/scenarigo/fixturegen"    // optional: JSON-driven fixtures
    "github.com/handgemacht-ai/scenarigo/scenarigotest"  // test helpers
)
```

## Core API: Type → Instance → Run

```go
// Define types and instances (typically in a fixture.go file)
var UserType = scenarigo.NewType("users")

var Alice = UserType.Define("alice", scenarigo.Attrs{
    "first_name": "Alice",
    "last_name":  "Smith",
    "email":      "alice@test.com",
})

var Bob = UserType.Define("bob", scenarigo.Attrs{
    "first_name": "Bob",
    "org_id":     scenarigo.Dep(org.Default),  // dependency on another instance
})
```

### Registry Setup

```go
// With a real CreateFunc (production-like)
reg := scenarigo.NewRegistry(
    user.UserType.WithCreate(user.Create(pool)),
    org.OrgType.WithCreate(org.Create(pool)),
)

// With in-memory CreateFunc (unit tests)
reg := scenarigo.NewRegistry(
    user.UserType.WithMemory(),
    org.OrgType.WithMemory(),
)

// Test helper (adds logger, sequences, default memory CreateFunc)
reg := scenarigotest.NewMemoryRegistry(t,
    user.UserType.WithMemory(),
    org.OrgType.WithMemory(),
)
```

### Running

```go
// Pass instances and entries directly to Run
results, err := reg.Run(ctx,
    user.Alice.With("role", "admin"),   // Entry with overrides
    user.Bob,                            // *Instance (no overrides)
    course.Math,                         // *Instance (no overrides)
)

// Access results
alice := results.Get(user.Alice)         // map[string]any
aliceID := results[user.Alice.Ref()]["id"]
```

## Dependencies via Dep()

```go
var Math = CourseType.Define("math", scenarigo.Attrs{
    "title":          "Math 101",
    "institution_id": scenarigo.Dep(org.Default),             // resolves to org.Default's "id"
    "created_by_id":  scenarigo.DepField(user.Alice, "id"),   // explicit field
})
```

`Dep(instance)` resolves to the dependency's `"id"` field. `DepField(instance, "field")` resolves a specific field. The executor automatically adds DAG edges and resolves values after creation.

### Dependency Overrides at Run Time

`Dep()` markers work inside `.With()` overrides, allowing you to swap dependencies per run:

```go
results, err := reg.Run(ctx,
    user.Alice,
    org.Acme,
    org.Beta,
    // Override the org dependency for Bob at run time
    user.Bob.With("org_id", scenarigo.Dep(org.Beta)),
)
```

The overridden dependency is resolved exactly like a static `Dep()` — the DAG is rebuilt from effective attrs (base merged with overrides), so the new dependency is automatically included and ordered correctly.

## CreateFunc

Consumers own the SQL. CreateFunc is registered per-type:

```go
func Create(pool *pgxpool.Pool) scenarigo.CreateFunc {
    return func(ctx context.Context, typeName string, attrs scenarigo.Attrs) (scenarigo.Attrs, error) {
        var rec Record
        err := pool.QueryRow(ctx, "INSERT INTO users (...) VALUES (...) RETURNING *", ...).Scan(&rec)
        return scenarigo.Attrs{"id": rec.ID.String(), ...}, err
    }
}
```

Per-instance override:
```go
var Admin = UserType.Define("admin", scenarigo.Attrs{...},
    scenarigo.WithInstanceCreate(func(ctx context.Context, typeName string, attrs scenarigo.Attrs) (scenarigo.Attrs, error) {
        // different creation path for this instance
    }),
)
```

## Execution Mode

By default, independent refs within a topological layer are executed **serially**. This is safe for single-transaction use (e.g., all creates wrapped in one `pgx.Tx`).

Opt into parallel execution when the store supports concurrent access:

```go
reg := scenarigo.NewRegistry(
    scenarigo.WithLayerExecutionMode(scenarigo.LayerExecutionParallel),
    user.UserType.WithCreate(user.Create(pool)),
)
```

| Mode | Constant | Behavior |
|---|---|---|
| Serial (default) | `LayerExecutionSerial` | Refs in a layer created one-by-one |
| Parallel | `LayerExecutionParallel` | Refs in a layer created concurrently via errgroup |

Unknown or empty mode values fall back to serial.

## Transaction Support

Combine `WithTx` with the default serial execution mode for safe single-transaction runs:

```go
scenarigo.NewRegistry(
    // Serial is the default — safe with a single pgx.Tx
    scenarigo.WithTx(func(ctx context.Context, fn func(context.Context) error) error {
        tx, err := pool.Begin(ctx)
        if err != nil { return err }
        defer tx.Rollback(ctx)
        if err := fn(context.WithValue(ctx, txKey{}, tx)); err != nil { return err }
        return tx.Commit(ctx)
    }),
)
```

## JSON Fixtures (fixturegen)

For cases where JSON-driven fixture loading is preferred:

```json
{
    "prototypes": {
        "type:name": {
            "attrs": {
                "key": "value",
                "foreign_key": "$ref:type:name",
                "computed_field": "$dynamic"
            }
        }
    }
}
```

- **`$ref:type:name`** in attrs — auto-detected dependency reference (resolves to dep's "id")
- **`$dynamic`** — placeholder for values wired via `AddDynamic`
- No more `dep_refs` or `scenarios` sections

```go
reg := scenarigotest.NewMemoryRegistry(t)
fix := fixturegen.Load(t, reg, `{
    "prototypes": {
        "users:default":  {"attrs": {"name": "Alice"}},
        "blogs:default":  {"attrs": {"title": "My Blog", "owner_id": "$ref:users:default"}}
    }
}`)

results := scenarigotest.Run(t, ctx, reg, fix.Instance("blogs:default"))
```

### Dynamic Values

```go
fix.AddDynamic(fix.Ref("users:default"), "email", func(vc scenarigo.ValueContext) any {
    return fmt.Sprintf("user-%d@test.com", vc.SeqIndex)
})
fix.Build(t) // or fix.BuildAll() outside tests
```

### Custom CreateFunc (fixturegen)

```go
fix.AddCreateFunc("users", func(ctx context.Context, typeName string, attrs scenarigo.Attrs) (scenarigo.Attrs, error) {
    attrs["id"] = "custom-id"
    return attrs, nil
})
```

Note: `AddCreateFunc` takes a type name string (not a PrototypeRef).

## Co-located Fixtures

Place fixture definitions next to model files, excluded from production via build tag:

```
models/tenant/
    model.go              # production — always compiled
    fixture.go            # //go:build scenario — only compiled with -tags scenario
```

Each `fixture.go`:

```go
//go:build scenario

package tenant

import "github.com/handgemacht-ai/scenarigo"

var TenantType = scenarigo.NewType("tenants")

var Default = TenantType.Define("default", scenarigo.Attrs{
    "name":    "Test Tenant",
    "is_root": false,
})

// Create returns a CreateFunc for the tenant type
func Create(pool *pgxpool.Pool) scenarigo.CreateFunc {
    return func(ctx context.Context, typeName string, attrs scenarigo.Attrs) (scenarigo.Attrs, error) {
        // consumer owns the SQL
    }
}
```

Central assembly (also behind build tag):

```go
//go:build scenario

package scenarios

func Setup(pool *pgxpool.Pool) *scenarigo.Registry {
    return scenarigo.NewRegistry(
        tenant.TenantType.WithCreate(tenant.Create(pool)),
        user.UserType.WithCreate(user.Create(pool)),
        session.SessionType.WithCreate(session.Create(pool)),
    )
}
```

Build: `go build -tags scenario` for dev server, plain `go build` for production.

## Test Helpers (`scenarigotest`)

| Function | Purpose |
|---|---|
| `NewMemoryRegistry(t, opts...)` | Registry with logger + sequences + default memory CreateFunc |
| `TestLogger(t)` | Logger that writes to t.Logf |
| `Run(t, ctx, reg, entries...)` | Run runnables, fail on error |
| `AssertCreated(t, results, ref)` | Assert ref exists in results |
| `AssertAttr(t, results, ref, key, want)` | Assert attribute equals value |
| `AssertAttrNotEmpty(t, results, ref, key)` | Assert attribute is non-zero |

## API Summary

| Type/Function | Purpose |
|---|---|
| `NewType(name)` | Create a type (table name) |
| `Type.Define(name, attrs, opts...)` | Define an instance under a type |
| `Type.WithCreate(fn)` | RegistryOption: register type + instances + CreateFunc |
| `Type.WithMemory()` | RegistryOption: register type + instances with memory CreateFunc |
| `Instance.With(keyvals...)` | Create Entry with attribute overrides |
| `Instance.Ref()` | Get PrototypeRef |
| `Dep(instance)` | Dependency marker (resolves to dep's "id") |
| `DepField(instance, field)` | Dependency marker (resolves to specific field) |
| `WithInstanceCreate(fn)` | InstanceOption: per-instance CreateFunc override |
| `NewRegistry(opts...)` | Create registry |
| `WithLogger(l)` | RegistryOption: set logger |
| `WithTx(fn)` | RegistryOption: transaction wrapper |
| `WithLayerExecutionMode(mode)` | RegistryOption: serial (default) or parallel layer execution |
| `WithDefaultCreate(fn)` | RegistryOption: fallback CreateFunc |
| `Registry.Run(ctx, entries...)` | Run runnables, return Results |
| `Results.Get(instance)` | Lookup result by instance |
| `MemoryCreateFunc` | Exported in-memory CreateFunc (UUID + timestamps) |

## Rules

1. Types group instances. CreateFunc is per-type (not per-instance, unless WithInstanceCreate is used).
2. `Dep(instance)` in attrs auto-adds DAG edges and resolves to the dep's "id" after creation.
3. `Instance.With("key", value)` creates an Entry with overrides — overrides win over everything. `Dep()` markers work inside `.With()` for swapping dependencies at run time.
4. Requesting an instance auto-includes all transitive deps. Only pass leaf instances.
5. Independent instances in the same DAG layer execute serially by default. Use `WithLayerExecutionMode(LayerExecutionParallel)` for concurrent execution.
6. Use `//go:build scenario` for fixture files excluded from production.
7. Dynamic values use `$dynamic` placeholder in fixturegen JSON, or `SetDynamics` in Go API.
8. `ValueContext` fields: `Ref`, `Attr`, `SeqIndex` (int64, monotonic counter), `Results` (read-only prior records).
