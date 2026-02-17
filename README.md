# scenarigo

Deterministic, composable test fixtures for Go services.

[![MIT License](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

## Install

```bash
go get github.com/handgemacht-ai/scenarigo
```

For PostgreSQL support:

```bash
go get github.com/handgemacht-ai/scenarigo/store/pgxstore
```

## Quick Start

```go
package example_test

import (
    "context"
    "testing"

    "github.com/handgemacht-ai/scenarigo"
    "github.com/handgemacht-ai/scenarigo/scenarigotest"
)

func TestBlogWithPosts(t *testing.T) {
    reg := scenarigotest.NewMemoryRegistry(t)

    blogRef := scenarigo.Ref("blogs", "default")
    postRef := scenarigo.Ref("posts", "default")

    scenarigotest.MustRegister(t, reg,
        scenarigo.NewPrototype(blogRef,
            scenarigo.WithAttr("name", "My Blog"),
        ),
        scenarigo.NewPrototype(postRef,
            scenarigo.WithAttr("title", "First Post"),
            scenarigo.WithDepRef("blog_id", blogRef),
        ),
    )

    results := scenarigotest.Run(t, context.Background(), reg, []scenarigo.PrototypeRef{postRef})

    scenarigotest.AssertCreated(t, results, blogRef)
    scenarigotest.AssertCreated(t, results, postRef)
    scenarigotest.AssertAttr(t, results, postRef, "blog_id", results[blogRef]["id"])
}
```

## Concepts

**Prototype** — A named template for creating a record. Prototypes declare static attributes, dynamic values, and dependency references. They are immutable after construction.

**Registry** — Holds registered prototypes and orchestrates execution. `Registry.Run` resolves dependencies, builds a DAG, and creates records layer-by-layer with parallel execution within each layer.

**PrototypeRef** — A `(TypeName, Name)` pair that uniquely identifies a prototype. TypeName maps to a database table or resource type; Name is the instance identifier (e.g., "default", "admin").

**DepRef** — Declares that an attribute should be populated with the "id" from another prototype's created record. `WithDepRef("blog_id", blogRef)` wires up foreign keys automatically.

**DynamicValue** — A function `func(ValueContext) any` that computes an attribute at execution time. Receives the prototype ref, attribute name, sequence index, and a read-only snapshot of previously created records.

**Scenario** — A named collection of prototype overrides supporting single and multiple inheritance with child-wins semantics. Scenarios compose test setups declaratively.

**Store** — A single-method interface (`Create`) for persisting records. `MemoryStore` for unit tests, `PgxStore` for real PostgreSQL.

**Seeder** — A `Seed(ctx) error` interface for one-shot data population. Implementations include `FuncSeeder`, `SQLSeeder`, and `ChainSeeder` for composing multiple seeders.

## Dynamic Values

```go
scenarigo.NewPrototype(userRef,
    scenarigo.WithDynamic("email", func(vc scenarigo.ValueContext) any {
        return fmt.Sprintf("user-%d@example.com", vc.SeqIndex)
    }),
)
```

## Scenarios

```go
base, _ := scenarigo.NewScenario("base",
    scenarigo.WithPrototypeOverride(userRef, map[string]any{"role": "viewer"}),
)

admin, _ := scenarigo.NewScenario("admin",
    scenarigo.ExtendsScenario(base),
    scenarigo.WithPrototypeOverride(userRef, map[string]any{"role": "admin"}),
)

results := scenarigotest.RunScenario(t, ctx, reg, admin)
// user.role == "admin" (child wins)
```

## Stores

- **MemoryStore** — In-memory, mutex-protected. Generates UUID ids and timestamps. Ideal for unit tests.
- **PgxStore** — PostgreSQL via pgx/v5. Separate sub-module (`store/pgxstore`) with zero database deps in the core module. Supports transactions.

## Seeding

```go
chain := seed.NewChainSeeder(
    seed.NewFuncSeeder("create-admin", func(ctx context.Context) error {
        // create admin user
        return nil
    }),
    seed.NewSQLSeeder(db, "seeds/data.sql"),
)
chain.Seed(ctx)
```

## Test Helpers

The `scenarigotest` package provides ergonomic helpers:

- `NewMemoryRegistry(t)` — Pre-configured registry with MemoryStore, logger, and fresh sequences
- `Run(t, ctx, reg, refs)` — Run with automatic test failure on error
- `RunScenario(t, ctx, reg, scenario)` — Run scenario with automatic test failure
- `AssertCreated`, `AssertAttr`, `AssertAttrNotEmpty` — Assertion helpers
- `MustRegister(t, reg, prototypes...)` — Register with automatic test failure

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for development setup and guidelines.

## License

MIT License. See [LICENSE](LICENSE).
