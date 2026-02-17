# scenarigo Usage Rules

Deterministic, composable test fixtures for Go. Define prototypes as JSON, resolve dependencies automatically, create records in topological order.

## Import

```go
import (
    "github.com/handgemacht-ai/scenarigo"
    "github.com/handgemacht-ai/scenarigo/fixturegen"
    "github.com/handgemacht-ai/scenarigo/scenarigotest" // test helpers
)
```

## JSON Schema

```json
{
    "prototypes": {
        "type:name": {
            "attrs": {"key": "value"},
            "dep_refs": {"foreign_key": "$ref:type:name"}
        }
    },
    "scenarios": {
        "scenario_name": {
            "extends": ["parent_scenario"],
            "overrides": {"type:name": {"key": "new_value"}}
        }
    }
}
```

- **Prototype key** is `"type:name"` — type maps to a table, name is the variant (`"default"`, `"admin"`)
- **`attrs`** — static attribute values
- **`dep_refs`** — foreign keys auto-populated from dependency's `"id"`. Value is `"$ref:type:name"`
- **`"$dynamic"`** — placeholder in attrs for values computed at runtime via `AddDynamic`
- **`scenarios`** — named override sets. `extends` is ordered (left-to-right merge, child wins)

## In Tests

```go
func TestBlogWithPost(t *testing.T) {
    reg := scenarigotest.NewMemoryRegistry(t)

    fix := fixturegen.Load(t, reg, `{
        "prototypes": {
            "blogs:default": {"attrs": {"name": "My Blog"}},
            "posts:default": {"attrs": {"title": "First Post"}, "dep_refs": {"blog_id": "$ref:blogs:default"}}
        }
    }`)

    results := scenarigotest.RunRefs(t, ctx, reg, fix.Ref("posts:default"))
    scenarigotest.AssertAttr(t, results, fix.Ref("posts:default"), "blog_id", results[fix.Ref("blogs:default")]["id"])
}
```

## Outside Tests (Dev Server, E2E)

Use `Parse`/`ParseFile`/`BuildAll` — error-returning variants that don't require `testing.TB`:

```go
fix, err := fixturegen.Parse(reg, `{
    "prototypes": {
        "users:default": {"attrs": {"name": "Alice"}}
    }
}`)

// With dynamics:
fix, err := fixturegen.Parse(reg, `{
    "prototypes": {
        "users:default": {"attrs": {"name": "Alice", "email": "$dynamic"}}
    }
}`)
fix.AddDynamic(fix.Ref("users:default"), "email", func(vc scenarigo.ValueContext) any {
    return fmt.Sprintf("user-%d@test.com", vc.SeqIndex)
})
err = fix.BuildAll()
```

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

import (
    "github.com/handgemacht-ai/scenarigo"
    "github.com/handgemacht-ai/scenarigo/fixturegen"
)

var DefaultRef = scenarigo.Ref("tenants", "default")

func RegisterFixtures(reg *scenarigo.Registry) error {
    _, err := fixturegen.Parse(reg, `{
        "prototypes": {
            "tenants:default": {
                "attrs": {"name": "Test Tenant", "is_root": false}
            }
        }
    }`)
    return err
}
```

Central assembly (also behind build tag):

```go
//go:build scenario

package scenarios

func Setup(s store.Store) (*scenarigo.Registry, error) {
    reg := scenarigo.NewRegistry(scenarigo.WithDefaultStore(s))
    for _, register := range []func(*scenarigo.Registry) error{
        tenant.RegisterFixtures,
        user.RegisterFixtures,
        session.RegisterFixtures,
    } {
        if err := register(reg); err != nil {
            return nil, err
        }
    }
    return reg, nil
}
```

Build: `go build -tags scenario` for dev server, plain `go build` for production.

## Dynamic Values

Use `"$dynamic"` placeholder in JSON, then wire the function in Go:

```go
fix.AddDynamic(fix.Ref("users:default"), "email", func(vc scenarigo.ValueContext) any {
    return fmt.Sprintf("user-%d@test.com", vc.SeqIndex)
})
fix.Build(t) // or fix.BuildAll() outside tests
```

`ValueContext` fields: `Ref`, `Attr`, `SeqIndex` (int64, monotonic counter), `Results` (read-only prior records).

When JSON has no `$dynamic` placeholders, `Load`/`Parse` auto-builds. Otherwise call `Build`/`BuildAll` after wiring dynamics.

## Scenarios (Override Composition)

```go
fix := fixturegen.Load(t, reg, `{
    "prototypes": {
        "users:default": {"attrs": {"name": "Default User", "role": "viewer"}}
    },
    "scenarios": {
        "base":  {"overrides": {"users:default": {"role": "editor"}}},
        "admin": {"extends": ["base"], "overrides": {"users:default": {"role": "admin"}}}
    }
}`)

results := scenarigotest.RunScenario(t, ctx, reg, fix.Scenario("admin"))
// role == "admin" (child wins over parent)
```

Multi-parent: `"extends": ["inactive", "admin"]` — merges left-to-right, child overrides win.

## Custom Create Functions

Bypass the store for a prototype:

```go
fix.AddCreateFunc(fix.Ref("users:default"), func(ctx context.Context, typeName string, attrs map[string]any) (map[string]any, error) {
    attrs["id"] = "custom-id"
    return attrs, nil
})
```

Must return a map with `"id"` if other prototypes depend on it.

## Stores

- `store.MemoryStore` — in-memory, UUID ids + timestamps. Use `scenarigotest.NewMemoryRegistry(t)`.
- `store/pgxstore.PgxStore` — PostgreSQL via pgx/v5. Supports transactions.

## Test Helpers (`scenarigotest`)

| Function | Purpose |
|---|---|
| `NewMemoryRegistry(t)` | Registry with MemoryStore + fresh sequences |
| `MustRegister(t, reg, protos...)` | Register, fail test on error |
| `Run(t, ctx, reg, refs)` | Run refs slice, fail on error |
| `RunRefs(t, ctx, reg, refs...)` | Run variadic refs, fail on error |
| `RunScenario(t, ctx, reg, scenario)` | Run scenario, fail on error |
| `AssertCreated(t, results, ref)` | Assert ref exists in results |
| `AssertAttr(t, results, ref, key, want)` | Assert attribute equals value |
| `AssertAttrNotEmpty(t, results, ref, key)` | Assert attribute is non-zero |

## API Summary

| Function | Context | Returns |
|---|---|---|
| `fixturegen.Load(t, reg, json)` | Tests | `*Fixture` (fatals on error) |
| `fixturegen.LoadFile(t, reg, path)` | Tests | `*Fixture` (fatals on error) |
| `fixturegen.Parse(reg, json)` | Anywhere | `(*Fixture, error)` |
| `fixturegen.ParseFile(reg, path)` | Anywhere | `(*Fixture, error)` |
| `fix.Build(t)` | Tests | fatals on error |
| `fix.BuildAll()` | Anywhere | `error` |

## Rules

1. Prototype keys are `"type:name"`. Type = table name, name = variant.
2. `dep_refs` auto-copy the `"id"` from the dependency's created record.
3. `"$dynamic"` is a placeholder — wire with `AddDynamic` before `Build`/`BuildAll`.
4. `WithOverride` on `Run` wins over dynamics and static attrs.
5. Requesting a ref auto-includes all transitive deps. Only pass leaf refs.
6. Independent prototypes in the same DAG layer execute in parallel.
7. Scenarios resolve inheritance eagerly at construction time.
8. Use `//go:build scenario` for fixture files excluded from production.
