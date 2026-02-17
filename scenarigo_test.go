package scenarigo_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/handgemacht-ai/scenarigo"
	"github.com/handgemacht-ai/scenarigo/scenarigotest"
)

// --- Test types ---

var usersType = scenarigo.NewType("users")
var blogsType = scenarigo.NewType("blogs")
var postsType = scenarigo.NewType("posts")

func TestSingleInstance(t *testing.T) {
	userType := scenarigo.NewType("users")
	alice := userType.Define("alice", scenarigo.Attrs{"name": "Alice"})

	reg := scenarigotest.NewMemoryRegistry(t, userType.WithMemory())
	results := scenarigotest.Run(t, context.Background(), reg, alice)
	scenarigotest.AssertAttr(t, results, alice.Ref(), "name", "Alice")
	scenarigotest.AssertAttrNotEmpty(t, results, alice.Ref(), "id")
}

func TestDependencyResolution(t *testing.T) {
	blogType := scenarigo.NewType("blogs")
	postType := scenarigo.NewType("posts")

	blog := blogType.Define("default", scenarigo.Attrs{"name": "My Blog"})
	post := postType.Define("default", scenarigo.Attrs{
		"title":   "First Post",
		"blog_id": scenarigo.Dep(blog),
	})

	reg := scenarigotest.NewMemoryRegistry(t, blogType.WithMemory(), postType.WithMemory())
	results := scenarigotest.Run(t, context.Background(), reg, post)

	if results[post.Ref()]["blog_id"] != results[blog.Ref()]["id"] {
		t.Fatalf("expected post.blog_id=%v, got %v", results[blog.Ref()]["id"], results[post.Ref()]["blog_id"])
	}
}

func TestTransitiveDepExpansion(t *testing.T) {
	aType := scenarigo.NewType("a")
	bType := scenarigo.NewType("b")
	cType := scenarigo.NewType("c")

	a := aType.Define("default", scenarigo.Attrs{})
	b := bType.Define("default", scenarigo.Attrs{"a_id": scenarigo.Dep(a)})
	c := cType.Define("default", scenarigo.Attrs{"b_id": scenarigo.Dep(b)})

	reg := scenarigotest.NewMemoryRegistry(t,
		aType.WithMemory(), bType.WithMemory(), cType.WithMemory(),
	)
	results := scenarigotest.Run(t, context.Background(), reg, c)

	if len(results) != 3 {
		t.Fatalf("expected 3 results (transitive), got %d", len(results))
	}
	if results[c.Ref()]["b_id"] != results[b.Ref()]["id"] {
		t.Fatal("c.b_id should equal b.id")
	}
	if results[b.Ref()]["a_id"] != results[a.Ref()]["id"] {
		t.Fatal("b.a_id should equal a.id")
	}
}

func TestWithOverrides(t *testing.T) {
	userType := scenarigo.NewType("users")
	alice := userType.Define("alice", scenarigo.Attrs{"name": "Alice"})

	reg := scenarigotest.NewMemoryRegistry(t, userType.WithMemory())
	results := scenarigotest.Run(t, context.Background(), reg,
		alice.With("name", "Bob"),
	)
	if results[alice.Ref()]["name"] != "Bob" {
		t.Fatalf("expected Bob, got %v", results[alice.Ref()]["name"])
	}
}

func TestParallelCreation(t *testing.T) {
	itemType := scenarigo.NewType("items")
	var items []*scenarigo.Instance
	var runnables []scenarigo.Runnable
	for i := 0; i < 10; i++ {
		inst := itemType.Define(fmt.Sprintf("item-%d", i), scenarigo.Attrs{"idx": i})
		items = append(items, inst)
		runnables = append(runnables, inst)
	}

	reg := scenarigotest.NewMemoryRegistry(t, itemType.WithMemory())
	results, err := reg.Run(context.Background(), runnables...)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(results) != 10 {
		t.Fatalf("expected 10 results, got %d", len(results))
	}
}

func TestCycleError(t *testing.T) {
	aType := scenarigo.NewType("a_cyc")
	bType := scenarigo.NewType("b_cyc")

	// Need to define both first, then set cross-deps
	a := aType.Define("default", scenarigo.Attrs{})
	b := bType.Define("default", scenarigo.Attrs{})
	a.SetAttr("b_id", scenarigo.Dep(b))
	b.SetAttr("a_id", scenarigo.Dep(a))

	reg := scenarigotest.NewMemoryRegistry(t, aType.WithMemory(), bType.WithMemory())
	_, err := reg.Run(context.Background(), a)
	if err == nil {
		t.Fatal("expected cycle error")
	}
	if !errors.Is(err, scenarigo.ErrCycleDetected) {
		t.Fatalf("expected ErrCycleDetected, got %v", err)
	}
}

func TestMissingRefError(t *testing.T) {
	// Create a type with an instance that depends on an unregistered instance
	userType := scenarigo.NewType("users")
	unregisteredType := scenarigo.NewType("orgs")
	orgInst := unregisteredType.Define("default", scenarigo.Attrs{})

	user := userType.Define("default", scenarigo.Attrs{"org_id": scenarigo.Dep(orgInst)})

	reg := scenarigotest.NewMemoryRegistry(t, userType.WithMemory())
	// orgs type is not registered
	_, err := reg.Run(context.Background(), user)
	if err == nil {
		t.Fatal("expected not found error")
	}
	if !errors.Is(err, scenarigo.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestNoCreateFuncError(t *testing.T) {
	userType := scenarigo.NewType("users")
	alice := userType.Define("alice", scenarigo.Attrs{"name": "Alice"})

	// Registry with no CreateFunc
	reg := scenarigo.NewRegistry(userType.WithCreate(nil))
	// Force register the instance — WithCreate(nil) registers instances but no CreateFunc
	// Actually: this would pass nil to registerType. Let me use a different approach.
	reg2 := scenarigo.NewRegistry()
	_ = reg2.RegisterInstance(alice)

	_, err := reg2.Run(context.Background(), alice)
	if err == nil {
		t.Fatal("expected error when no CreateFunc")
	}
	if !errors.Is(err, scenarigo.ErrNoCreateFunc) {
		t.Fatalf("expected ErrNoCreateFunc, got %v", err)
	}
	_ = reg // suppress unused
}

func TestDuplicateRegistrationPanics(t *testing.T) {
	userType := scenarigo.NewType("users")
	_ = userType.Define("alice", scenarigo.Attrs{})

	userType2 := scenarigo.NewType("users")
	_ = userType2.Define("alice", scenarigo.Attrs{})

	defer func() {
		if r := recover(); r == nil {
			t.Fatal("expected panic on duplicate registration")
		}
	}()
	scenarigo.NewRegistry(userType.WithMemory(), userType2.WithMemory())
}

func TestEmptyInstance(t *testing.T) {
	userType := scenarigo.NewType("users")
	empty := userType.Define("empty", scenarigo.Attrs{})

	reg := scenarigotest.NewMemoryRegistry(t, userType.WithMemory())
	results := scenarigotest.Run(t, context.Background(), reg, empty)
	id, ok := results[empty.Ref()]["id"].(string)
	if !ok || id == "" {
		t.Fatal("expected generated id for empty instance")
	}
}

func TestRegistryRefs(t *testing.T) {
	userType := scenarigo.NewType("users")
	postType := scenarigo.NewType("posts")
	_ = userType.Define("alice", scenarigo.Attrs{"name": "Alice"})
	_ = postType.Define("default", scenarigo.Attrs{"title": "Hello"})

	reg := scenarigotest.NewMemoryRegistry(t, userType.WithMemory(), postType.WithMemory())
	refs := reg.Refs()
	if len(refs) != 2 {
		t.Fatalf("expected 2 refs, got %d", len(refs))
	}
}

func TestDynamicValuePanicRecovery(t *testing.T) {
	userType := scenarigo.NewType("users")
	bad1 := userType.Define("bad1", scenarigo.Attrs{})
	bad1.SetDynamics(map[string]scenarigo.DynamicValue{
		"bad": func(vc scenarigo.ValueContext) any { panic("boom") },
	})
	bad2 := userType.Define("bad2", scenarigo.Attrs{})
	bad2.SetDynamics(map[string]scenarigo.DynamicValue{
		"bad": func(vc scenarigo.ValueContext) any { panic("boom2") },
	})

	reg := scenarigotest.NewMemoryRegistry(t, userType.WithMemory())
	_, err := reg.Run(context.Background(), bad1, bad2)
	if err == nil {
		t.Fatal("expected error from panic")
	}
}

func TestResultsGet(t *testing.T) {
	userType := scenarigo.NewType("users")
	alice := userType.Define("alice", scenarigo.Attrs{"name": "Alice"})

	reg := scenarigotest.NewMemoryRegistry(t, userType.WithMemory())
	results := scenarigotest.Run(t, context.Background(), reg, alice)

	record := results.Get(alice)
	if record == nil {
		t.Fatal("expected non-nil result from Get")
	}
	if record["name"] != "Alice" {
		t.Fatalf("expected Alice, got %v", record["name"])
	}
}

func TestWithInstanceCreate(t *testing.T) {
	userType := scenarigo.NewType("users")
	special := userType.Define("special", scenarigo.Attrs{"name": "Special"},
		scenarigo.WithInstanceCreate(func(ctx context.Context, typeName string, attrs scenarigo.Attrs) (scenarigo.Attrs, error) {
			attrs["id"] = "custom-id"
			return attrs, nil
		}),
	)

	reg := scenarigotest.NewMemoryRegistry(t, userType.WithMemory())
	results := scenarigotest.Run(t, context.Background(), reg, special)
	if results[special.Ref()]["id"] != "custom-id" {
		t.Fatalf("expected custom-id, got %v", results[special.Ref()]["id"])
	}
}

func TestDepField(t *testing.T) {
	orgType := scenarigo.NewType("orgs")
	userType := scenarigo.NewType("users")

	org := orgType.Define("default", scenarigo.Attrs{"name": "Acme"})
	user := userType.Define("alice", scenarigo.Attrs{
		"org_name": scenarigo.DepField(org, "name"),
	})

	reg := scenarigotest.NewMemoryRegistry(t, orgType.WithMemory(), userType.WithMemory())
	results := scenarigotest.Run(t, context.Background(), reg, user)

	if results[user.Ref()]["org_name"] != "Acme" {
		t.Fatalf("expected Acme, got %v", results[user.Ref()]["org_name"])
	}
}

func TestTxFunc(t *testing.T) {
	var txStarted, txCommitted bool
	userType := scenarigo.NewType("users")
	alice := userType.Define("alice", scenarigo.Attrs{"name": "Alice"})

	reg := scenarigo.NewRegistry(
		userType.WithMemory(),
		scenarigo.WithTx(func(ctx context.Context, fn func(context.Context) error) error {
			txStarted = true
			if err := fn(ctx); err != nil {
				return err
			}
			txCommitted = true
			return nil
		}),
	)

	_, err := reg.Run(context.Background(), alice)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !txStarted || !txCommitted {
		t.Fatal("expected transaction to start and commit")
	}
}
