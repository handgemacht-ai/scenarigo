package scenarigo_test

import (
	"context"
	"errors"
	"fmt"
	"sync/atomic"
	"testing"
	"time"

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

	if results.MustAttr(post.Ref(), "blog_id") != results.MustAttr(blog.Ref(), "id") {
		t.Fatalf("expected post.blog_id=%v, got %v", results.MustAttr(blog.Ref(), "id"), results.MustAttr(post.Ref(), "blog_id"))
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
	if results.MustAttr(c.Ref(), "b_id") != results.MustAttr(b.Ref(), "id") {
		t.Fatal("c.b_id should equal b.id")
	}
	if results.MustAttr(b.Ref(), "a_id") != results.MustAttr(a.Ref(), "id") {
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
	if results.MustAttr(alice.Ref(), "name") != "Bob" {
		t.Fatalf("expected Bob, got %v", results.MustAttr(alice.Ref(), "name"))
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
	id, ok := results.MustAttr(empty.Ref(), "id").(string)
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
	attrs := scenarigo.ToAttrs(record)
	if attrs["name"] != "Alice" {
		t.Fatalf("expected Alice, got %v", attrs["name"])
	}
}

func TestWithInstanceCreate(t *testing.T) {
	userType := scenarigo.NewType("users")
	special := userType.Define("special", scenarigo.Attrs{"name": "Special"},
		scenarigo.WithInstanceCreate(func(ctx context.Context, typeName string, attrs scenarigo.Attrs) (scenarigo.Record, error) {
			attrs["id"] = "custom-id"
			return attrs, nil
		}),
	)

	reg := scenarigotest.NewMemoryRegistry(t, userType.WithMemory())
	results := scenarigotest.Run(t, context.Background(), reg, special)
	if results.MustAttr(special.Ref(), "id") != "custom-id" {
		t.Fatalf("expected custom-id, got %v", results.MustAttr(special.Ref(), "id"))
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

	if results.MustAttr(user.Ref(), "org_name") != "Acme" {
		t.Fatalf("expected Acme, got %v", results.MustAttr(user.Ref(), "org_name"))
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

// --- Struct record tests ---

type testUser struct {
	ID        string `json:"id"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Email     string `json:"email"`
}

func (u *testUser) GetID() string { return u.ID }

func TestStructRecordDepResolution(t *testing.T) {
	orgType := scenarigo.NewType("orgs")
	userType := scenarigo.NewType("users")

	org := orgType.Define("default", scenarigo.Attrs{"name": "Acme"})
	user := userType.Define("alice", scenarigo.Attrs{
		"org_id": scenarigo.Dep(org),
	})

	reg := scenarigo.NewRegistry(
		orgType.WithCreate(func(ctx context.Context, typeName string, attrs scenarigo.Attrs) (scenarigo.Record, error) {
			return &testUser{ID: "org-123", FirstName: "Acme"}, nil
		}),
		userType.WithMemory(),
	)

	results, err := reg.Run(context.Background(), user)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if results.MustAttr(user.Ref(), "org_id") != "org-123" {
		t.Fatalf("expected org-123, got %v", results.MustAttr(user.Ref(), "org_id"))
	}
}

func TestStructRecordIDProviderFallback(t *testing.T) {
	orgType := scenarigo.NewType("orgs")
	userType := scenarigo.NewType("users")

	org := orgType.Define("default", scenarigo.Attrs{"name": "Acme"})
	user := userType.Define("alice", scenarigo.Attrs{
		"org_id": scenarigo.Dep(org),
	})

	reg := scenarigo.NewRegistry(
		orgType.WithCreate(func(ctx context.Context, typeName string, attrs scenarigo.Attrs) (scenarigo.Record, error) {
			return &testUser{ID: "idp-456"}, nil
		}),
		userType.WithMemory(),
	)

	results, err := reg.Run(context.Background(), user)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if results.MustAttr(user.Ref(), "org_id") != "idp-456" {
		t.Fatalf("expected idp-456, got %v", results.MustAttr(user.Ref(), "org_id"))
	}
}

func TestStructRecordDepFieldResolution(t *testing.T) {
	orgType := scenarigo.NewType("orgs")
	userType := scenarigo.NewType("users")

	org := orgType.Define("default", scenarigo.Attrs{"name": "Acme"})
	user := userType.Define("alice", scenarigo.Attrs{
		"org_email": scenarigo.DepField(org, "email"),
	})

	reg := scenarigo.NewRegistry(
		orgType.WithCreate(func(ctx context.Context, typeName string, attrs scenarigo.Attrs) (scenarigo.Record, error) {
			return &testUser{ID: "org-1", Email: "acme@test.com"}, nil
		}),
		userType.WithMemory(),
	)

	results, err := reg.Run(context.Background(), user)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if results.MustAttr(user.Ref(), "org_email") != "acme@test.com" {
		t.Fatalf("expected acme@test.com, got %v", results.MustAttr(user.Ref(), "org_email"))
	}
}

func TestToAttrsMap(t *testing.T) {
	input := scenarigo.Attrs{"name": "Alice", "age": 30}
	result := scenarigo.ToAttrs(input)
	if result["name"] != "Alice" || result["age"] != 30 {
		t.Fatalf("unexpected: %v", result)
	}
	// Verify shallow copy
	input["name"] = "Bob"
	if result["name"] != "Alice" {
		t.Fatal("expected shallow copy")
	}
}

func TestToAttrsStruct(t *testing.T) {
	u := &testUser{ID: "123", FirstName: "Alice", LastName: "Smith", Email: "alice@test.com"}
	result := scenarigo.ToAttrs(u)
	if result["id"] != "123" {
		t.Fatalf("expected id=123, got %v", result["id"])
	}
	if result["first_name"] != "Alice" {
		t.Fatalf("expected first_name=Alice, got %v", result["first_name"])
	}
	if result["email"] != "alice@test.com" {
		t.Fatalf("expected email=alice@test.com, got %v", result["email"])
	}
}

func TestToAttrsNil(t *testing.T) {
	result := scenarigo.ToAttrs(nil)
	if result != nil {
		t.Fatalf("expected nil, got %v", result)
	}
}

type testNoTags struct {
	UserID    string
	FullName  string
	IsActive  bool
	internal  string //nolint:unused
}

func TestToAttrsSnakeCaseFallback(t *testing.T) {
	s := testNoTags{UserID: "abc", FullName: "Alice", IsActive: true}
	result := scenarigo.ToAttrs(s)
	if result["user_id"] != "abc" {
		t.Fatalf("expected user_id=abc, got %v", result["user_id"])
	}
	if result["full_name"] != "Alice" {
		t.Fatalf("expected full_name=Alice, got %v", result["full_name"])
	}
	if result["is_active"] != true {
		t.Fatalf("expected is_active=true, got %v", result["is_active"])
	}
	// internal field should not be exported
	if _, ok := result["internal"]; ok {
		t.Fatal("unexported field should not appear")
	}
}

func TestNilRecordDepResolutionError(t *testing.T) {
	orgType := scenarigo.NewType("orgs")
	userType := scenarigo.NewType("users")

	org := orgType.Define("default", scenarigo.Attrs{"name": "Acme"})
	user := userType.Define("alice", scenarigo.Attrs{
		"org_id": scenarigo.Dep(org),
	})

	reg := scenarigo.NewRegistry(
		orgType.WithCreate(func(ctx context.Context, typeName string, attrs scenarigo.Attrs) (scenarigo.Record, error) {
			return nil, nil
		}),
		userType.WithMemory(),
	)

	_, err := reg.Run(context.Background(), user)
	if err == nil {
		t.Fatal("expected error for nil record dep resolution")
	}
	if !errors.Is(err, scenarigo.ErrDepResolution) {
		t.Fatalf("expected ErrDepResolution, got %v", err)
	}
}

func TestRegistryInstances(t *testing.T) {
	userType := scenarigo.NewType("users")
	alice := userType.Define("alice", scenarigo.Attrs{"name": "Alice"})
	bob := userType.Define("bob", scenarigo.Attrs{"name": "Bob"})

	reg := scenarigotest.NewMemoryRegistry(t, userType.WithMemory())
	instances := reg.Instances()

	if len(instances) != 2 {
		t.Fatalf("expected 2 instances, got %d", len(instances))
	}
	if instances["users:alice"] != alice {
		t.Fatal("expected alice instance")
	}
	if instances["users:bob"] != bob {
		t.Fatal("expected bob instance")
	}
}

func TestAttrsTo(t *testing.T) {
	attrs := scenarigo.Attrs{
		"id":         "123",
		"first_name": "Alice",
		"last_name":  "Smith",
		"email":      "alice@test.com",
	}

	result, err := scenarigo.AttrsTo[testUser](attrs)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.ID != "123" {
		t.Fatalf("expected id=123, got %v", result.ID)
	}
	if result.FirstName != "Alice" {
		t.Fatalf("expected first_name=Alice, got %v", result.FirstName)
	}
	if result.Email != "alice@test.com" {
		t.Fatalf("expected email=alice@test.com, got %v", result.Email)
	}
}

func TestAttrsToInvalidJSON(t *testing.T) {
	// A channel value cannot be JSON-marshaled
	attrs := scenarigo.Attrs{"bad": make(chan int)}
	_, err := scenarigo.AttrsTo[testUser](attrs)
	if err == nil {
		t.Fatal("expected error for unmarshalable attrs")
	}
}

func TestTypedCreate(t *testing.T) {
	type createInput struct {
		Name  string `json:"name"`
		Email string `json:"email"`
	}
	type createOutput struct {
		ID    string `json:"id"`
		Name  string `json:"name"`
		Email string `json:"email"`
	}

	createFn := func(ctx context.Context, in *createInput) (*createOutput, error) {
		return &createOutput{
			ID:    "generated-id",
			Name:  in.Name,
			Email: in.Email,
		}, nil
	}

	itemType := scenarigo.NewType("items")
	item := itemType.Define("default", scenarigo.Attrs{
		"name":  "Test Item",
		"email": "test@example.com",
	})

	reg := scenarigo.NewRegistry(
		itemType.WithCreate(scenarigo.TypedCreate[createInput, createOutput](createFn)),
	)

	results, err := reg.Run(context.Background(), item)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	record := results.Get(item)
	if record == nil {
		t.Fatal("expected non-nil result")
	}

	out, ok := record.(*createOutput)
	if !ok {
		t.Fatalf("expected *createOutput, got %T", record)
	}
	if out.ID != "generated-id" {
		t.Fatalf("expected generated-id, got %v", out.ID)
	}
	if out.Name != "Test Item" {
		t.Fatalf("expected Test Item, got %v", out.Name)
	}
}

func TestOverrideDependency(t *testing.T) {
	parentType := scenarigo.NewType("parents")
	childType := scenarigo.NewType("children")

	parentA := parentType.Define("a", scenarigo.Attrs{"name": "Parent A"})
	parentB := parentType.Define("b", scenarigo.Attrs{"name": "Parent B"})
	child := childType.Define("default", scenarigo.Attrs{
		"name":      "Child",
		"parent_id": scenarigo.Dep(parentA),
	})

	reg := scenarigotest.NewMemoryRegistry(t,
		parentType.WithMemory(), childType.WithMemory(),
	)
	// Override: use parent_b instead of parent_a
	results := scenarigotest.Run(t, context.Background(), reg,
		child.With("parent_id", scenarigo.Dep(parentB)),
	)

	// child.parent_id should resolve to parent_b's id, not parent_a's
	if results.MustAttr(child.Ref(), "parent_id") != results.MustAttr(parentB.Ref(), "id") {
		t.Fatalf("expected child.parent_id=%v (parent_b), got %v",
			results.MustAttr(parentB.Ref(), "id"),
			results.MustAttr(child.Ref(), "parent_id"))
	}

	// parent_a should NOT be created (dep was overridden away)
	if _, ok := results.Attr(parentA.Ref(), "id"); ok {
		t.Fatal("expected parent_a to NOT be in results since dep was overridden")
	}
}

func TestPointerAndNonPointerStructRecord(t *testing.T) {
	type orgStruct struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}

	orgType := scenarigo.NewType("orgs")
	userType := scenarigo.NewType("users")

	org := orgType.Define("default", scenarigo.Attrs{"name": "Acme"})
	user := userType.Define("alice", scenarigo.Attrs{
		"org_id": scenarigo.Dep(org),
	})

	// Non-pointer struct record
	reg := scenarigo.NewRegistry(
		orgType.WithCreate(func(ctx context.Context, typeName string, attrs scenarigo.Attrs) (scenarigo.Record, error) {
			return orgStruct{ID: "non-ptr-id", Name: "Acme"}, nil
		}),
		userType.WithMemory(),
	)

	results, err := reg.Run(context.Background(), user)
	if err != nil {
		t.Fatalf("non-pointer struct: unexpected error: %v", err)
	}
	if results.MustAttr(user.Ref(), "org_id") != "non-ptr-id" {
		t.Fatalf("expected non-ptr-id, got %v", results.MustAttr(user.Ref(), "org_id"))
	}
}

func TestSerialExecutionDefault(t *testing.T) {
	itemType := scenarigo.NewType("items")
	var runnables []scenarigo.Runnable
	for i := 0; i < 5; i++ {
		inst := itemType.Define(fmt.Sprintf("item-%d", i), scenarigo.Attrs{"idx": i})
		runnables = append(runnables, inst)
	}

	var concurrent atomic.Int32
	var maxConcurrent atomic.Int32

	slowCreate := func(_ context.Context, _ string, attrs scenarigo.Attrs) (scenarigo.Record, error) {
		cur := concurrent.Add(1)
		for {
			old := maxConcurrent.Load()
			if cur <= old || maxConcurrent.CompareAndSwap(old, cur) {
				break
			}
		}
		time.Sleep(5 * time.Millisecond)
		concurrent.Add(-1)
		record := make(scenarigo.Attrs, len(attrs)+1)
		for k, v := range attrs {
			record[k] = v
		}
		record["id"] = fmt.Sprintf("id-%v", attrs["idx"])
		return record, nil
	}

	// Default mode (serial) — no WithLayerExecutionMode
	reg := scenarigotest.NewMemoryRegistry(t,
		itemType.WithCreate(slowCreate),
	)
	results, err := reg.Run(context.Background(), runnables...)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(results) != 5 {
		t.Fatalf("expected 5 results, got %d", len(results))
	}
	if maxConcurrent.Load() != 1 {
		t.Fatalf("expected max concurrency of 1 (serial), got %d", maxConcurrent.Load())
	}
}

func TestParallelExecutionOpt(t *testing.T) {
	itemType := scenarigo.NewType("items")
	var runnables []scenarigo.Runnable
	for i := 0; i < 5; i++ {
		inst := itemType.Define(fmt.Sprintf("item-%d", i), scenarigo.Attrs{"idx": i})
		runnables = append(runnables, inst)
	}

	var concurrent atomic.Int32
	var maxConcurrent atomic.Int32

	slowCreate := func(_ context.Context, _ string, attrs scenarigo.Attrs) (scenarigo.Record, error) {
		cur := concurrent.Add(1)
		for {
			old := maxConcurrent.Load()
			if cur <= old || maxConcurrent.CompareAndSwap(old, cur) {
				break
			}
		}
		time.Sleep(20 * time.Millisecond)
		concurrent.Add(-1)
		record := make(scenarigo.Attrs, len(attrs)+1)
		for k, v := range attrs {
			record[k] = v
		}
		record["id"] = fmt.Sprintf("id-%v", attrs["idx"])
		return record, nil
	}

	reg := scenarigotest.NewMemoryRegistry(t,
		itemType.WithCreate(slowCreate),
		scenarigo.WithLayerExecutionMode(scenarigo.LayerExecutionParallel),
	)
	results, err := reg.Run(context.Background(), runnables...)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(results) != 5 {
		t.Fatalf("expected 5 results, got %d", len(results))
	}
	if maxConcurrent.Load() < 2 {
		t.Fatalf("expected concurrent execution (max concurrency >= 2), got %d", maxConcurrent.Load())
	}
}

func TestUnknownExecutionModeFallback(t *testing.T) {
	itemType := scenarigo.NewType("items")
	a := itemType.Define("a", scenarigo.Attrs{"name": "A"})
	b := itemType.Define("b", scenarigo.Attrs{"name": "B"})

	var concurrent atomic.Int32
	var maxConcurrent atomic.Int32

	slowCreate := func(_ context.Context, _ string, attrs scenarigo.Attrs) (scenarigo.Record, error) {
		cur := concurrent.Add(1)
		for {
			old := maxConcurrent.Load()
			if cur <= old || maxConcurrent.CompareAndSwap(old, cur) {
				break
			}
		}
		time.Sleep(5 * time.Millisecond)
		concurrent.Add(-1)
		record := make(scenarigo.Attrs, len(attrs)+1)
		for k, v := range attrs {
			record[k] = v
		}
		record["id"] = fmt.Sprintf("id-%v", attrs["name"])
		return record, nil
	}

	// Unknown mode should fall back to serial
	reg := scenarigotest.NewMemoryRegistry(t,
		itemType.WithCreate(slowCreate),
		scenarigo.WithLayerExecutionMode("unknown-mode"),
	)
	results, err := reg.Run(context.Background(), a, b)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(results) != 2 {
		t.Fatalf("expected 2 results, got %d", len(results))
	}
	if maxConcurrent.Load() != 1 {
		t.Fatalf("expected serial execution (max concurrency 1), got %d", maxConcurrent.Load())
	}
}
