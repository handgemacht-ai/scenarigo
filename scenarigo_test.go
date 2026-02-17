package scenarigo_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/handgemacht-ai/scenarigo"
	"github.com/handgemacht-ai/scenarigo/fixturegen"
	"github.com/handgemacht-ai/scenarigo/scenarigotest"
	"github.com/handgemacht-ai/scenarigo/store"
)

func TestSinglePrototype(t *testing.T) {
	reg := scenarigotest.NewMemoryRegistry(t)

	fix := fixturegen.Load(t, reg, `{
		"prototypes": {
			"users:default": { "attrs": {"name": "Alice"} }
		}
	}`)

	ref := fix.Ref("users:default")
	results := scenarigotest.RunRefs(t, context.Background(), reg, ref)

	scenarigotest.AssertAttr(t, results, ref, "name", "Alice")
	scenarigotest.AssertAttrNotEmpty(t, results, ref, "id")
}

func TestDependencyResolution(t *testing.T) {
	reg := scenarigotest.NewMemoryRegistry(t)

	fix := fixturegen.Load(t, reg, `{
		"prototypes": {
			"blogs:default": { "attrs": {"name": "My Blog"} },
			"posts:default": { "attrs": {"title": "First Post"}, "dep_refs": {"blog_id": "$ref:blogs:default"} }
		}
	}`)

	blogRef := fix.Ref("blogs:default")
	postRef := fix.Ref("posts:default")

	results := scenarigotest.RunRefs(t, context.Background(), reg, postRef)

	if results[postRef]["blog_id"] != results[blogRef]["id"] {
		t.Fatalf("expected post.blog_id=%v, got %v", results[blogRef]["id"], results[postRef]["blog_id"])
	}
}

func TestTransitiveDepExpansion(t *testing.T) {
	reg := scenarigotest.NewMemoryRegistry(t)

	fix := fixturegen.Load(t, reg, `{
		"prototypes": {
			"a:default": { "attrs": {} },
			"b:default": { "attrs": {}, "dep_refs": {"a_id": "$ref:a:default"} },
			"c:default": { "attrs": {}, "dep_refs": {"b_id": "$ref:b:default"} }
		}
	}`)

	aRef := fix.Ref("a:default")
	bRef := fix.Ref("b:default")
	cRef := fix.Ref("c:default")

	// Only request c, should also create a and b
	results := scenarigotest.RunRefs(t, context.Background(), reg, cRef)
	if len(results) != 3 {
		t.Fatalf("expected 3 results (transitive), got %d", len(results))
	}
	if results[cRef]["b_id"] != results[bRef]["id"] {
		t.Fatal("c.b_id should equal b.id")
	}
	if results[bRef]["a_id"] != results[aRef]["id"] {
		t.Fatal("b.a_id should equal a.id")
	}
}

func TestWithDynamic(t *testing.T) {
	reg := scenarigotest.NewMemoryRegistry(t)

	fix := fixturegen.Load(t, reg, `{
		"prototypes": {
			"users:default": { "attrs": {"email": "$dynamic"} }
		}
	}`)

	ref := fix.Ref("users:default")
	fix.AddDynamic(ref, "email", func(vc scenarigo.ValueContext) any {
		return fmt.Sprintf("user-%d@example.com", vc.SeqIndex)
	})
	fix.Build(t)

	r1 := scenarigotest.RunRefs(t, context.Background(), reg, ref)
	r2 := scenarigotest.RunRefs(t, context.Background(), reg, ref)

	e1 := r1[ref]["email"].(string)
	e2 := r2[ref]["email"].(string)
	if e1 == e2 {
		t.Fatalf("expected different emails, both got %s", e1)
	}
}

func TestWithOverride(t *testing.T) {
	reg := scenarigotest.NewMemoryRegistry(t)

	fix := fixturegen.Load(t, reg, `{
		"prototypes": {
			"users:default": { "attrs": {"name": "Alice"} }
		}
	}`)

	ref := fix.Ref("users:default")
	results, err := reg.Run(context.Background(), []scenarigo.PrototypeRef{ref},
		scenarigo.WithOverride(ref, map[string]any{"name": "Bob"}),
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if results[ref]["name"] != "Bob" {
		t.Fatalf("expected Bob, got %v", results[ref]["name"])
	}
}

func TestOverrideWinsOverDynamic(t *testing.T) {
	reg := scenarigotest.NewMemoryRegistry(t)

	fix := fixturegen.Load(t, reg, `{
		"prototypes": {
			"users:default": { "attrs": {"name": "$dynamic"} }
		}
	}`)

	ref := fix.Ref("users:default")
	fix.AddDynamic(ref, "name", func(vc scenarigo.ValueContext) any {
		return "dynamic"
	})
	fix.Build(t)

	results, err := reg.Run(context.Background(), []scenarigo.PrototypeRef{ref},
		scenarigo.WithOverride(ref, map[string]any{"name": "override"}),
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if results[ref]["name"] != "override" {
		t.Fatalf("expected override to win, got %v", results[ref]["name"])
	}
}

// --- Error-path tests (Go API only) ---

func newTestRegistry(t *testing.T) *scenarigo.Registry {
	t.Helper()
	return scenarigo.NewRegistry(
		scenarigo.WithDefaultStore(store.NewMemoryStore()),
		scenarigo.WithSequences(scenarigo.NewSequences()),
	)
}

func TestParallelCreation(t *testing.T) {
	reg := newTestRegistry(t)

	refs := make([]scenarigo.PrototypeRef, 10)
	for i := 0; i < 10; i++ {
		ref := scenarigo.Ref("items", fmt.Sprintf("item-%d", i))
		refs[i] = ref
		reg.MustRegister(scenarigo.NewPrototype(ref, scenarigo.WithAttr("idx", i)))
	}

	results, err := reg.Run(context.Background(), refs)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(results) != 10 {
		t.Fatalf("expected 10 results, got %d", len(results))
	}
}

func TestCycleError(t *testing.T) {
	reg := newTestRegistry(t)
	aRef := scenarigo.Ref("a", "default")
	bRef := scenarigo.Ref("b", "default")

	a := scenarigo.NewPrototype(aRef, scenarigo.WithDepRef("b_id", bRef))
	b := scenarigo.NewPrototype(bRef, scenarigo.WithDepRef("a_id", aRef))
	reg.MustRegister(a)
	reg.MustRegister(b)

	_, err := reg.Run(context.Background(), []scenarigo.PrototypeRef{aRef})
	if err == nil {
		t.Fatal("expected cycle error")
	}
	if !errors.Is(err, scenarigo.ErrCycleDetected) {
		t.Fatalf("expected ErrCycleDetected, got %v", err)
	}
}

func TestMissingRefError(t *testing.T) {
	reg := newTestRegistry(t)
	ref := scenarigo.Ref("users", "nonexistent")

	_, err := reg.Run(context.Background(), []scenarigo.PrototypeRef{ref})
	if err == nil {
		t.Fatal("expected not found error")
	}
	if !errors.Is(err, scenarigo.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestDuplicateRegistrationPanics(t *testing.T) {
	reg := newTestRegistry(t)
	ref := scenarigo.Ref("users", "default")
	reg.MustRegister(scenarigo.NewPrototype(ref))

	defer func() {
		if r := recover(); r == nil {
			t.Fatal("expected panic on duplicate registration")
		}
	}()
	reg.MustRegister(scenarigo.NewPrototype(ref))
}

func TestNoStoreError(t *testing.T) {
	reg := scenarigo.NewRegistry() // no store
	ref := scenarigo.Ref("users", "default")
	reg.MustRegister(scenarigo.NewPrototype(ref))

	_, err := reg.Run(context.Background(), []scenarigo.PrototypeRef{ref})
	if err == nil {
		t.Fatal("expected error when no store configured")
	}
}

func TestEmptyPrototype(t *testing.T) {
	reg := newTestRegistry(t)
	ref := scenarigo.Ref("users", "default")
	reg.MustRegister(scenarigo.NewPrototype(ref)) // no attrs, no deps

	results, err := reg.Run(context.Background(), []scenarigo.PrototypeRef{ref})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	id, ok := results[ref]["id"].(string)
	if !ok || id == "" {
		t.Fatal("expected generated id for empty prototype")
	}
}

func TestRegistryRefs(t *testing.T) {
	reg := newTestRegistry(t)
	userRef := scenarigo.Ref("users", "default")
	postRef := scenarigo.Ref("posts", "default")
	reg.MustRegister(scenarigo.NewPrototype(userRef, scenarigo.WithAttr("name", "Alice")))
	reg.MustRegister(scenarigo.NewPrototype(postRef, scenarigo.WithAttr("title", "Hello")))

	refs := reg.Refs()
	if len(refs) != 2 {
		t.Fatalf("expected 2 refs, got %d", len(refs))
	}

	found := map[scenarigo.PrototypeRef]bool{}
	for _, r := range refs {
		found[r] = true
	}
	if !found[userRef] || !found[postRef] {
		t.Fatalf("expected both refs, got %v", refs)
	}
}

func TestDynamicValuePanicRecovery(t *testing.T) {
	reg := newTestRegistry(t)
	ref := scenarigo.Ref("users", "default")
	reg.MustRegister(scenarigo.NewPrototype(ref,
		scenarigo.WithDynamic("bad", func(vc scenarigo.ValueContext) any {
			panic("boom")
		}),
	))

	// Need at least 2 prototypes to trigger parallel path with panic recovery
	ref2 := scenarigo.Ref("users", "other")
	reg.MustRegister(scenarigo.NewPrototype(ref2,
		scenarigo.WithDynamic("bad", func(vc scenarigo.ValueContext) any {
			panic("boom2")
		}),
	))

	_, err := reg.Run(context.Background(), []scenarigo.PrototypeRef{ref, ref2})
	if err == nil {
		t.Fatal("expected error from panic")
	}
}
